package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"aromatype/internal/infrastructure/auth"
)

const ctxWebTelegramID = "web_telegram_id"

// RequireWebAuth validates the JWT in "Authorization: Bearer <token>".
// On success, sets web_telegram_id (int64) in the Gin context.
func RequireWebAuth(jwtSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Не авторизован"})
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		telegramID, err := jwtSvc.Verify(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Не авторизован"})
			return
		}
		c.Set(ctxWebTelegramID, telegramID)
		c.Next()
	}
}

func webTelegramID(c *gin.Context) int64 {
	v, _ := c.Get(ctxWebTelegramID)
	id, _ := v.(int64)
	return id
}
