package config

import "otp/internal/pkg"

const (
	configEnvPath       = "config/.env"
	defaultAddress      = ":8080"
	envAddressKey       = "APP_PORT"
	defaultMigrationDir = "migration"
	envMigrationDir     = "MIGRATION_DIR"
)

// Config captures HTTP server settings sourced from the environment.
type Config struct {
	Address      string
	DB           DB
	Redis        Redis
	MigrationDir string
}

// NewConfig builds the HTTP server configuration, falling back to defaults
// when the environment does not specify a value.
func NewConfig() (Config, error) {
	if err := pkg.LoadEnvFile(configEnvPath); err != nil {
		return Config{}, err
	}

	return Config{
		Address:      pkg.LoadEnv[string](envAddressKey, defaultAddress),
		MigrationDir: pkg.LoadEnv[string](envMigrationDir, defaultMigrationDir),
		DB: DB{
			Address:  pkg.LoadEnv[string]("DB_ADDRESS", ""),
			Port:     pkg.LoadEnv[int]("DB_PORT", 0),
			Username: pkg.LoadEnv[string]("DB_USERNAME", ""),
			Password: pkg.LoadEnv[string]("DB_PASSWORD", ""),
			DBName:   pkg.LoadEnv[string]("DB_NAME", ""),
		},
		Redis: Redis{
			Address:  pkg.LoadEnv[string]("REDIS_ADDRESS", ""),
			Port:     pkg.LoadEnv[int]("REDIS_PORT", 0),
			Username: pkg.LoadEnv[string]("REDIS_USERNAME", ""),
			Password: pkg.LoadEnv[string]("REDIS_PASSWORD", ""),
			DB:       pkg.LoadEnv[int]("REDIS_DB", 0),
		},
	}, nil
}
