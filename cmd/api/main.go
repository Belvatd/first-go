package main

import (
	"fmt"
	"log"

	"github.com/belvatd/first-go/config"
	httpDelivery "github.com/belvatd/first-go/internal/delivery/http"
	"github.com/belvatd/first-go/internal/repository"
	"github.com/belvatd/first-go/internal/usecase"
	"github.com/belvatd/first-go/pkg/supabase"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Supabase client
	supabaseClient, err := supabase.NewClient(cfg.Supabase.URL, cfg.Supabase.Key)
	if err != nil {
		log.Fatalf("Failed to initialize Supabase client: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(supabaseClient)

	// Initialize usecases
	userUsecase := usecase.NewUserUsecase(userRepo)

	// Initialize HTTP handlers
	userHandler := httpDelivery.NewUserHandler(userUsecase)
	authHandler := httpDelivery.NewAuthHandler(supabaseClient, userUsecase)

	// Initialize middleware
	authMiddleware := httpDelivery.NewAuthMiddleware(supabaseClient)

	// Initialize router
	router := httpDelivery.NewRouter(userHandler, authHandler, authMiddleware)

	// Set up Gin engine
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	// Apply middleware
	engine.Use(httpDelivery.LoggerMiddleware())
	engine.Use(httpDelivery.RecoveryMiddleware())
	engine.Use(httpDelivery.CORSMiddleware())

	// Setup routes
	router.Setup(engine)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := engine.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
