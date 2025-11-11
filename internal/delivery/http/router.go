package http

import (
	"github.com/gin-gonic/gin"
)

// Router sets up all HTTP routes
type Router struct {
	userHandler *UserHandler
}

// NewRouter creates a new router
func NewRouter(userHandler *UserHandler) *Router {
	return &Router{
		userHandler: userHandler,
	}
}

// Setup configures all routes
func (r *Router) Setup(engine *gin.Engine) {
	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API v1 routes
	v1 := engine.Group("/api/v1")
	{
		// User routes
		users := v1.Group("/users")
		{
			users.POST("", r.userHandler.CreateUser)
			users.GET("", r.userHandler.ListUsers)
			users.GET("/:id", r.userHandler.GetUser)
			users.PUT("/:id", r.userHandler.UpdateUser)
			users.DELETE("/:id", r.userHandler.DeleteUser)
		}
	}
}
