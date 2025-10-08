package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"delivery-management-system/internal/auth"
	"delivery-management-system/internal/database"
	"delivery-management-system/internal/handlers"
	"delivery-management-system/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration from environment variables
	config := loadConfig()

	// Connect to PostgreSQL
	db, err := database.NewPostgresConnection(config.DB)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Connect to Redis
	redisClient := database.NewRedisConnection(config.Redis)

	// Initialize repositories
	userRepo := database.NewUserRepository(db)
	orderRepo := database.NewOrderRepository(db)

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(config.JWTSecret, config.TokenTTL)

	// Initialize services
	authService := services.NewAuthService(userRepo, jwtManager)
	orderService := services.NewOrderService(orderRepo, redisClient)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Set up Gin router
	if config.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Middleware
	router.Use(handlers.CORSMiddleware())
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"timestamp": time.Now(),
			"service":   "delivery-management-system",
		})
	})

	// API routes
	api := router.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.GET("/profile", handlers.AuthMiddleware(authService), authHandler.GetProfile)
	}

	// Order routes (require authentication)
	orders := api.Group("/orders")
	orders.Use(handlers.AuthMiddleware(authService))
	{
		orders.POST("", orderHandler.CreateOrder)
		orders.GET("/my", orderHandler.GetMyOrders)
		orders.GET("/:id", orderHandler.GetOrder)
		orders.PUT("/:id/status", orderHandler.UpdateOrderStatus)
		orders.POST("/:id/cancel", orderHandler.CancelOrder)
		orders.GET("/:id/track", orderHandler.TrackOrder)
	}

	// Admin routes
	admin := api.Group("/admin")
	admin.Use(handlers.AuthMiddleware(authService))
	admin.Use(handlers.AdminMiddleware())
	{
		admin.GET("/orders", orderHandler.GetAllOrders)
	}

	// Start server
	port := config.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	log.Printf("Environment: %s", config.Environment)
	
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Config holds application configuration
type Config struct {
	DB          database.Config
	Redis       database.RedisConfig
	JWTSecret   string
	TokenTTL    time.Duration
	Port        string
	Environment string
}

// loadConfig loads configuration from environment variables
func loadConfig() Config {
	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))
	redisPort, _ := strconv.Atoi(getEnv("REDIS_PORT", "6379"))
	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))

	return Config{
		DB: database.Config{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "delivery_user"),
			Password: getEnv("DB_PASSWORD", "delivery_password"),
			DBName:   getEnv("DB_NAME", "delivery_management"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: database.RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     redisPort,
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		JWTSecret:   getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		TokenTTL:    24 * time.Hour, // 24 hours
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

// getEnv gets an environment variable with a default fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}