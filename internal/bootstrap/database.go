package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"otp/config"

	_ "github.com/jackc/pgx/v5/stdlib" // register pgx with database/sql
	"github.com/jmoiron/sqlx"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

const (
	dbConnectTimeout = 5 * time.Second
	defaultPGPort    = 5432
)

// NewDB establishes a PostgreSQL-backed *sqlx.DB connection and wires it into
// the Fx lifecycle so the pool is validated on startup and closed on shutdown.
func NewDB(lc fx.Lifecycle, cfg config.Config, logger *zap.Logger) (*sqlx.DB, error) {
	dsn, err := buildPostgresDSN(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("build postgres dsn: %w", err)
	}

	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			startCtx, cancel := context.WithTimeout(ctx, dbConnectTimeout)
			defer cancel()

			if err := db.PingContext(startCtx); err != nil {
				_ = db.Close()
				return fmt.Errorf("ping postgres: %w", err)
			}

			logger.Info("database connection established")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("closing database connection")
			if err := db.Close(); err != nil {
				return fmt.Errorf("close postgres: %w", err)
			}
			return nil
		},
	})

	return db, nil
}

func buildPostgresDSN(cfg config.DB) (string, error) {
	if cfg.Address == "" && cfg.DBName == "" {
		return "", errors.New("database configuration is missing")
	}

	// Treat address containing a scheme as a complete DSN and return it.
	if strings.Contains(cfg.Address, "://") {
		return cfg.Address, nil
	}

	host := strings.TrimSpace(cfg.Address)
	if host == "" {
		return "", errors.New("database address is required")
	}

	port := cfg.Port
	if port <= 0 {
		port = defaultPGPort
	}

	if strings.TrimSpace(cfg.DBName) == "" {
		return "", errors.New("database name is required")
	}

	u := &url.URL{
		Scheme: "postgres",
		Host:   fmt.Sprintf("%s:%d", host, port),
		Path:   "/" + cfg.DBName,
	}

	switch {
	case cfg.Username != "" && cfg.Password != "":
		u.User = url.UserPassword(cfg.Username, cfg.Password)
	case cfg.Username != "":
		u.User = url.User(cfg.Username)
	}

	q := u.Query()
	if _, ok := q["sslmode"]; !ok {
		q.Set("sslmode", "disable")
	}
	u.RawQuery = q.Encode()

	return u.String(), nil
}
