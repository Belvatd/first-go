package http

import (
	"github.com/gin-gonic/gin"
)

// Router sets up all HTTP routes
type Router struct {
	userHandler    *UserHandler
	authHandler    *AuthHandler
	authMiddleware *AuthMiddleware
}

// NewRouter creates a new router
func NewRouter(userHandler *UserHandler, authHandler *AuthHandler, authMiddleware *AuthMiddleware) *Router {
	return &Router{
		userHandler:    userHandler,
		authHandler:    authHandler,
		authMiddleware: authMiddleware,
	}
}

// Setup configures all routes
func (r *Router) Setup(engine *gin.Engine) {
	// Health check (public)
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, SuccessResponse(
			200,
			"Service is healthy",
			gin.H{"status": "ok"},
		))
	})

	// API v1 routes
	v1 := engine.Group("/api/v1")
	{
		// Auth routes (public - no authentication required)
		auth := v1.Group("/auth")
		{
			auth.POST("/signup", r.authHandler.SignUp)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/refresh", r.authHandler.RefreshToken)
			auth.GET("/callback", r.authHandler.VerifyEmail)      // Email verification callback
			auth.POST("/resend", r.authHandler.ResendConfirmation) // Resend confirmation
			
			// Protected auth routes (require authentication)
			auth.POST("/logout", r.authMiddleware.RequireAuth(), r.authHandler.Logout)
			auth.GET("/profile", r.authMiddleware.RequireAuth(), r.authHandler.GetProfile)
		}

		// User routes (protected - authentication required)
		users := v1.Group("/users")
		users.Use(r.authMiddleware.RequireAuth()) // Apply auth middleware to all user routes
		{
			users.POST("", r.userHandler.CreateUser)
			users.GET("", r.userHandler.ListUsers)
			users.GET("/:id", r.userHandler.GetUser)
			users.PUT("/:id", r.userHandler.UpdateUser)
			users.DELETE("/:id", r.userHandler.DeleteUser)
		}
	}
}
