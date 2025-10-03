package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates JWT tokens
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"MISSING_TOKEN",
				"Authorization token is required",
				"Authorization header is missing",
			))
			c.Abort()
			return
		}

		// Check if token has Bearer prefix
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"INVALID_TOKEN_FORMAT",
				"Invalid token format",
				"Token must be in format: Bearer <token>",
			))
			c.Abort()
			return
		}

		token := tokenParts[1]

		// Validate token
		claims, err := jwtManager.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"INVALID_TOKEN",
				"Invalid or expired token",
				err.Error(),
			))
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// RequireRole middleware checks if user has required role
func RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				"UNAUTHORIZED",
				"User not authenticated",
				"Role information not found in context",
			))
			c.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
				"INTERNAL_ERROR",
				"Invalid role type",
				"Role information is corrupted",
			))
			c.Abort()
			return
		}

		if userRole != requiredRole {
			c.JSON(http.StatusForbidden, models.NewErrorResponse(
				"INSUFFICIENT_PERMISSIONS",
				"Insufficient permissions",
				fmt.Sprintf("Required role: %s, User role: %s", requiredRole, userRole),
			))
			c.Abort()
			return
		}

		c.Next()
	}
}

// OptionalAuth middleware validates JWT tokens but doesn't require them
func OptionalAuth(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		// Check if token has Bearer prefix
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.Next()
			return
		}

		token := tokenParts[1]

		// Validate token
		claims, err := jwtManager.ValidateToken(token)
		if err != nil {
			c.Next()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}
