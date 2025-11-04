package otp

import (
	"context"
	"crypto/rand"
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
	otpLength = 6
	otpTTL    = 2 * time.Minute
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
	if err := s.cache.SetOTPCode(ctx, user.Username, code, otpTTL); err != nil {
		return nil, errors.Wrap(err, "store otp in cache")
	}

	if err := s.cache.SetOTPCooldown(ctx, user.Username, expiresAt, consts.OTPRequestCooldownTTL); err != nil {
		return nil, errors.Wrap(err, "store otp cooldown in cache")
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
		if delErr := s.cache.DeleteOTPCode(ctx, user.Username); delErr != nil {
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
	inCooldown, err := s.cache.HasOTPCooldown(ctx, userID)
	if err != nil {
		logger.Instance.Warn("failed to check cooldown", zap.Error(err), zap.String("user_id", userID))
	}

	return inCooldown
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
