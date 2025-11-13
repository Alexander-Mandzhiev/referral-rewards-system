package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Logger   LoggerConfig
}

type AppConfig struct {
	Host            string `env:"APP_HOST" env-default:"0.0.0.0"`
	Port            string `env:"APP_PORT" env-default:"8080"`
	ReadTimeoutSec  int    `env:"APP_READ_TIMEOUT_SEC" env-default:"15"`
	WriteTimeoutSec int    `env:"APP_WRITE_TIMEOUT_SEC" env-default:"15"`
	IdleTimeoutSec  int    `env:"APP_IDLE_TIMEOUT_SEC" env-default:"60"`
}

type DatabaseConfig struct {
	Host            string `env:"DB_HOST" env-default:"localhost"`
	Port            string `env:"DB_PORT" env-default:"5432"`
	User            string `env:"DB_USER" env-default:"postgres"`
	Password        string `env:"DB_PASSWORD" env-default:"postgres"`
	DBName          string `env:"DB_NAME" env-default:"referral_rewards"`
	SSLMode         string `env:"DB_SSLMODE" env-default:"disable"`
	QueryTimeoutSec int    `env:"DB_QUERY_TIMEOUT_SEC" env-default:"30"`
}

type JWTConfig struct {
	SecretKey     string `env:"JWT_SECRET_KEY" env-default:"your-secret-key-change-in-production"`
	TokenExpiry   int    `env:"JWT_TOKEN_EXPIRY" env-default:"24"`
	RefreshExpiry int    `env:"JWT_REFRESH_EXPIRY" env-default:"168"`
}

type LoggerConfig struct {
	Level  string `env:"LOG_LEVEL" env-default:"info"`
	AsJSON bool   `env:"LOG_AS_JSON" env-default:"true"`
}

func Load() (*Config, error) {
	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("failed to read env vars: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	env := os.Getenv("ENV")
	if env == "production" || env == "prod" {
		if len(c.JWT.SecretKey) < 32 {
			return fmt.Errorf("JWT secret key must be at least 32 characters in production environment")
		}
		if c.JWT.SecretKey == "your-secret-key-change-in-production" {
			return fmt.Errorf("JWT secret key must be changed from default value in production")
		}
	}
	return nil
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.DBName, c.SSLMode)
}
