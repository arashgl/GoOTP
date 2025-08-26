package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/Dekamond/otp-auth-service/internal/domain"
	"github.com/Dekamond/otp-auth-service/internal/platform/config"
	"github.com/Dekamond/otp-auth-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo  repository.UserRepository
	otpRepo   repository.OTPRepository
	logger    *zap.Logger
	jwtSecret string
	config    *config.AppConfig
}

// NewAuthService creates a new authentication service
func NewAuthService(userRepo repository.UserRepository, otpRepo repository.OTPRepository, logger *zap.Logger, jwtSecret string, cfg *config.AppConfig) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		otpRepo:   otpRepo,
		logger:    logger,
		jwtSecret: jwtSecret,
		config:    cfg,
	}
}

// RequestOTP generates and stores OTP for phone number
func (s *AuthService) RequestOTP(ctx context.Context, phone string) error {
	s.logger.Info("Requesting OTP", zap.String("phone", phone))

	// Check rate limit
	count, err := s.otpRepo.GetRateLimit(ctx, phone)
	if err != nil {
		s.logger.Error("Failed to get rate limit", zap.Error(err))
		return fmt.Errorf("failed to check rate limit: %w", err)
	}

	maxRequests := 3
	if s.config != nil {
		maxRequests = s.config.RateLimit.MaxRequests
	}

	if count >= int64(maxRequests) {
		s.logger.Warn("Rate limit exceeded", zap.String("phone", phone), zap.Int64("count", count))
		return fmt.Errorf("rate limit exceeded: max %d requests per %d minutes", maxRequests, s.config.RateLimit.WindowMinutes)
	}

	// Generate OTP with configured length
	otpLength := 6
	if s.config != nil {
		otpLength = s.config.OTP.Length
	}
	otp := s.generateOTP(otpLength)

	// Store OTP in Redis with configured TTL
	expiryMinutes := 2
	if s.config != nil {
		expiryMinutes = s.config.OTP.ExpiryMinutes
	}
	err = s.otpRepo.StoreOTP(ctx, phone, otp, time.Duration(expiryMinutes)*time.Minute)
	if err != nil {
		s.logger.Error("Failed to store OTP", zap.Error(err))
		return fmt.Errorf("failed to store OTP: %w", err)
	}

	// Increment rate limit counter
	windowMinutes := 10
	if s.config != nil {
		windowMinutes = s.config.RateLimit.WindowMinutes
	}
	_, err = s.otpRepo.IncrementRateLimit(ctx, phone, time.Duration(windowMinutes)*time.Minute)
	if err != nil {
		s.logger.Error("Failed to increment rate limit", zap.Error(err))
		// Don't fail the request if rate limit increment fails
	}

	// Print OTP to console (simulate SMS)
	fmt.Printf("OTP for %s: %s\n", phone, otp)

	s.logger.Info("OTP requested successfully", zap.String("phone", phone))
	return nil
}

// VerifyOTP verifies OTP and returns JWT token
func (s *AuthService) VerifyOTP(ctx context.Context, phone, otp string) (*AuthResponse, error) {
	s.logger.Info("Verifying OTP", zap.String("phone", phone))

	// Get stored OTP
	storedOTP, err := s.otpRepo.GetOTP(ctx, phone)
	if err != nil {
		s.logger.Error("Failed to get OTP", zap.Error(err))
		return nil, fmt.Errorf("invalid or expired OTP")
	}

	// Verify OTP
	if storedOTP != otp {
		s.logger.Warn("Invalid OTP", zap.String("phone", phone))
		return nil, fmt.Errorf("invalid OTP")
	}

	// Delete OTP after successful verification
	defer s.otpRepo.DeleteOTP(ctx, phone)

	// Get or create user
	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		// User doesn't exist, create new user
		user = &domain.User{
			Phone:        phone,
			RegisteredAt: time.Now().UTC(),
		}

		err = s.userRepo.Create(ctx, user)
		if err != nil {
			s.logger.Error("Failed to create user", zap.Error(err))
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
		s.logger.Info("Created new user", zap.String("phone", phone), zap.Uint("userID", user.ID))
	}

	// Generate JWT token
	token, err := s.generateJWT(user)
	if err != nil {
		s.logger.Error("Failed to generate JWT", zap.Error(err))
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	s.logger.Info("OTP verified successfully", zap.String("phone", phone), zap.Uint("userID", user.ID))

	return &AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

// generateOTP generates a random OTP with specified length
func (s *AuthService) generateOTP(length int) string {
	// Calculate number of bytes needed
	bytesNeeded := (length * 3) / 4 // Approximate bytes needed for length digits
	if bytesNeeded < 1 {
		bytesNeeded = 1
	}

	bytes := make([]byte, bytesNeeded)
	rand.Read(bytes)

	// Convert to number
	var num int
	for i, b := range bytes {
		num += int(b) << (8 * i)
	}

	// Get modulo to ensure it fits in the required length
	maxNum := 1
	for i := 0; i < length; i++ {
		maxNum *= 10
	}
	otp := num % maxNum

	// Format with leading zeros
	format := fmt.Sprintf("%%0%dd", length)
	return fmt.Sprintf(format, otp)
}

// generateJWT generates JWT token for user
func (s *AuthService) generateJWT(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   user.ID,
		"phone": user.Phone,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 days
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// AuthResponse represents the response for OTP verification
type AuthResponse struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}
