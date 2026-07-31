package services

import (
	"context"
	"log"
	"time"

	"github.com/you/wallet_transaction_notifier/internal/domain"
	"github.com/you/wallet_transaction_notifier/internal/ports"
)

// AppService wires adapters, eventbus, and notifiers.
type AppService struct {
	eventBus  ports.EventBus
	notifiers []ports.Notifier
	subs      ports.SubscriptionRepository
	notifs    ports.NotificationRepository
}

func NewAppService(eventBus ports.EventBus, subs ports.SubscriptionRepository, notifs ports.NotificationRepository, notifiers ...ports.Notifier) *AppService {
	return &AppService{eventBus: eventBus, subs: subs, notifs: notifs, notifiers: notifiers}
}

func (a *AppService) Run(ctx context.Context) {
	ch, unsubscribe := a.eventBus.Subscribe()
	defer unsubscribe()
	for {
		select {
		case <-ctx.Done():
			return
		case evt := <-ch:
			a.dispatch(evt)
		}
	}
}

func (a *AppService) dispatch(evt domain.TransactionEvent) {
	// Look up subscribers by address on this chain and notify each chat
	subs, err := a.subs.ListSubscribersByAddress(context.Background(), evt.Blockchain, evt.WalletID)
	if err != nil {
		log.Printf("list subs error: %v", err)
		return
	}

	for _, s := range subs {
		log.Printf("Processing notification for chat %s, address %s", s.ChatID, evt.WalletID)

		// Save notification
		notification := domain.Notification{
			ChatID:     s.ChatID,
			Blockchain: evt.Blockchain,
			Address:    evt.WalletID,
			TxHash:     evt.TxHash,
			Direction:  evt.Direction,
			Amount:     evt.Amount,
			Currency:   evt.Currency,
			Timestamp:  evt.Timestamp,
		}

		log.Printf("Attempting to save notification: %+v", notification)
		if err := a.notifs.Save(context.Background(), notification); err != nil {
			log.Printf("❌ Failed to save notification for chat %s: %v", s.ChatID, err)
		} else {
			log.Printf("✅ Successfully saved notification for chat %s", s.ChatID)
		}
		for _, n := range a.notifiers {
			if err := n.SendAlert(s.ChatID, evt); err != nil {
				log.Printf("notifier error: %v", err)
			}
		}
	}
}

// APIService defines application use cases exposed to HTTP handlers.
type APIService struct {
	wallets ports.WalletRepository
	subs    ports.SubscriptionRepository
	notifs  ports.NotificationRepository
}

// NewAPIService wires repositories used by the HTTP API layer.
func NewAPIService(wallets ports.WalletRepository, subs ports.SubscriptionRepository, notifs ports.NotificationRepository) *APIService {
	return &APIService{wallets: wallets, subs: subs, notifs: notifs}
}

const demoUserID = "u-demo"

// HeaderInfo is returned for the header section.
type HeaderInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// DashboardSummary represents a simple dashboard view.
type DashboardSummary struct {
	Blockchain string   `json:"blockchain,omitempty"`
	Addresses  []string `json:"addresses"`
	Count      int      `json:"count"`
}

// HeaderInfo returns static header details for the frontend.
func (s *APIService) HeaderInfo() HeaderInfo {
	return HeaderInfo{
		Title:   "Wallet Transaction Notifier",
		Version: "v1",
	}
}

// DashboardSummary builds a lightweight dashboard from subscriptions.
func (s *APIService) DashboardSummary(ctx context.Context, blockchain string) (DashboardSummary, error) {
	if blockchain == "" {
		blockchain = "ethereum"
	}
	addrs, err := s.subs.GetUniqueAddresses(ctx, blockchain)
	if err != nil {
		return DashboardSummary{}, err
	}
	return DashboardSummary{
		Blockchain: blockchain,
		Addresses:  addrs,
		Count:      len(addrs),
	}, nil
}

// ListWallets lists wallets for the single demo user.
func (s *APIService) ListWallets(ctx context.Context) ([]domain.Wallet, error) {
	return s.wallets.ListByUser(ctx, demoUserID)
}

// CreateWallet creates a new wallet for the demo user.
func (s *APIService) CreateWallet(ctx context.Context, blockchain, address string) (domain.Wallet, error) {
	w := domain.Wallet{
		UserID:     demoUserID,
		Blockchain: blockchain,
		Address:    address,
		CreatedAt:  time.Now(),
	}
	if err := s.wallets.Create(ctx, w); err != nil {
		return domain.Wallet{}, err
	}
	return w, nil
}

// DeleteWallet deletes a wallet for the demo user.
func (s *APIService) DeleteWallet(ctx context.Context, id string) error {
	return s.wallets.Delete(ctx, demoUserID, id)
}

// ListActivity returns recent notifications for a given chat/blockchain/address.
func (s *APIService) ListActivity(ctx context.Context, chatID, blockchain, address string, limit int) ([]domain.Notification, error) {
	return s.notifs.ListByAddress(ctx, chatID, blockchain, address, limit)
}

// ListSubscriptions lists subscriptions for a chat/blockchain.
func (s *APIService) ListSubscriptions(ctx context.Context, chatID, blockchain string) ([]domain.Subscription, error) {
	return s.subs.ListSubscriptions(ctx, chatID, blockchain)
}

// AddSubscription creates a subscription.
func (s *APIService) AddSubscription(ctx context.Context, chatID, blockchain, address string) error {
	sub := domain.Subscription{
		ChatID:     chatID,
		Blockchain: blockchain,
		Address:    address,
	}
	return s.subs.AddSubscription(ctx, sub)
}

// RemoveSubscription removes a subscription.
func (s *APIService) RemoveSubscription(ctx context.Context, chatID, blockchain, address string) error {
	return s.subs.RemoveSubscription(ctx, chatID, blockchain, address)
}
