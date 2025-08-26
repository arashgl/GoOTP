package service

import (
	"context"
	"fmt"

	"github.com/Dekamond/otp-auth-service/internal/domain"
	"github.com/Dekamond/otp-auth-service/internal/repository"
	"go.uber.org/zap"
)

// UserService handles user business logic
type UserService struct {
	userRepo repository.UserRepository
	logger   *zap.Logger
}

// NewUserService creates a new user service
func NewUserService(userRepo repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		userRepo: userRepo,
		logger:   logger,
	}
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(ctx context.Context, id uint) (*domain.User, error) {
	s.logger.Info("Getting user by ID", zap.Uint("userID", id))

	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get user by ID", zap.Error(err), zap.Uint("userID", id))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	s.logger.Info("User retrieved successfully", zap.Uint("userID", id))
	return user, nil
}

// GetUsers retrieves users with pagination and search
func (s *UserService) GetUsers(ctx context.Context, search string, page, pageSize int) (*UserListResponse, error) {
	s.logger.Info("Getting users", zap.String("search", search), zap.Int("page", page), zap.Int("pageSize", pageSize))

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	users, total, err := s.userRepo.GetAll(ctx, search, page, pageSize)
	if err != nil {
		s.logger.Error("Failed to get users", zap.Error(err))
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	response := &UserListResponse{
		Users:      users,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}

	s.logger.Info("Users retrieved successfully",
		zap.Int("count", len(users)),
		zap.Int64("total", total),
		zap.Int("page", page),
		zap.Int("pageSize", pageSize))

	return response, nil
}

// UserListResponse represents paginated user list response
type UserListResponse struct {
	Users      []*domain.User `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}
