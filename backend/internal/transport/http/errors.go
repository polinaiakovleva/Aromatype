package http

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
)

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrPerfumeNotFound):
		c.JSON(http.StatusNotFound, gin.H{"detail": "Аромат не найден"})

	case errors.Is(err, domain.ErrNotInCart):
		c.JSON(http.StatusNotFound, gin.H{"detail": "Товара нет в корзине"})

	case errors.Is(err, domain.ErrNotInFavorites):
		c.JSON(http.StatusNotFound, gin.H{"detail": "Аромата нет в избранном"})

	case errors.Is(err, domain.ErrIncompleteSurvey):
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Не все поля анкеты заполнены"})

	case errors.Is(err, domain.ErrInvalidGender):
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Недопустимое значение пола"})

	case errors.Is(err, domain.ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Не авторизован"})

	default:
		log.Printf("internal error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Внутренняя ошибка сервера"})
	}
}
