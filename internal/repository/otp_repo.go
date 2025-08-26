package repository

import (
	"context"
	"time"
)

// OTPRepository defines the interface for OTP operations
type OTPRepository interface {
	StoreOTP(ctx context.Context, phone, otp string, ttl time.Duration) error
	GetOTP(ctx context.Context, phone string) (string, error)
	DeleteOTP(ctx context.Context, phone string) error
	IncrementRateLimit(ctx context.Context, phone string, ttl time.Duration) (int64, error)
	GetRateLimit(ctx context.Context, phone string) (int64, error)
}
