package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

type PerfumeHandler struct {
	catalog *usecase.CatalogService
}

func NewPerfumeHandler(catalog *usecase.CatalogService) *PerfumeHandler {
	return &PerfumeHandler{catalog: catalog}
}

// GET /api/v1/perfumes
// Supports optional ?limit=N&offset=N for pagination.
// Without params returns full list (backwards compat).
// With params returns {"items":[...],"total":N,"limit":N,"offset":N}.
func (h *PerfumeHandler) List(c *gin.Context) {
	limitStr := c.Query("limit")
	if limitStr == "" {
		perfumes, err := h.catalog.ListPerfumes(c.Request.Context())
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, toPerfumeDTOs(perfumes))
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный limit"})
		return
	}
	offset, _ := strconv.Atoi(c.Query("offset"))
	if offset < 0 {
		offset = 0
	}

	perfumes, total, err := h.catalog.ListPerfumesPaged(c.Request.Context(), limit, offset)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":  toPerfumeDTOs(perfumes),
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GET /api/v1/perfumes/:id
func (h *PerfumeHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный id"})
		return
	}
	perfume, err := h.catalog.GetPerfume(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPerfumeDTO(perfume))
}
