package httpserver

import (
	"context"
	"fmt"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/you/wallet_transaction_notifier/internal/config"
	"github.com/you/wallet_transaction_notifier/internal/ports"
	"github.com/you/wallet_transaction_notifier/internal/services"
)

type Server struct {
	cfg     config.Config
	eb      ports.EventBus
	echo    *echo.Echo
	addr    string
	closed  bool
	wallets ports.WalletRepository
	api     *services.APIService
}

func NewServer(cfg config.Config, eb ports.EventBus, wallets ports.WalletRepository, subs ports.SubscriptionRepository, notifs ports.NotificationRepository) *Server {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.DELETE, echo.PUT, echo.OPTIONS},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	s := &Server{
		cfg:     cfg,
		eb:      eb,
		echo:    e,
		addr:    fmt.Sprintf(":%s", cfg.AppPort),
		wallets: wallets,
	}
	s.api = services.NewAPIService(wallets, subs, notifs)
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.echo.GET("/health", HealthHandler)

	// Header (top bar panel)
	s.echo.GET("/header", HeaderHandler(s.api))

	// Dashboard section
	s.echo.GET("/dashboard", DashboardHandler(s.api))

	// Wallet section
	s.echo.GET("/wallets", ListWalletsHandler(s.api))
	s.echo.POST("/wallets", CreateWalletHandler(s.api))
	s.echo.DELETE("/wallets/:id", DeleteWalletHandler(s.api))

	// Activity section
	s.echo.GET("/activity", ActivityHandler(s.api))

	// Settings section (subscriptions management)
	s.echo.GET("/settings/subscriptions", ListSubscriptionsHandler(s.api))
	s.echo.POST("/settings/subscriptions", AddSubscriptionHandler(s.api))
	s.echo.DELETE("/settings/subscriptions", RemoveSubscriptionHandler(s.api))
}

func (s *Server) Start() error {
	log.Printf("API listening on %s", s.addr)
	return s.echo.Start(s.addr)
}

func (s *Server) Stop(ctx context.Context) error {
	if s.closed {
		return nil
	}
	s.closed = true
	return s.echo.Shutdown(ctx)
}
