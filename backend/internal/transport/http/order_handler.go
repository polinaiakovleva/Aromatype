package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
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
		Items []struct {
			PerfumeID   int `json:"perfume_id"`
			Quantity    int `json:"quantity"`
			AmountCents int `json:"amount_cents"`
		} `json:"items"`
		Currency        string `json:"currency"`
		Phone           string `json:"phone"`
		Email           string `json:"email"`
		DeliveryAddress string `json:"delivery_address"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}
	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Корзина пуста"})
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

	items := make([]domain.OrderItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, domain.OrderItemInput{
			PerfumeID:   it.PerfumeID,
			Quantity:    it.Quantity,
			AmountCents: it.AmountCents,
		})
	}

	order, err := h.orders.CreateOrder(c.Request.Context(), tgID, items, req.Currency, req.Phone, req.Email, req.DeliveryAddress)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyOrder) || errors.Is(err, domain.ErrInvalidOrderItem) {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректные позиции заказа"})
			return
		}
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
		itemDTOs := make([]OrderItemDTO, 0, len(o.Items))
		for _, it := range o.Items {
			itemDTOs = append(itemDTOs, OrderItemDTO{
				PerfumeID:    it.PerfumeID,
				PerfumeName:  it.PerfumeName,
				PerfumeBrand: it.PerfumeBrand,
				Quantity:     it.Quantity,
				AmountCents:  it.AmountCents,
			})
		}
		dtos = append(dtos, OrderDTO{
			ID:              o.ID,
			Items:           itemDTOs,
			Status:          string(o.Status),
			AmountCents:     o.AmountCents,
			Currency:        o.Currency,
			Phone:           o.Phone,
			Email:           o.Email,
			DeliveryAddress: o.DeliveryAddress,
			CreatedAt:       o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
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

func (h *OrderHandler) Pay(c *gin.Context) {
	tgID := webTelegramID(c)

	var orderID int
	if _, err := fmt.Sscan(c.Param("id"), &orderID); err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный id заказа"})
		return
	}

	confirmationURL, err := h.orders.Pay(c.Request.Context(), tgID, orderID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrOrderNotFound):
			c.JSON(http.StatusNotFound, gin.H{"detail": "Заказ не найден"})
		case errors.Is(err, domain.ErrOrderNotPending):
			c.JSON(http.StatusConflict, gin.H{"detail": "Заказ уже оплачен или отменён"})
		default:
			log.Printf("Pay error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"detail": "Не удалось создать платёж"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"confirmation_url": confirmationURL})
}

func (h *OrderHandler) Webhook(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	provider := c.GetHeader("X-Payment-Provider")
	log.Printf("webhook received, provider: %s, body length: %d", provider, len(body))

	var payload struct {
		Event  string `json:"event"`
		Object struct {
			ID string `json:"id"`
		} `json:"object"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Object.ID == "" {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}

	if err := h.orders.ConfirmPayment(c.Request.Context(), payload.Object.ID); err != nil {
		log.Printf("ConfirmPayment error: %v", err)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
