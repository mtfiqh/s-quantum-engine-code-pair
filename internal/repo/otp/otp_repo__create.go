package otp

import (
	"context"

	"otp/internal/entity"
)

const insertOTPQuery = `
    INSERT INTO otps (id, code, user_id, created_at, expired_at, is_active)
    VALUES (:id, :code, :user_id, :created_at, :expired_at, :is_active)
`

func (r repo) Create(ctx context.Context, otp entity.OTP) error {
	_, err := r.db.NamedExecContext(ctx, insertOTPQuery, map[string]any{
		"id":         otp.ID,
		"code":       otp.Code,
		"user_id":    otp.UserID,
		"created_at": otp.CreatedAt,
		"expired_at": otp.ExpiredAt,
		"is_active":  otp.IsActive,
	})
	return err
}
