package otp

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"otp/internal/presentation"
	otprepo "otp/internal/repo/otp"
	"otp/internal/repo/user"
)

type Service interface {
	RequestOTP(ctx context.Context, req presentation.OTPRequest) (*presentation.OTPResponse, error)
	ValidateOTP(ctx context.Context, req presentation.OTPValidateRequest) (bool, error)
}

type service struct {
	redis    RedisClient
	userRepo user.Repo
	otpRepo  otprepo.Repo
}

func NewService(
	rdb redis.UniversalClient,
	userRepo user.Repo,
	otpRepo otprepo.Repo,
) Service {
	return &service{
		redis:    rdb,
		userRepo: userRepo,
		otpRepo:  otpRepo,
	}
}

// RedisClient captures the subset of Redis commands needed by the service.
type RedisClient interface {
	Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
	Get(ctx context.Context, key string) *redis.StringCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
}
