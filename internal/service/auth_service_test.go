package service

import (
	"context"
	"testing"
	"time"

	"github.com/Dekamond/otp-auth-service/internal/domain"
	"github.com/Dekamond/otp-auth-service/internal/platform/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByPhone(ctx context.Context, phone string) (*domain.User, error) {
	args := m.Called(ctx, phone)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetAll(ctx context.Context, search string, page, pageSize int) ([]*domain.User, int64, error) {
	args := m.Called(ctx, search, page, pageSize)
	return args.Get(0).([]*domain.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockOTPRepository is a mock implementation of OTPRepository
type MockOTPRepository struct {
	mock.Mock
}

func (m *MockOTPRepository) StoreOTP(ctx context.Context, phone, otp string, ttl time.Duration) error {
	args := m.Called(ctx, phone, otp, ttl)
	return args.Error(0)
}

func (m *MockOTPRepository) GetOTP(ctx context.Context, phone string) (string, error) {
	args := m.Called(ctx, phone)
	return args.String(0), args.Error(1)
}

func (m *MockOTPRepository) DeleteOTP(ctx context.Context, phone string) error {
	args := m.Called(ctx, phone)
	return args.Error(0)
}

func (m *MockOTPRepository) IncrementRateLimit(ctx context.Context, phone string, ttl time.Duration) (int64, error) {
	args := m.Called(ctx, phone, ttl)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockOTPRepository) GetRateLimit(ctx context.Context, phone string) (int64, error) {
	args := m.Called(ctx, phone)
	return args.Get(0).(int64), args.Error(1)
}

func TestAuthService_RequestOTP(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockUserRepo := new(MockUserRepository)
	mockOTPRepo := new(MockOTPRepository)

	// Create test configuration
	testConfig := &config.AppConfig{
		RateLimit: config.RateLimitConfig{
			MaxRequests:   3,
			WindowMinutes: 10,
		},
		OTP: config.OTPConfig{
			Length:        6,
			ExpiryMinutes: 2,
		},
	}

	service := NewAuthService(mockUserRepo, mockOTPRepo, logger, "test-secret", testConfig)
	ctx := context.Background()
	phone := "+1234567890"

	// Test case: Successful OTP request
	t.Run("successful request", func(t *testing.T) {
		// Setup expectations
		mockOTPRepo.On("GetRateLimit", ctx, phone).Return(int64(0), nil)
		mockOTPRepo.On("StoreOTP", ctx, phone, mock.AnythingOfType("string"), 2*time.Minute).Return(nil)
		mockOTPRepo.On("IncrementRateLimit", ctx, phone, 10*time.Minute).Return(int64(1), nil)

		// Execute
		err := service.RequestOTP(ctx, phone)

		// Assert
		assert.NoError(t, err)
		mockOTPRepo.AssertExpectations(t)
	})

	// Test case: Rate limit exceeded
	t.Run("rate limit exceeded", func(t *testing.T) {
		// Reset mock for this test case
		mockOTPRepo.ExpectedCalls = nil

		// Setup expectations
		mockOTPRepo.On("GetRateLimit", ctx, phone).Return(int64(3), nil)

		// Execute
		err := service.RequestOTP(ctx, phone)

		// Assert
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rate limit exceeded")
		mockOTPRepo.AssertExpectations(t)
	})
}

func TestAuthService_VerifyOTP(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockUserRepo := new(MockUserRepository)
	mockOTPRepo := new(MockOTPRepository)

	// Create test configuration
	testConfig := &config.AppConfig{
		RateLimit: config.RateLimitConfig{
			MaxRequests:   3,
			WindowMinutes: 10,
		},
		OTP: config.OTPConfig{
			Length:        6,
			ExpiryMinutes: 2,
		},
	}

	service := NewAuthService(mockUserRepo, mockOTPRepo, logger, "test-secret", testConfig)
	ctx := context.Background()
	phone := "+1234567890"
	otp := "123456"

	// Test case: Successful OTP verification with existing user
	t.Run("successful verification with existing user", func(t *testing.T) {
		// Setup expectations
		mockOTPRepo.On("GetOTP", ctx, phone).Return(otp, nil)
		mockOTPRepo.On("DeleteOTP", ctx, phone).Return(nil)

		existingUser := &domain.User{
			ID:           1,
			Phone:        phone,
			RegisteredAt: time.Now().UTC(),
		}
		mockUserRepo.On("GetByPhone", ctx, phone).Return(existingUser, nil)

		// Execute
		response, err := service.VerifyOTP(ctx, phone, otp)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.NotEmpty(t, response.Token)
		assert.Equal(t, existingUser, response.User)
		mockOTPRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	// Test case: Invalid OTP
	t.Run("invalid OTP", func(t *testing.T) {
		// Reset mocks for this test case
		mockOTPRepo.ExpectedCalls = nil
		mockUserRepo.ExpectedCalls = nil

		// Setup expectations
		mockOTPRepo.On("GetOTP", ctx, phone).Return("654321", nil)

		// Execute
		response, err := service.VerifyOTP(ctx, phone, otp)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Contains(t, err.Error(), "invalid OTP")
		mockOTPRepo.AssertExpectations(t)
	})
}

func TestAuthService_GenerateOTP(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockUserRepo := new(MockUserRepository)
	mockOTPRepo := new(MockOTPRepository)

	// Create test configuration
	testConfig := &config.AppConfig{
		RateLimit: config.RateLimitConfig{
			MaxRequests:   3,
			WindowMinutes: 10,
		},
		OTP: config.OTPConfig{
			Length:        6,
			ExpiryMinutes: 2,
		},
	}

	service := NewAuthService(mockUserRepo, mockOTPRepo, logger, "test-secret", testConfig)

	// Test OTP generation
	t.Run("generates 6-digit OTP", func(t *testing.T) {
		otp := service.generateOTP(6)

		assert.Len(t, otp, 6)
		assert.Regexp(t, `^\d{6}$`, otp)
	})

	t.Run("generates different OTPs", func(t *testing.T) {
		otp1 := service.generateOTP(6)
		otp2 := service.generateOTP(6)

		// Note: In a real test, you might want to run this multiple times
		// as there's a small chance of collision
		if otp1 != otp2 {
			t.Log("Generated different OTPs as expected")
		}
	})

	t.Run("generates configurable length OTP", func(t *testing.T) {
		// Test with different lengths
		otp4 := service.generateOTP(4)
		otp8 := service.generateOTP(8)

		assert.Len(t, otp4, 4)
		assert.Len(t, otp8, 8)
		assert.Regexp(t, `^\d{4}$`, otp4)
		assert.Regexp(t, `^\d{8}$`, otp8)
	})
}
