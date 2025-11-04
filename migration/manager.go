package migration

import (
	"context"
	"fmt"
	"strings"

	"otp/config"

	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

const (
	defaultDir     = "migration"
	defaultFormat  = "sql"
	defaultDialect = "postgres"
)

// Manager wraps Goose helpers to create and execute database migrations.
type Manager struct {
	db     *sqlx.DB
	dir    string
	logger *zap.Logger
}

// NewManager constructs the migration manager configured with the configured
// migration directory and a ready-to-use database handle.
func NewManager(cfg config.Config, db *sqlx.DB, logger *zap.Logger) (*Manager, error) {
	dir := strings.TrimSpace(cfg.MigrationDir)
	if dir == "" {
		dir = defaultDir
	}

	if err := goose.SetDialect(defaultDialect); err != nil {
		return nil, fmt.Errorf("set goose dialect: %w", err)
	}

	return &Manager{
		db:     db,
		dir:    dir,
		logger: logger.Named("migration"),
	}, nil
}

// Create generates a new migration file inside the configured directory.
func (m *Manager) Create(name, format string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("migration name is required")
	}

	if strings.TrimSpace(format) == "" {
		format = defaultFormat
	}

	if err := goose.Create(nil, m.dir, name, format); err != nil {
		return fmt.Errorf("create migration: %w", err)
	}

	m.logger.Info("migration file created",
		zap.String("name", name),
		zap.String("format", format),
		zap.String("dir", m.dir),
	)

	return nil
}

// Up runs all pending migrations against the configured database connection.
func (m *Manager) Up(ctx context.Context) error {
	if err := goose.UpContext(ctx, m.db.DB, m.dir); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	m.logger.Info("database migrations applied")
	return nil
}
