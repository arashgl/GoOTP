package http

import (
	"strconv"

	"github.com/Dekamond/otp-auth-service/internal/service"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService *service.UserService
	logger      *zap.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// GetUserByID godoc
// @Summary Get user by ID
// @Description Retrieve a single user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /v1/users/{id} [get]
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	// Get user ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.Error("Invalid user ID", zap.Error(err), zap.String("id", idStr))
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error:   "bad_request",
			Message: "Invalid user ID",
		})
	}

	// Get user from service
	user, err := h.userService.GetUserByID(c.Context(), uint(id))
	if err != nil {
		h.logger.Error("Failed to get user", zap.Error(err), zap.Uint("userID", uint(id)))

		if err.Error() == "user not found" {
			return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{
				Error:   "not_found",
				Message: "User not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error:   "internal_error",
			Message: "Failed to get user",
		})
	}

	// Convert to response format
	userResponse := UserResponse{
		ID:           user.ID,
		Phone:        user.Phone,
		RegisteredAt: user.RegisteredAt.Format("2006-01-02T15:04:05Z"),
	}

	return c.Status(fiber.StatusOK).JSON(userResponse)
}

// GetUsers godoc
// @Summary Get users with pagination and search
// @Description Retrieve a paginated list of users with optional search
// @Tags users
// @Accept json
// @Produce json
// @Param search query string false "Search term for phone number"
// @Param page query int false "Page number (default: 1)"
// @Param pageSize query int false "Page size (default: 10, max: 100)"
// @Success 200 {object} UserListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /v1/users [get]
func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	// Get query parameters
	search := c.Query("search", "")
	pageStr := c.Query("page", "1")
	pageSizeStr := c.Query("pageSize", "10")

	// Parse pagination parameters
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Get users from service
	response, err := h.userService.GetUsers(c.Context(), search, page, pageSize)
	if err != nil {
		h.logger.Error("Failed to get users", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error:   "internal_error",
			Message: "Failed to get users",
		})
	}

	// Convert to response format
	userResponses := make([]UserResponse, len(response.Users))
	for i, user := range response.Users {
		userResponses[i] = UserResponse{
			ID:           user.ID,
			Phone:        user.Phone,
			RegisteredAt: user.RegisteredAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	userListResponse := UserListResponse{
		Users:      userResponses,
		Total:      response.Total,
		Page:       response.Page,
		PageSize:   response.PageSize,
		TotalPages: response.TotalPages,
	}

	return c.Status(fiber.StatusOK).JSON(userListResponse)
}
