package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	tokenapp "github.com/longkeyy/coding-plan-admin/internal/application/token"
)

const TokenKey = "token"

func APIKeyAuth(tokenSvc *tokenapp.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Support Anthropic "x-api-key: sk-..." and OpenAI "Authorization: Bearer sk-..."
		key := c.GetHeader("x-api-key")
		if key == "" {
			authHeader := c.GetHeader("Authorization")
			key = strings.TrimPrefix(authHeader, "Bearer ")
			if key == authHeader {
				key = ""
			}
		}
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"message": "missing or invalid API key",
					"type":    "invalid_request_error",
				},
			})
			return
		}

		tok, err := tokenSvc.FindByKey(c.Request.Context(), key)
		if err != nil || tok == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"message": "invalid API key",
					"type":    "invalid_request_error",
				},
			})
			return
		}

		if !tok.IsActive() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"message": "API key is disabled or expired",
					"type":    "invalid_request_error",
				},
			})
			return
		}

		if tok.IsMonthlyQuotaExceeded() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"message": "monthly quota exceeded",
					"type":    "quota_exceeded",
				},
			})
			return
		}

		c.Set(TokenKey, tok)
		c.Next()
	}
}
