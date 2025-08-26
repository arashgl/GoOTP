package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// OTPRepositoryRedis implements OTPRepository using Redis
type OTPRepositoryRedis struct {
	client *redis.Client
}

// NewOTPRepositoryRedis creates a new Redis OTP repository
func NewOTPRepositoryRedis(client *redis.Client) OTPRepository {
	return &OTPRepositoryRedis{client: client}
}

// StoreOTP stores OTP in Redis with TTL
func (r *OTPRepositoryRedis) StoreOTP(ctx context.Context, phone, otp string, ttl time.Duration) error {
	key := fmt.Sprintf("otp:%s", phone)
	return r.client.Set(ctx, key, otp, ttl).Err()
}

// GetOTP retrieves OTP from Redis
func (r *OTPRepositoryRedis) GetOTP(ctx context.Context, phone string) (string, error) {
	key := fmt.Sprintf("otp:%s", phone)
	otp, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("otp not found or expired")
		}
		return "", err
	}
	return otp, nil
}

// DeleteOTP deletes OTP from Redis
func (r *OTPRepositoryRedis) DeleteOTP(ctx context.Context, phone string) error {
	key := fmt.Sprintf("otp:%s", phone)
	return r.client.Del(ctx, key).Err()
}

// IncrementRateLimit increments rate limit counter for a phone
func (r *OTPRepositoryRedis) IncrementRateLimit(ctx context.Context, phone string, ttl time.Duration) (int64, error) {
	key := fmt.Sprintf("rl:%s", phone)

	// Use pipeline to increment and set TTL atomically
	pipe := r.client.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, ttl)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return incr.Val(), nil
}

// GetRateLimit gets current rate limit count for a phone
func (r *OTPRepositoryRedis) GetRateLimit(ctx context.Context, phone string) (int64, error) {
	key := fmt.Sprintf("rl:%s", phone)
	count, err := r.client.Get(ctx, key).Int64()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}
