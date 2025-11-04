package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"otp/config"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

const shutdownTimeout = 6 * time.Second

// NewEcho constructs the Echo instance for the HTTP server.
func NewEcho(logger *zap.Logger) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	echoLogger := zap.NewStdLog(logger.Named("echo"))
	e.StdLogger = echoLogger
	e.Logger.SetOutput(echoLogger.Writer())
	e.Logger.SetPrefix("")
	e.Logger.SetHeader("")
	e.Logger.SetLevel(log.INFO)

	return e
}

// RegisterHooks wires the HTTP server into the Fx lifecycle.
func RegisterHooks(lc fx.Lifecycle, e *echo.Echo, logger *zap.Logger, cfg config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := e.Start(cfg.Address); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("failed to start http server", zap.Error(err))
				}
			}()
			logger.Info("http server listening", zap.String("addr", cfg.Address))
			return nil
		},
		OnStop: func(ctx context.Context) error {
			shutdownCtx, cancel := context.WithTimeout(ctx, shutdownTimeout)
			defer cancel()

			if err := e.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("failed to shutdown http server", zap.Error(err))
				return err
			}
			logger.Info("http server stopped")
			return nil
		},
	})
}
