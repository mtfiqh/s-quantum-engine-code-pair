package otp_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	otpcache "otp/internal/cache/otp"
	"otp/internal/consts"
	"otp/internal/entity"
	"otp/internal/presentation"
	otprepo "otp/internal/repo/otp"
	userrepo "otp/internal/repo/user"
	service "otp/internal/service/otp"
)

func TestValidateOTP(t *testing.T) {
	const userID = "testuser"

	t.Run("valid otp from cache", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		cache := otpcache.NewMockCache(ctrl)
		userRepo := userrepo.NewMockRepo(ctrl)
		otpRepo := otprepo.NewMockRepo(ctrl)

		cache.EXPECT().
			GetOTPCode(gomock.Any(), userID).
			Return("123456", nil).
			Times(1)

		cache.EXPECT().
			DeleteOTPCode(gomock.Any(), userID).
			Return(nil).
			Times(1)

		userRepo.EXPECT().FindByUsername(gomock.Any(), gomock.Any()).Times(0)
		otpRepo.EXPECT().FindByUserAndCode(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

		svc := service.NewService(cache, userRepo, otpRepo)

		ok, err := svc.ValidateOTP(context.Background(), presentation.OTPValidateRequest{
			UserID: userID,
			OTP:    "123456",
		})
		if err != nil {
			t.Fatalf("ValidateOTP returned error: %v", err)
		}
		if !ok {
			t.Fatal("ValidateOTP expected true")
		}
	})

	t.Run("cache miss fallback to repo", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		cache := otpcache.NewMockCache(ctrl)
		userRepo := userrepo.NewMockRepo(ctrl)
		otpRepo := otprepo.NewMockRepo(ctrl)

		cache.EXPECT().
			GetOTPCode(gomock.Any(), userID).
			Return("", otpcache.ErrNotFound).
			Times(1)

		cache.EXPECT().
			DeleteOTPCode(gomock.Any(), userID).
			Return(nil).
			Times(1)

		user := &entity.User{ID: uuid.NewString(), Username: userID}

		userRepo.EXPECT().
			FindByUsername(gomock.Any(), userID).
			Return(user, nil).
			Times(1)

		otpRepo.EXPECT().
			FindByUserAndCode(gomock.Any(), user.ID, "123456").
			Return(&entity.OTP{Code: "123456", ExpiredAt: time.Now().Add(time.Minute)}, nil).
			Times(1)

		svc := service.NewService(cache, userRepo, otpRepo)

		ok, err := svc.ValidateOTP(context.Background(), presentation.OTPValidateRequest{
			UserID: userID,
			OTP:    "123456",
		})
		if err != nil {
			t.Fatalf("ValidateOTP returned error: %v", err)
		}
		if !ok {
			t.Fatal("ValidateOTP expected true")
		}
	})

	t.Run("cache miss repo expired", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		cache := otpcache.NewMockCache(ctrl)
		userRepo := userrepo.NewMockRepo(ctrl)
		otpRepo := otprepo.NewMockRepo(ctrl)

		cache.EXPECT().
			GetOTPCode(gomock.Any(), userID).
			Return("", otpcache.ErrNotFound).
			Times(1)

		cache.EXPECT().
			DeleteOTPCode(gomock.Any(), userID).
			Times(0)

		user := &entity.User{ID: uuid.NewString(), Username: userID}

		userRepo.EXPECT().
			FindByUsername(gomock.Any(), userID).
			Return(user, nil).
			Times(1)

		otpRepo.EXPECT().
			FindByUserAndCode(gomock.Any(), user.ID, "123456").
			Return(&entity.OTP{Code: "123456", ExpiredAt: time.Now().Add(-time.Minute)}, nil).
			Times(1)

		svc := service.NewService(cache, userRepo, otpRepo)

		ok, err := svc.ValidateOTP(context.Background(), presentation.OTPValidateRequest{
			UserID: userID,
			OTP:    "123456",
		})
		if !errors.Is(err, consts.ErrOTPExpired) {
			t.Fatalf("expected ErrOTPExpired, got %v", err)
		}
		if ok {
			t.Fatal("ValidateOTP expected false")
		}
	})
}
