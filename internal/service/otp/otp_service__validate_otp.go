package otp

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"otp/internal/consts"
	"otp/internal/presentation"
	"strings"
	"time"
)

func (s *service) ValidateOTP(ctx context.Context, req presentation.OTPValidateRequest) (bool, error) {
	//if err := req.Validate(); err != nil {
	//	return false, err
	//}
	var (
		key = fmt.Sprintf(consts.OTPRedisTemplate, req.UserID)
	)

	otp, err := s.redis.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// check user
			user, err := s.userRepo.FindByUsername(ctx, req.UserID)
			if err != nil {
				return false, err
			}

			otpDB, err := s.otpRepo.FindByUserAndCode(ctx, user.ID, req.OTP)
			if err != nil {
				return false, err
			}

			if strings.EqualFold(otpDB.Code, req.OTP) && otpDB.ExpiredAt.After(time.Now().UTC()) {
				s.redis.Del(ctx, key)
				return true, nil
			}

			return false, consts.ErrOTPExpired

		}

		return false, err
	}

	if strings.EqualFold(string(otp), req.OTP) {
		s.redis.Del(ctx, key)
		return true, nil
	}

	return false, nil
}
