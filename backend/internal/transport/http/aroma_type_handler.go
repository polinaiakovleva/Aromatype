package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

type AromaTypeHandler struct {
	service *usecase.AromaTypeService
}

func NewAromaTypeHandler(service *usecase.AromaTypeService) *AromaTypeHandler {
	return &AromaTypeHandler{service: service}
}

// POST /api/v1/aroma-type/analyze  (TMA auth)
// POST /api/web/aroma-type/analyze (JWT auth)
func (h *AromaTypeHandler) Analyze(c *gin.Context) {
	var answers map[string]string
	if err := c.ShouldBindJSON(&answers); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}

	tgID := telegramID(c)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	aromaType, explanation, err := h.service.Analyze(ctx, tgID, answers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Внутренняя ошибка сервера"})
		return
	}

	_, scores := h.service.ClassifyAromaType(answers)

	c.JSON(http.StatusOK, gin.H{
		"aroma_type":  string(aromaType),
		"explanation": explanation.Explanation,
		"families":    explanation.Families,
		"scores": gin.H{
			"amplifier":   scores.Amplifier,
			"transformer": scores.Transformer,
			"refiner":     scores.Refiner,
			"reactor":     scores.Reactor,
		},
	})
}
