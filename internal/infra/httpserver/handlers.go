package httpserver

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/you/wallet_transaction_notifier/internal/services"
)

// HealthHandler returns service health.
func HealthHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// HeaderHandler exposes basic header information for the frontend header section.
func HeaderHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		info := api.HeaderInfo()
		return c.JSON(http.StatusOK, info)
	}
}

// DashboardHandler returns a simple dashboard summary (counts and addresses).
func DashboardHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		blockchain := c.QueryParam("blockchain")
		summary, err := api.DashboardSummary(c.Request().Context(), blockchain)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, summary)
	}
}

// ListWalletsHandler returns wallets for the single-tenant demo user.
func ListWalletsHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		items, err := api.ListWallets(c.Request().Context())
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, items)
	}
}

// CreateWalletRequest is the payload for creating a wallet.
type CreateWalletRequest struct {
	Blockchain string `json:"blockchain"`
	Address    string `json:"address"`
}

// CreateWalletHandler creates a new wallet for the demo user.
func CreateWalletHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req CreateWalletRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		}
		if req.Blockchain == "" || req.Address == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "blockchain and address are required"})
		}

		w, err := api.CreateWallet(c.Request().Context(), req.Blockchain, req.Address)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, w)
	}
}

// DeleteWalletHandler deletes a wallet by id for the demo user.
func DeleteWalletHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")
		if id == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "id is required"})
		}
		if err := api.DeleteWallet(c.Request().Context(), id); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.NoContent(http.StatusNoContent)
	}
}

// ActivityHandler lists recent notifications for a specific chat/blockchain/address.
func ActivityHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		chatID := c.QueryParam("chatId")
		blockchain := c.QueryParam("blockchain")
		address := c.QueryParam("address")
		if chatID == "" || blockchain == "" || address == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "chatId, blockchain and address are required"})
		}

		limitStr := c.QueryParam("limit")
		limit := 50
		if limitStr != "" {
			if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
				limit = v
			}
		}

		items, err := api.ListActivity(c.Request().Context(), chatID, blockchain, address, limit)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, items)
	}
}

// ListSubscriptionsHandler lists subscriptions for a chat and blockchain (settings section).
func ListSubscriptionsHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		chatID := c.QueryParam("chatId")
		blockchain := c.QueryParam("blockchain")
		if chatID == "" || blockchain == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "chatId and blockchain are required"})
		}

		items, err := api.ListSubscriptions(c.Request().Context(), chatID, blockchain)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, items)
	}
}

// SubscriptionRequest is used for add/remove subscription endpoints.
type SubscriptionRequest struct {
	ChatID     string `json:"chatId"`
	Blockchain string `json:"blockchain"`
	Address    string `json:"address"`
}

// AddSubscriptionHandler adds a new subscription (settings section).
func AddSubscriptionHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req SubscriptionRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		}
		if req.ChatID == "" || req.Blockchain == "" || req.Address == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "chatId, blockchain and address are required"})
		}

		if err := api.AddSubscription(c.Request().Context(), req.ChatID, req.Blockchain, req.Address); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.NoContent(http.StatusCreated)
	}
}

// RemoveSubscriptionHandler removes an existing subscription (settings section).
func RemoveSubscriptionHandler(api *services.APIService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := SubscriptionRequest{
			ChatID:     c.QueryParam("chatId"),
			Blockchain: c.QueryParam("blockchain"),
			Address:    c.QueryParam("address"),
		}

		// Backward-compatible fallback for clients that still send JSON body.
		if req.ChatID == "" || req.Blockchain == "" || req.Address == "" {
			var bodyReq SubscriptionRequest
			if err := c.Bind(&bodyReq); err == nil {
				if req.ChatID == "" {
					req.ChatID = bodyReq.ChatID
				}
				if req.Blockchain == "" {
					req.Blockchain = bodyReq.Blockchain
				}
				if req.Address == "" {
					req.Address = bodyReq.Address
				}
			}
		}
		if req.ChatID == "" || req.Blockchain == "" || req.Address == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "chatId, blockchain and address are required"})
		}

		if err := api.RemoveSubscription(c.Request().Context(), req.ChatID, req.Blockchain, req.Address); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.NoContent(http.StatusNoContent)
	}
}
