package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
	"aromatype/internal/usecase"
)

type AromaTypeHandler struct {
	service *usecase.AromaTypeService
}

func NewAromaTypeHandler(service *usecase.AromaTypeService) *AromaTypeHandler {
	return &AromaTypeHandler{service: service}
}

// toAromaRecommendationDTOs converts matching perfumes to the standard recommendation format.
// Uses a generic reason so the same PerfumeCard component can render these.
func toAromaRecommendationDTOs(perfumes []domain.Perfume) []RecommendationDTO {
	out := make([]RecommendationDTO, 0, len(perfumes))
	for _, p := range perfumes {
		out = append(out, RecommendationDTO{
			Perfume: toPerfumeDTO(p),
			Reason:  "Подходит для вашего аромотипа",
		})
	}
	return out
}

// Survey handles POST /api/v1/aroma-type/survey (TMA) and POST /api/web/aroma-type/survey (JWT).
// Accepts 7-answer map, runs scoring + LLM explanation, persists result, returns classified type.
func (h *AromaTypeHandler) Survey(c *gin.Context) {
	var answers map[string]string
	if err := c.ShouldBindJSON(&answers); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}

	tgID := telegramID(c)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	aromaType, explanation, recs, err := h.service.Analyze(ctx, tgID, answers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Внутренняя ошибка сервера"})
		return
	}

	_, scores := h.service.ClassifyAromaType(answers)

	c.JSON(http.StatusOK, gin.H{
		"aroma_type":      string(aromaType),
		"explanation":     explanation.Explanation,
		"families":        explanation.Families,
		"recommendations": toAromaRecommendationDTOs(recs),
		"scores": gin.H{
			"amplifier":   scores.Amplifier,
			"transformer": scores.Transformer,
			"refiner":     scores.Refiner,
			"reactor":     scores.Reactor,
		},
	})
}

// Get handles GET /api/v1/aroma-type (TMA) and GET /api/web/aroma-type (JWT).
// Returns has_result=false when the user has not yet completed the survey.
func (h *AromaTypeHandler) Get(c *gin.Context) {
	tgID := telegramID(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, recs, matchingIDs, found, err := h.service.GetResult(ctx, tgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Внутренняя ошибка сервера"})
		return
	}

	if !found {
		c.JSON(http.StatusOK, gin.H{"has_result": false})
		return
	}

	var families []string
	_ = json.Unmarshal(result.Families, &families)

	c.JSON(http.StatusOK, gin.H{
		"has_result":           true,
		"aroma_type":           result.AromaType,
		"explanation":          result.Explanation,
		"families":             families,
		"recommendations":      toAromaRecommendationDTOs(recs),
		"completed_at":         result.CompletedAt,
		"matching_perfume_ids": matchingIDs,
	})
}
