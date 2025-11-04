package migration

import (
	"context"

	"otp/config"
	"otp/internal/bootstrap"
	"otp/internal/pkg/logger"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

// CreateWithFx wires dependencies via Fx and generates a new migration file.
func CreateWithFx(ctx context.Context, name, format string) error {
	return runWithFx(ctx, func(m *Manager) error {
		return m.Create(name, format)
	})
}

// UpWithFx wires dependencies via Fx and applies all pending migrations.
func UpWithFx(ctx context.Context) error {
	return runWithFx(ctx, func(m *Manager) error {
		return m.Up(ctx)
	})
}

func runWithFx(ctx context.Context, invoke func(*Manager) error) error {
	app := fx.New(
		fx.Provide(
			logger.New,
			config.NewConfig,
			bootstrap.NewDB,
			NewManager,
		),
		fx.Invoke(logger.RegisterSync),
		fx.Invoke(func(m *Manager) error {
			return invoke(m)
		}),
		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger.Named("fx")}
		}),
	)

	if err := app.Start(ctx); err != nil {
		_ = app.Stop(ctx)
		return err
	}

	if err := app.Stop(ctx); err != nil {
		return err
	}

	return nil
}
