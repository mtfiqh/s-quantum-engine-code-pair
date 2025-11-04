package otp

import (
	"context"
	"errors"
	"strings"
	"time"

	otpcache "otp/internal/cache/otp"
	"otp/internal/consts"
	"otp/internal/presentation"
)

func (s *service) ValidateOTP(ctx context.Context, req presentation.OTPValidateRequest) (bool, error) {
	//if err := req.Validate(); err != nil {
	//	return false, err
	//}

	otp, err := s.cache.GetOTPCode(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, otpcache.ErrNotFound) {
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
				_ = s.cache.DeleteOTPCode(ctx, req.UserID)
				return true, nil
			}

			return false, consts.ErrOTPExpired
		}

		return false, err
	}

	if strings.EqualFold(otp, req.OTP) {
		_ = s.cache.DeleteOTPCode(ctx, req.UserID)
		return true, nil
	}

	return false, nil
}
