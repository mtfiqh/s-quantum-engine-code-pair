package otp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"otp/internal/consts"
)

var ErrNotFound = errors.New("otp cache: entry not found")

// Cache exposes OTP-specific cache operations backed by Redis.
type Cache interface {
	SetOTPCode(ctx context.Context, userID string, code string, ttl time.Duration) error
	GetOTPCode(ctx context.Context, userID string) (string, error)
	DeleteOTPCode(ctx context.Context, userID string) error
	SetOTPCooldown(ctx context.Context, userID string, expiresAt time.Time, ttl time.Duration) error
	HasOTPCooldown(ctx context.Context, userID string) (bool, error)
}

type cache struct {
	rdb redis.UniversalClient
}

func NewCache(rdb redis.UniversalClient) Cache {
	return &cache{rdb: rdb}
}

func (c *cache) SetOTPCode(ctx context.Context, userID string, code string, ttl time.Duration) error {
	return c.rdb.Set(ctx, otpKey(userID), code, ttl).Err()
}

func (c *cache) GetOTPCode(ctx context.Context, userID string) (string, error) {
	value, err := c.rdb.Get(ctx, otpKey(userID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrNotFound
		}
		return "", err
	}
	return value, nil
}

func (c *cache) DeleteOTPCode(ctx context.Context, userID string) error {
	return c.rdb.Del(ctx, otpKey(userID)).Err()
}

func (c *cache) SetOTPCooldown(ctx context.Context, userID string, expiresAt time.Time, ttl time.Duration) error {
	return c.rdb.Set(ctx, cooldownKey(userID), expiresAt.Format(time.RFC3339), ttl).Err()
}

func (c *cache) HasOTPCooldown(ctx context.Context, userID string) (bool, error) {
	count, err := c.rdb.Exists(ctx, cooldownKey(userID)).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func otpKey(userID string) string {
	return fmt.Sprintf(consts.OTPRedisTemplate, userID)
}

func cooldownKey(userID string) string {
	return fmt.Sprintf(consts.OTPRedisCooldownRequest, userID)
}
