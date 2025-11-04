package otp

import (
	"context"

	otpcache "otp/internal/cache/otp"
	"otp/internal/presentation"
	otprepo "otp/internal/repo/otp"
	"otp/internal/repo/user"
)

type Service interface {
	RequestOTP(ctx context.Context, req presentation.OTPRequest) (*presentation.OTPResponse, error)
	ValidateOTP(ctx context.Context, req presentation.OTPValidateRequest) (bool, error)
}

type service struct {
	cache    otpcache.Cache
	userRepo user.Repo
	otpRepo  otprepo.Repo
}

func NewService(
	cache otpcache.Cache,
	userRepo user.Repo,
	otpRepo otprepo.Repo,
) Service {
	return &service{
		cache:    cache,
		userRepo: userRepo,
		otpRepo:  otpRepo,
	}
}
