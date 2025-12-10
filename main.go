package main

import (
	"fmt"
	"log"

	"github.com/emeka/authentication/config"
	"github.com/emeka/authentication/database"
	"github.com/emeka/authentication/handlers"
	"github.com/emeka/authentication/middleware"
	"github.com/emeka/authentication/repository"
	"github.com/emeka/authentication/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect(cfg.Database.ConnectionString())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)

	// Initialize services
	authService := services.NewAuthService(
		userRepo,
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, userRepo)

	// Set Gin mode
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.Default()

	// Apply global middleware
	router.Use(middleware.CORSMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "authentication",
		})
	})

	// API routes
	api := router.Group("/api")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)

			// Protected routes
			protected := auth.Group("")
			protected.Use(middleware.AuthMiddleware(authService))
			{
				protected.GET("/me", authHandler.GetCurrentUser)
			}
		}
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	fmt.Printf("\n🚀 Server starting on http://localhost%s\n", addr)
	fmt.Println("📚 API Documentation:")
	fmt.Println("  POST   /api/auth/register  - Register new user")
	fmt.Println("  POST   /api/auth/login     - Login user")
	fmt.Println("  POST   /api/auth/refresh   - Refresh access token")
	fmt.Println("  GET    /api/auth/me        - Get current user (protected)")
	fmt.Println("  GET    /health             - Health check")
	fmt.Println()

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
