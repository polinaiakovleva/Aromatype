package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
	"aromatype/internal/usecase"
)

type AdminHandler struct {
	catalog *usecase.CatalogService
}

func NewAdminHandler(catalog *usecase.CatalogService) *AdminHandler {
	return &AdminHandler{catalog: catalog}
}

// POST /admin/perfumes
func (h *AdminHandler) Create(c *gin.Context) {
	var in PerfumeInputDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}
	if in.Name == "" || in.Brand == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "name и brand обязательны"})
		return
	}

	id, err := h.catalog.CreatePerfume(c.Request.Context(), fromPerfumeInputDTO(in))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// POST /admin/perfumes/bulk
func (h *AdminHandler) Bulk(c *gin.Context) {
	var list []PerfumeInputDTO
	if err := c.ShouldBindJSON(&list); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}

	perfumes := make([]domain.Perfume, 0, len(list))
	for _, in := range list {
		perfumes = append(perfumes, fromPerfumeInputDTO(in))
	}

	ids, err := h.catalog.ImportPerfumes(c.Request.Context(), perfumes)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"created": len(ids), "ids": ids})
}

// GET /admin/perfumes
func (h *AdminHandler) List(c *gin.Context) {
	perfumes, err := h.catalog.ListPerfumes(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPerfumeDTOs(perfumes))
}

// DELETE /admin/perfumes/:id
func (h *AdminHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный id"})
		return
	}
	if err := h.catalog.DeletePerfume(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
