package user

import (
	"context"
	"database/sql"
	"errors"
	"otp/internal/consts"
	"otp/internal/entity"
)

func (r repo) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	const query = `SELECT id, username, created_at, updated_at FROM users WHERE username = :username and deleted_at is null`
	var user entity.User
	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		return nil, err
	}

	if err := nstmt.GetContext(ctx, &user, map[string]any{"username": username}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, consts.ErrUserNotFound
		}

		return nil, err
	}

	return &user, nil
}
