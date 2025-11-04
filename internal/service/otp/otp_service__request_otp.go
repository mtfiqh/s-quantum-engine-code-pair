package otp

import (
	"context"
	"crypto/rand"
	"fmt"
	"go.uber.org/zap"
	"math/big"
	"otp/internal/pkg/logger"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"otp/internal/consts"
	"otp/internal/entity"
	"otp/internal/presentation"
)

const (
	otpLength          = 6
	otpTTL             = 2 * time.Minute
	otpRedisMaxRetries = uint64(5)
	otpRedisDelay      = 200 * time.Millisecond
)

func (s *service) RequestOTP(ctx context.Context, req presentation.OTPRequest) (*presentation.OTPResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	user, err := s.userRepo.FindByUsername(ctx, req.UserID)
	if err != nil {
		return nil, errors.Wrap(err, "find user")
	}

	if s.inCooldown(ctx, user.Username) {
		return nil, consts.ErrOTPInCooldown
	}

	code, err := generateNumericOTP(otpLength)
	if err != nil {
		return nil, errors.Wrap(err, "generate otp")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(otpTTL)
	redisKey := fmt.Sprintf(consts.OTPRedisTemplate, user.Username)

	if err := s.redis.Set(ctx, redisKey, code, otpTTL).Err(); err != nil {
		return nil, errors.Wrap(err, "store otp in redis")
	}

	if err := s.redis.Set(ctx, fmt.Sprintf(consts.OTPRedisCooldownRequest, user.Username), expiresAt.Format(time.RFC3339), consts.OTPRequestCooldownTTL).Err(); err != nil {
		return nil, errors.Wrap(err, "store otp cooldown in redis")
	}

	otpRecord := entity.OTP{
		ID:        uuid.NewString(),
		Code:      code,
		UserID:    user.ID,
		CreatedAt: now,
		ExpiredAt: expiresAt,
		IsActive:  true,
	}

	if err := s.otpRepo.Create(ctx, otpRecord); err != nil {
		if delErr := s.redis.Del(ctx, redisKey).Err(); delErr != nil {
			logger.Instance.Warn("failed to delete otp", zap.Error(delErr))
		}

		return nil, errors.Wrap(err, "persist otp")
	}

	return &presentation.OTPResponse{
		UserID: req.UserID,
		OTP:    code,
	}, nil
}

func (s *service) inCooldown(ctx context.Context, userID string) bool {
	err := s.redis.Get(ctx, fmt.Sprintf(consts.OTPRedisCooldownRequest, userID)).Err()
	if err != nil {
		return false
	}

	return true
}

func generateNumericOTP(length int) (string, error) {
	const digits = "0123456789"
	result := make([]byte, length)

	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		result[i] = digits[n.Int64()]
	}

	return string(result), nil
}
