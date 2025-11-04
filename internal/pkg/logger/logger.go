package logger

import (
	"context"
	"errors"
	"sync"
	"syscall"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

var (
	once     sync.Once
	Instance *zap.Logger
	initErr  error
)

// New returns a singleton zap.Logger instance.
func New() (*zap.Logger, error) {
	once.Do(func() {
		Instance, initErr = zap.NewProduction()
	})
	return Instance, initErr
}

// RegisterSync ensures the logger flushes buffered logs when the Fx app stops.
func RegisterSync(lc fx.Lifecycle, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			if err := logger.Sync(); err != nil && !errors.Is(err, syscall.ENOTTY) {
				return err
			}
			return nil
		},
	})
}
