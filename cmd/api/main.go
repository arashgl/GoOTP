package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dekamond/otp-auth-service/docs"
	"github.com/Dekamond/otp-auth-service/internal/platform/config"
	"github.com/Dekamond/otp-auth-service/internal/platform/db"
	"github.com/Dekamond/otp-auth-service/internal/platform/logger"
	redisclient "github.com/Dekamond/otp-auth-service/internal/platform/redis"
	"github.com/Dekamond/otp-auth-service/internal/repository"
	"github.com/Dekamond/otp-auth-service/internal/service"
	"github.com/Dekamond/otp-auth-service/internal/transport/http"
	"go.uber.org/zap"
)

// @title OTP Authentication Service API
// @version 1.0
// @description A secure OTP authentication service with JWT tokens
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath /
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration first
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger with configuration
	log, err := logger.NewLogger(&cfg.Logging)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting OTP Authentication Service")

	// Initialize Swagger docs
	docs.SwaggerInfo.Title = "OTP Authentication Service API"
	docs.SwaggerInfo.Description = "A secure OTP authentication service with JWT tokens"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	// Initialize database
	database, err := db.NewPostgresDB(&cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Get environment
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Run auto-migrations (development only)
	if err := db.AutoMigrate(database, log, env); err != nil {
		log.Fatal("Failed to run auto-migrations", zap.Error(err))
	}

	// Initialize Redis client
	redisClient, err := redisclient.NewRedisClient(&cfg.Redis, log)
	if err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	// Initialize repositories
	userRepo := repository.NewUserRepositoryGORM(database)
	otpRepo := repository.NewOTPRepositoryRedis(redisClient)

	// Initialize services
	authService := service.NewAuthService(userRepo, otpRepo, log, cfg.JWT.Secret, cfg)
	userService := service.NewUserService(userRepo, log)

	// Initialize router
	router := http.NewRouter(authService, userService, log, cfg.JWT.Secret)
	app := router.GetApp()

	// Start server
	go func() {
		addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Info("Starting HTTP server", zap.String("address", addr))

		if err := app.Listen(addr); err != nil {
			log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server gracefully
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Error("Server forced to shutdown", zap.Error(err))
	}

	// Close database connection
	sqlDB, err := database.DB()
	if err == nil {
		if err := sqlDB.Close(); err != nil {
			log.Error("Failed to close database connection", zap.Error(err))
		}
	}

	// Close Redis connection
	if err := redisClient.Close(); err != nil {
		log.Error("Failed to close Redis connection", zap.Error(err))
	}

	log.Info("Server exited")
}
