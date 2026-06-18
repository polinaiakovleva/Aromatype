package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/infrastructure/telegram"
)

// WebAuthHandler handles Telegram Login Widget auth for the web frontend.
type WebAuthHandler struct {
	botToken string
	jwt      *auth.Service
}

func NewWebAuthHandler(botToken string, jwt *auth.Service) *WebAuthHandler {
	return &WebAuthHandler{botToken: botToken, jwt: jwt}
}

func (h *WebAuthHandler) Login(c *gin.Context) {
	var fields map[string]string
	if err := c.ShouldBindJSON(&fields); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}

	webAuthData, err := telegram.VerifyWebLogin(fields, h.botToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Ошибка авторизации"})
		return
	}

	token, err := h.jwt.Issue(webAuthData.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":       token,
		"telegram_id": webAuthData.ID,
	})
}
