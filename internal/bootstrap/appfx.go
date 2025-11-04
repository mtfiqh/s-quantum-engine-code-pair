package bootstrap

import (
	httpserver "otp/cmd/http"
	"otp/config"
	otpcache "otp/internal/cache/otp"
	"otp/internal/handler"
	"otp/internal/pkg/logger"
	otprepo "otp/internal/repo/otp"
	userrepo "otp/internal/repo/user"
	"otp/internal/router"
	otpservice "otp/internal/service/otp"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

// NewApp constructs the Fx application that wires the service dependencies.
func NewApp() *fx.App {
	return fx.New(
		fx.Provide(
			logger.New,
			config.NewConfig,
			NewDB,
			NewRedis,
			otpcache.NewCache,
			//repo
			userrepo.NewRepo,
			otprepo.NewRepo,

			//service
			otpservice.NewService,

			//handler
			handler.New,

			httpserver.NewEcho,
		),
		fx.Invoke(
			httpserver.RegisterHooks,
			router.Register,
			logger.RegisterSync,
		),
		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger.Named("fx")}
		}),
	)
}
