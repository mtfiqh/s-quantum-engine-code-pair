package otp

import (
	"context"
	"database/sql"
	"github.com/pkg/errors"
	"otp/internal/consts"

	"github.com/jmoiron/sqlx"

	"otp/internal/entity"
)

type Repo interface {
	Create(ctx context.Context, otp entity.OTP) error
	FindByUserAndCode(ctx context.Context, user string, code string) (*entity.OTP, error)
}

type repo struct {
	db *sqlx.DB
}

func (r repo) FindByUserAndCode(ctx context.Context, user string, code string) (*entity.OTP, error) {
	q := `SELECT id, code, user_id, created_at, expired_at, is_active FROM otps WHERE user_id = :user_id AND code = :code`
	var otp entity.OTP

	namestmt, err := r.db.PrepareNamedContext(ctx, q)
	if err != nil {
		return nil, err
	}

	err = namestmt.GetContext(ctx, &otp, map[string]any{
		"code":    code,
		"user_id": user,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, consts.ErrOTPNotFound
		}
		return nil, err
	}

	return &otp, nil
}

func NewRepo(db *sqlx.DB) Repo {
	return &repo{db: db}
}
