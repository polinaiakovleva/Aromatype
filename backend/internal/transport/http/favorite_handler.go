package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

type FavoriteHandler struct {
	favorites *usecase.FavoriteService
}

func NewFavoriteHandler(favorites *usecase.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{favorites: favorites}
}

// GET /api/v1/favorites
func (h *FavoriteHandler) Get(c *gin.Context) {
	perfumes, err := h.favorites.GetFavorites(c.Request.Context(), telegramID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPerfumeDTOs(perfumes))
}

// POST /api/v1/favorites
func (h *FavoriteHandler) Add(c *gin.Context) {
	var body PerfumeIDRequestDTO
	if err := c.ShouldBindJSON(&body); err != nil || body.PerfumeID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}
	if err := h.favorites.AddFavorite(c.Request.Context(), telegramID(c), body.PerfumeID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusCreated)
}

// DELETE /api/v1/favorites/:id
func (h *FavoriteHandler) Remove(c *gin.Context) {
	id, ok := perfumeIDParam(c)
	if !ok {
		return
	}
	if err := h.favorites.RemoveFavorite(c.Request.Context(), telegramID(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
