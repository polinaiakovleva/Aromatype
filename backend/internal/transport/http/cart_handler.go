package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

type CartHandler struct {
	cart *usecase.CartService
}

func NewCartHandler(cart *usecase.CartService) *CartHandler {
	return &CartHandler{cart: cart}
}

// GET /api/v1/cart
func (h *CartHandler) Get(c *gin.Context) {
	items, err := h.cart.GetCart(c.Request.Context(), telegramID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toCartResponseDTO(items))
}

// POST /api/v1/cart
func (h *CartHandler) Add(c *gin.Context) {
	var body PerfumeIDRequestDTO
	if err := c.ShouldBindJSON(&body); err != nil || body.PerfumeID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}
	if err := h.cart.AddToCart(c.Request.Context(), telegramID(c), body.PerfumeID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusCreated)
}

// POST /api/v1/cart/:id/increment
func (h *CartHandler) Increment(c *gin.Context) {
	id, ok := perfumeIDParam(c)
	if !ok {
		return
	}
	if err := h.cart.Increment(c.Request.Context(), telegramID(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /api/v1/cart/:id/decrement
func (h *CartHandler) Decrement(c *gin.Context) {
	id, ok := perfumeIDParam(c)
	if !ok {
		return
	}
	if err := h.cart.Decrement(c.Request.Context(), telegramID(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /api/v1/cart/:id
func (h *CartHandler) Remove(c *gin.Context) {
	id, ok := perfumeIDParam(c)
	if !ok {
		return
	}
	if err := h.cart.RemoveFromCart(c.Request.Context(), telegramID(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func perfumeIDParam(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный id"})
		return 0, false
	}
	return id, true
}
