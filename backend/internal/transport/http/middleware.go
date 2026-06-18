package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

const ctxTelegramID = "telegram_id"

func CORS(webOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowed := "http://localhost:3000"
		if webOrigin != "" && origin == webOrigin {
			allowed = webOrigin
		} else if origin == "http://localhost:3000" || origin == "http://localhost:5173" {
			allowed = origin
		}
		c.Header("Access-Control-Allow-Origin", allowed)
		c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Telegram-Init-Data")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func TelegramAuth(verifier usecase.AuthVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		initData := c.GetHeader("X-Telegram-Init-Data")
		id, err := verifier.Verify(initData)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Не авторизован"})
			return
		}
		c.Set(ctxTelegramID, id)
		c.Next()
	}
}

func telegramID(c *gin.Context) int64 {
	if v, ok := c.Get(ctxTelegramID); ok {
		if id, ok := v.(int64); ok && id != 0 {
			return id
		}
	}
	if v, ok := c.Get(ctxWebTelegramID); ok {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}

func AdminAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if secret == "" {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"detail": "Админ-доступ не настроен"})
			return
		}
		if c.GetHeader("Authorization") != "Bearer "+secret {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Неверный токен"})
			return
		}
		c.Next()
	}
}
