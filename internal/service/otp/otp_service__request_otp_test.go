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

func TestRequestOTP(t *testing.T) {
	const (
		userID   = "testuser"
		otpTTL   = 2 * time.Minute
		cooldown = consts.OTPRequestCooldownTTL
	)

	t.Run("request otp success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		userRepo := userrepo.NewMockRepo(ctrl)
		cache := otpcache.NewMockCache(ctrl)
		otpRepo := otprepo.NewMockRepo(ctrl)

		user := &entity.User{
			ID:       uuid.NewString(),
			Username: userID,
		}

		userRepo.EXPECT().
			FindByUsername(gomock.Any(), userID).
			Return(user, nil).
			Times(1)

		cache.EXPECT().
			HasOTPCooldown(gomock.Any(), userID).
			Return(false, nil).
			Times(1)

		var cachedCode string

		cache.EXPECT().
			SetOTPCode(gomock.Any(), userID, gomock.Any(), otpTTL).
			DoAndReturn(func(_ context.Context, _ string, code string, ttl time.Duration) error {
				if ttl != otpTTL {
					t.Fatalf("unexpected ttl: %s", ttl)
				}
				cachedCode = code
				return nil
			}).
			Times(1)

		cache.EXPECT().
			SetOTPCooldown(gomock.Any(), userID, gomock.Any(), cooldown).
			DoAndReturn(func(_ context.Context, _ string, expiresAt time.Time, ttl time.Duration) error {
				if ttl != cooldown {
					t.Fatalf("unexpected cooldown ttl: %s", ttl)
				}
				if !expiresAt.After(time.Now()) {
					t.Fatalf("expiresAt must be in the future")
				}
				return nil
			}).
			Times(1)

		cache.EXPECT().
			DeleteOTPCode(gomock.Any(), gomock.Any()).
			Times(0)

		otpRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, record entity.OTP) error {
				if record.UserID != user.ID {
					t.Fatalf("unexpected OTP user ID: %s", record.UserID)
				}
				if cachedCode == "" {
					t.Fatal("expected cache to capture OTP code before persistence")
				}
				if record.Code != cachedCode {
					t.Fatalf("OTP code mismatch: repo=%s cache=%s", record.Code, cachedCode)
				}
				return nil
			}).
			Times(1)

		svc := service.NewService(cache, userRepo, otpRepo)

		resp, err := svc.RequestOTP(context.Background(), presentation.OTPRequest{
			UserID: userID,
		})
		if err != nil {
			t.Fatalf("RequestOTP returned error: %v", err)
		}
		if resp == nil {
			t.Fatal("response must not be nil")
		}
		if resp.UserID != userID {
			t.Fatalf("unexpected response user: %s", resp.UserID)
		}
		if len(resp.OTP) != 6 {
			t.Fatalf("unexpected OTP length: %d", len(resp.OTP))
		}
	})

	t.Run("request otp in cooldown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		userRepo := userrepo.NewMockRepo(ctrl)
		cache := otpcache.NewMockCache(ctrl)
		otpRepo := otprepo.NewMockRepo(ctrl)

		cache.EXPECT().
			HasOTPCooldown(gomock.Any(), userID).
			Return(true, nil).
			Times(1)

		cache.EXPECT().SetOTPCode(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
		cache.EXPECT().SetOTPCooldown(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
		cache.EXPECT().DeleteOTPCode(gomock.Any(), gomock.Any()).Times(0)

		user := &entity.User{ID: uuid.NewString(), Username: userID}
		userRepo.EXPECT().FindByUsername(gomock.Any(), userID).Return(user, nil).Times(1)
		otpRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Times(0)

		svc := service.NewService(cache, userRepo, otpRepo)

		_, err := svc.RequestOTP(context.Background(), presentation.OTPRequest{
			UserID: userID,
		})
		if !errors.Is(err, consts.ErrOTPInCooldown) {
			t.Fatalf("expected ErrOTPInCooldown, got %v", err)
		}
	})
}
