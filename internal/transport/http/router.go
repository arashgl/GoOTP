package http

import (
	"fmt"

	config "github.com/Dekamond/otp-auth-service/internal/platform/config"
	"github.com/Dekamond/otp-auth-service/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/gofiber/swagger"
	"go.uber.org/zap"
)

// Router sets up the HTTP router with all routes and middleware
type Router struct {
	app         *fiber.App
	authHandler *AuthHandler
	userHandler *UserHandler
	logger      *zap.Logger
	validate    *validator.Validate
}

// NewRouter creates a new router instance
func NewRouter(
	authService *service.AuthService,
	userService *service.UserService,
	logger *zap.Logger,
	jwtSecret string,
) *Router {
	// Create validator
	validate := validator.New()
	RegisterCustomValidators(validate)

	// Create handlers
	authHandler := NewAuthHandler(authService, validate, logger)
	userHandler := NewUserHandler(userService, logger)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler(logger),
	})

	// Setup middleware
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	// Setup CORS
	//TODO Change Cors for Production

	app.Use(cors.New(cors.Config{
		AllowOrigins:     fmt.Sprintf("http://localhost:3000,http://localhost:%s,http://127.0.0.1:3000,http://127.0.0.1:%s", config.Config.Server.Port, config.Config.Server.Port),
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Setup routes
	router := &Router{
		app:         app,
		authHandler: authHandler,
		userHandler: userHandler,
		logger:      logger,
		validate:    validate,
	}

	router.setupRoutes(jwtSecret)
	return router
}

// setupRoutes configures all application routes
func (r *Router) setupRoutes(jwtSecret string) {
	// Health check
	r.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Swagger documentation
	r.app.Get("/swagger/*", swagger.HandlerDefault)

	// API v1 routes
	v1 := r.app.Group("/v1")

	// Auth routes (no authentication required)
	auth := v1.Group("/auth")
	auth.Post("/otp/request", r.authHandler.RequestOTP)
	auth.Post("/otp/verify", r.authHandler.VerifyOTP)

	// User routes (authentication required)
	users := v1.Group("/users")
	users.Use(AuthMiddleware(jwtSecret, r.logger))
	users.Get("/", r.userHandler.GetUsers)
	users.Get("/:id", r.userHandler.GetUserByID)
}

// GetApp returns the Fiber app instance
func (r *Router) GetApp() *fiber.App {
	return r.app
}
