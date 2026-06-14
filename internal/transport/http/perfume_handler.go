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
func (h *PerfumeHandler) List(c *gin.Context) {
	perfumes, err := h.catalog.ListPerfumes(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPerfumeDTOs(perfumes))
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
