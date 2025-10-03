package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/auth"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/database"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/handlers"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/middleware"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/services"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Initialize database
	db, err := database.NewDatabase(cfg.Database.URI, cfg.Database.Name)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager(
		cfg.JWT.Secret,
		time.Duration(cfg.JWT.ExpirationHours)*time.Hour,
		time.Duration(cfg.JWT.RefreshExpirationHours)*time.Hour,
	)

	// Initialize services
	userService := services.NewUserService(db, cfg)
	productService := services.NewProductService(db, cfg)
	orderService := services.NewOrderService(db, cfg)
	weatherService := services.NewWeatherService(cfg)

	// Initialize auth service
	authService := auth.NewAuthService(userService, jwtManager, cfg)

	// Initialize handlers
	h := handlers.NewHandlers(cfg, userService, productService, orderService, weatherService, authService)

	// Initialize Gin router
	router := gin.New()

	// Global middleware
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.CORSMiddleware(cfg))
	router.Use(middleware.SecurityMiddleware())
	router.Use(middleware.RateLimitMiddleware(cfg))

	// Health check endpoint
	router.GET("/health", h.Health)

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
			auth.POST("/refresh", h.RefreshToken)
		}

		// Weather routes (public)
		weather := v1.Group("/weather")
		{
			weather.GET("/current/city", h.GetCurrentWeather)
			weather.GET("/current/coordinates", h.GetCurrentWeather)
			weather.GET("/forecast/city", h.GetWeatherForecast)
			weather.GET("/forecast/coordinates", h.GetWeatherForecast)
		}

		// Protected routes (authentication required)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// User profile routes
			profile := protected.Group("/profile")
			{
				profile.GET("", h.GetProfile)
				profile.PUT("", h.UpdateProfile)
				profile.POST("/change-password", h.ChangePassword)
				profile.POST("/regenerate-api-key", h.RegenerateAPIKey)
			}
		}

		// Admin routes (admin role required)
		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(jwtManager))
		admin.Use(middleware.RequireRole("admin"))
		{
			// User management
			users := admin.Group("/users")
			{
				users.POST("", h.CreateUser)
				users.GET("", h.ListUsers)
				users.GET("/:id", h.GetUser)
				users.PUT("/:id", h.UpdateUser)
				users.DELETE("/:id", h.DeleteUser)
				users.GET("/username/:username", h.GetUserByUsername)
				users.GET("/email", h.GetUserByEmail)
				users.POST("/:id/regenerate-api-key", h.RegenerateAPIKey)
			}
		}
	}

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
