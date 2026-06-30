package http

import (
	"fmt"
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
		PerfumeID       int    `json:"perfume_id"`
		AmountCents     int    `json:"amount_cents"`
		Currency        string `json:"currency"`
		Phone           string `json:"phone"`
		Email           string `json:"email"`
		DeliveryAddress string `json:"delivery_address"`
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
	if req.Phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "phone обязателен"})
		return
	}
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "email обязателен"})
		return
	}
	if req.DeliveryAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "delivery_address обязателен"})
		return
	}

	order, err := h.orders.CreateOrder(c.Request.Context(), tgID, req.PerfumeID, req.AmountCents, req.Currency, req.Phone, req.Email, req.DeliveryAddress)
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

func (h *OrderHandler) GetOrders(c *gin.Context) {
	tgID := webTelegramID(c)
	orders, err := h.orders.GetUserOrders(c.Request.Context(), tgID)
	if err != nil {
		log.Printf("GetUserOrders error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка сервера"})
		return
	}
	dtos := make([]OrderDTO, 0, len(orders))
	for _, o := range orders {
		dtos = append(dtos, OrderDTO{
			ID:          o.ID,
			PerfumeID:   o.PerfumeID,
			Status:      string(o.Status),
			AmountCents: o.AmountCents,
			Currency:    o.Currency,
			CreatedAt:   o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	c.JSON(http.StatusOK, gin.H{"orders": dtos})
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	tgID := webTelegramID(c)

	var orderID int
	if _, err := fmt.Sscan(c.Param("id"), &orderID); err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный id заказа"})
		return
	}

	if err := h.orders.CancelOrder(c.Request.Context(), tgID, orderID); err != nil {
		log.Printf("CancelOrder error: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"detail": "Заказ не найден или уже нельзя отменить"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *OrderHandler) Webhook(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	provider := c.GetHeader("X-Payment-Provider")
	log.Printf("webhook received, provider: %s, body length: %d", provider, len(body))
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
