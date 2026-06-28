package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/infrastructure/telegram"
	"aromatype/internal/usecase"
)

// WebAuthHandler handles Telegram auth for the web frontend.
// Supports both Login Widget (POST /auth/telegram) and TMA initData (POST /auth/tma).
type WebAuthHandler struct {
	botToken string
	jwt      *auth.Service
	verifier usecase.AuthVerifier
}

func NewWebAuthHandler(botToken string, jwt *auth.Service, verifier usecase.AuthVerifier) *WebAuthHandler {
	return &WebAuthHandler{botToken: botToken, jwt: jwt, verifier: verifier}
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

// TMALogin handles seamless auth from the Telegram Mini App.
// Accepts raw initData from window.Telegram.WebApp.initData, verifies it,
// and returns a JWT alongside the user's profile.
func (h *WebAuthHandler) TMALogin(c *gin.Context) {
	var req struct {
		InitData string `json:"init_data"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.InitData == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Неверный формат запроса"})
		return
	}

	telegramID, err := h.verifier.Verify(req.InitData)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Ошибка авторизации"})
		return
	}

	userData, _ := telegram.ParseInitDataUser(req.InitData)

	token, err := h.jwt.Issue(telegramID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":       token,
		"telegram_id": telegramID,
		"first_name":  userData.FirstName,
		"last_name":   userData.LastName,
		"username":    userData.Username,
		"photo_url":   userData.PhotoURL,
	})
}
