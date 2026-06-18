package http

import (
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

type OrderHandler struct {
	orders *usecase.OrderService
}

func NewOrderHandler(orders *usecase.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	tgID := webTelegramID(c)

	var req struct {
		PerfumeID   int    `json:"perfume_id"`
		AmountCents int    `json:"amount_cents"`
		Currency    string `json:"currency"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}
	if req.AmountCents <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "amount_cents должен быть больше 0"})
		return
	}
	if req.Currency == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "currency обязателен"})
		return
	}

	order, err := h.orders.CreateOrder(c.Request.Context(), tgID, req.PerfumeID, req.AmountCents, req.Currency)
	if err != nil {
		log.Printf("CreateOrder error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": order.ID,
		"status":   "pending",
	})
}

func (h *OrderHandler) Webhook(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	provider := c.GetHeader("X-Payment-Provider")
	log.Printf("webhook received, provider: %s, body length: %d", provider, len(body))
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
