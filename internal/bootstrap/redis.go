package bootstrap

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"

	"otp/config"
)

func NewRedis(lc fx.Lifecycle, cfg config.Config) (redis.UniversalClient, error) {
	redisCfg := cfg.Redis

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", redisCfg.Address, redisCfg.Port),
		Username: redisCfg.Username,
		Password: redisCfg.Password,
		DB:       redisCfg.DB,
	})

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			startCtx, cancel := context.WithTimeout(ctx, dbConnectTimeout)
			defer cancel()

			if err := rdb.Ping(startCtx).Err(); err != nil {
				_ = rdb.Close()
				return fmt.Errorf("ping redis: %v", err)
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			if err := rdb.Close(); err != nil {
				return fmt.Errorf("close redis: %v", err)
			}

			return nil
		},
	})

	return rdb, nil
}
