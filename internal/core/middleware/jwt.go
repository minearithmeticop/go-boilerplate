package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"microservice/internal/modules/auth/service"
	"microservice/pkg/response"
)

// JWTAuthMiddleware provides JWT authentication middleware
func JWTAuthMiddleware(jwtService service.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "Authorization header is required", "UNAUTHORIZED")
			c.Abort()
			return
		}

		// Extract the token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Error(c, http.StatusUnauthorized, "Invalid authorization format", "UNAUTHORIZED")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate the token
		claims, err := jwtService.ValidateAccessToken(tokenString)
		if err != nil {
			var status int
			var message, code string

			if err == service.ErrExpiredToken {
				status = http.StatusUnauthorized
				message = "Token has expired"
				code = "TOKEN_EXPIRED"
			} else {
				status = http.StatusUnauthorized
				message = "Invalid token"
				code = "INVALID_TOKEN"
			}

			response.Error(c, status, message, code)
			c.Abort()
			return
		}

		// Extract user information from claims
		username, _ := (*claims)["username"].(string)
		email, _ := (*claims)["email"].(string)
		groups, _ := (*claims)["groups"].([]interface{})

		// Set user info in context for later use
		c.Set("user", map[string]interface{}{
			"username": username,
			"email":    email,
			"groups":   groups,
		})

		c.Next()
	}
}
