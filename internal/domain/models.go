package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           string    `json:"_id" bson:"_id,omitempty"`
	Email        string    `json:"email" bson:"email"`
	PasswordHash string    `json:"passwordHash" bson:"passwordHash"`
	Plan         string    `json:"plan" bson:"plan"`
	CreatedAt    time.Time `json:"createdAt" bson:"createdAt"`
}

type Wallet struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID     string             `json:"userId" bson:"userId"`
	Blockchain string             `json:"blockchain" bson:"blockchain"`
	Address    string             `json:"address" bson:"address"`
	CreatedAt  time.Time          `json:"createdAt" bson:"createdAt"`
}

type Alert struct {
	ID        string         `json:"_id" bson:"_id,omitempty"`
	UserID    string         `json:"userId" bson:"userId"`
	Type      string         `json:"type" bson:"type"`
	Config    map[string]any `json:"config" bson:"config"`
	CreatedAt time.Time      `json:"createdAt" bson:"createdAt"`
}

type Direction string

const (
	DirectionIncoming Direction = "incoming"
	DirectionOutgoing Direction = "outgoing"
)

type TransactionEvent struct {
	WalletID   string    `json:"walletId" bson:"walletId"`
	Blockchain string    `json:"blockchain" bson:"blockchain"`
	TxHash     string    `json:"txHash" bson:"txHash"`
	Direction  Direction `json:"direction" bson:"direction"`
	Amount     float64   `json:"amount" bson:"amount"`
	Currency   string    `json:"currency" bson:"currency"`
	Timestamp  int64     `json:"timestamp" bson:"timestamp"`
}

// Subscription ties a chat to a blockchain/address.
type Subscription struct {
	ChatID     string `bson:"chatId" json:"chatId"`
	Blockchain string `json:"blockchain" bson:"blockchain"`
	Address    string `json:"address" bson:"address"`
}

// UserState represents the current state of a user in the bot conversation
type UserState string

const (
	StateIdle              UserState = "idle"
	StateSelectBlockchain  UserState = "select_blockchain"
	StateAddAddress        UserState = "add_address"
	StateRemoveAddress     UserState = "remove_address"
	StateViewNotifications UserState = "view_notifications"
)

// TelegramSession represents a user's session state
type TelegramSession struct {
	ChatID     string    `json:"chatId" bson:"chatId"`
	State      UserState `json:"state" bson:"state"`
	LastAction string    `json:"lastAction,omitempty" bson:"lastAction,omitempty"`
	CreatedAt  time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt" bson:"updatedAt"`
}

// Notification log for a chat/address.
type Notification struct {
	ChatID     string    `json:"chatId" bson:"chatId"`
	Blockchain string    `json:"blockchain" bson:"blockchain"`
	Address    string    `json:"address" bson:"address"`
	TxHash     string    `json:"txHash" bson:"txHash"`
	Direction  Direction `json:"direction" bson:"direction"`
	Amount     float64   `json:"amount" bson:"amount"`
	Currency   string    `json:"currency" bson:"currency"`
	Timestamp  int64     `json:"timestamp" bson:"timestamp"`
}
