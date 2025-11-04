package user

import (
	"context"
	"github.com/jmoiron/sqlx"
	"otp/internal/entity"
)

type Repo interface {
	FindByUsername(ctx context.Context, username string) (*entity.User, error)
}

type repo struct {
	db *sqlx.DB
}

func NewRepo(db *sqlx.DB) Repo {
	return &repo{
		db: db,
	}
}
