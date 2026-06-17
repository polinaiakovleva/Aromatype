package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

const ctxTelegramID = "telegram_id"

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PATCH, DELETE")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Telegram-Init-Data")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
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
	v, ok := c.Get(ctxTelegramID)
	if !ok {
		return 0
	}
	id, _ := v.(int64)
	return id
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
