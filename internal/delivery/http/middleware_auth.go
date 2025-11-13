package http

import (
	"net/http"
	"strings"

	"github.com/belvatd/first-go/pkg/supabase"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware handles authentication
type AuthMiddleware struct {
	supabaseClient *supabase.Client
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(supabaseClient *supabase.Client) *AuthMiddleware {
	return &AuthMiddleware{
		supabaseClient: supabaseClient,
	}
}

// RequireAuth middleware validates JWT token and requires authentication
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, ErrorResponseData(
				http.StatusUnauthorized,
				"Authorization header required",
			))
			c.Abort()
			return
		}

		// 2. Extract Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, ErrorResponseData(
				http.StatusUnauthorized,
				"Invalid authorization format. Use: Bearer <token>",
			))
			c.Abort()
			return
		}

		token := parts[1]

		// 3. Verify token with Supabase
		user, err := m.supabaseClient.GetUser(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponseData(
				http.StatusUnauthorized,
				"Invalid or expired token",
			))
			c.Abort()
			return
		}

		// 4. Store user info in context for use in handlers
		c.Set("user_id", user.ID)
		c.Set("user_email", user.Email)
		c.Set("auth_token", token)

		// 5. Continue to next handler
		c.Next()
	}
}

// OptionalAuth middleware extracts user info if token is present, but doesn't require it
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			token := parts[1]
			user, err := m.supabaseClient.GetUser(c.Request.Context(), token)
			if err == nil {
				c.Set("user_id", user.ID)
				c.Set("user_email", user.Email)
				c.Set("auth_token", token)
			}
		}

		c.Next()
	}
}

// RequireRole middleware checks if authenticated user has required role
func (m *AuthMiddleware) RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user_id from context (set by RequireAuth)
		_, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponseData(
				http.StatusUnauthorized,
				"User not authenticated",
			))
			c.Abort()
			return
		}

		// TODO: Get user role from database or JWT claims
		// For now, we'll use a simple check
		// In production, you should store roles in user metadata or separate table
		userRole := "user" // Default role

		// Check if user role is in allowed roles
		allowed := false
		for _, role := range allowedRoles {
			if userRole == role {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, ErrorResponseData(
				http.StatusForbidden,
				"Insufficient permissions",
			))
			c.Abort()
			return
		}

		c.Set("user_role", userRole)
		c.Next()
	}
}

// GetAuthenticatedUserID helper function to get user ID from context
func GetAuthenticatedUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}
	return userID.(string), true
}

// GetAuthenticatedUserEmail helper function to get user email from context
func GetAuthenticatedUserEmail(c *gin.Context) (string, bool) {
	email, exists := c.Get("user_email")
	if !exists {
		return "", false
	}
	return email.(string), true
}
