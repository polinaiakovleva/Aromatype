package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
	"aromatype/internal/usecase"
)

type RecommendationHandler struct {
	recommendations *usecase.RecommendationService
}

func NewRecommendationHandler(recommendations *usecase.RecommendationService) *RecommendationHandler {
	return &RecommendationHandler{recommendations: recommendations}
}

// POST /api/v1/survey
func (h *RecommendationHandler) Survey(c *gin.Context) {
	var req SurveyRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}

	survey := domain.SurveyInput{
		Lifestyle: req.Lifestyle,
		Mood:      req.Mood,
		Occasion:  req.Occasion,
		Season:    req.Season,
		Intensity: req.Intensity,
	}

	profile, err := h.recommendations.Recommend(c.Request.Context(), survey)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, toSurveyResponseDTO(profile))
}
