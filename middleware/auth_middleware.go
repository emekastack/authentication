package middleware

import (
	"strings"

	"github.com/emeka/authentication/services"
	"github.com/emeka/authentication/utils"
	"github.com/gin-gonic/gin"
)

const (
	AuthorizationHeader = "Authorization"
	BearerPrefix        = "Bearer "
	UserContextKey      = "user"
)

func AuthMiddleware(authService services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			utils.RespondUnauthorized(c, "Missing authorization header")
			c.Abort()
			return
		}

		// Check if it starts with "Bearer "
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			utils.RespondUnauthorized(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		// Extract token
		token := strings.TrimPrefix(authHeader, BearerPrefix)
		if token == "" {
			utils.RespondUnauthorized(c, "Missing token")
			c.Abort()
			return
		}

		// Validate token
		claims, err := authService.ValidateToken(token, false)
		if err != nil {
			utils.RespondUnauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		// Set user claims in context
		c.Set(UserContextKey, claims)

		c.Next()
	}
}
