package http

import (
	"context"
	"net/http"
	"time"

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
		Gender:    req.Gender,
		Occasion:  req.Occasion,
		Season:    req.Season,
		Mood:      req.Mood,
		Intensity: req.Intensity,
		Families:  req.Families,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 125*time.Second)
	defer cancel()

	profile, err := h.recommendations.Recommend(ctx, survey)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, toSurveyResponseDTO(profile))
}
