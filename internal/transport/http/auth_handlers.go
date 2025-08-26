package http

import (
	"github.com/Dekamond/otp-auth-service/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	authService *service.AuthService
	validate    *validator.Validate
	logger      *zap.Logger
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(authService *service.AuthService, validate *validator.Validate, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validate:    validate,
		logger:      logger,
	}
}

// RequestOTP godoc
// @Summary Request OTP for phone number
// @Description Generate and send OTP to the provided phone number
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RequestOTPRequest true "Phone number"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 429 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/auth/otp/request [post]
func (h *AuthHandler) RequestOTP(c *fiber.Ctx) error {
	var req RequestOTPRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("Failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validate.Struct(req); err != nil {
		h.logger.Error("Validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid Iranian phone number format. Use formats like: 09123456789, 02112345678, or +989123456789",
		})
	}

	// Normalize phone number to international format
	normalizedPhone := NormalizeIranianPhone(req.Phone)

	// Request OTP
	err := h.authService.RequestOTP(c.Context(), normalizedPhone)
	if err != nil {
		h.logger.Error("Failed to request OTP", zap.Error(err), zap.String("phone", req.Phone))

		if err.Error() == "rate limit exceeded: max 3 requests per 10 minutes" {
			return c.Status(fiber.StatusTooManyRequests).JSON(ErrorResponse{
				Error:   "rate_limit_exceeded",
				Message: err.Error(),
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error:   "internal_error",
			Message: "Failed to request OTP",
		})
	}

	return c.Status(fiber.StatusOK).JSON(SuccessResponse{
		Message: "OTP sent successfully",
	})
}

// VerifyOTP godoc
// @Summary Verify OTP and authenticate user
// @Description Verify OTP and return JWT token for authentication
// @Tags auth
// @Accept json
// @Produce json
// @Param request body VerifyOTPRequest true "Phone and OTP"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/auth/otp/verify [post]
func (h *AuthHandler) VerifyOTP(c *fiber.Ctx) error {
	var req VerifyOTPRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("Failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validate.Struct(req); err != nil {
		h.logger.Error("Validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid request data",
		})
	}

	// Normalize phone number to international format
	normalizedPhone := NormalizeIranianPhone(req.Phone)

	// Verify OTP
	authResponse, err := h.authService.VerifyOTP(c.Context(), normalizedPhone, req.OTP)
	if err != nil {
		h.logger.Error("Failed to verify OTP", zap.Error(err), zap.String("phone", req.Phone))

		if err.Error() == "invalid or expired OTP" || err.Error() == "invalid OTP" {
			return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{
				Error:   "invalid_otp",
				Message: err.Error(),
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error:   "internal_error",
			Message: "Failed to verify OTP",
		})
	}

	// Convert domain user to response format
	userResponse := UserResponse{
		ID:           authResponse.User.ID,
		Phone:        authResponse.User.Phone,
		RegisteredAt: authResponse.User.RegisteredAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.Status(fiber.StatusOK).JSON(AuthResponse{
		Token: authResponse.Token,
		User:  userResponse,
	})
}
