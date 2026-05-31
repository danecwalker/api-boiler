package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
	CORS     CORSConfig
}

type AppConfig struct {
	Name        string
	Environment string
	LogLevel    string
}

type HTTPConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	URL string
}

type CORSConfig struct {
	AllowedOrigins []string
}

func Load() (Config, error) {
	// .env is optional. Production should inject environment variables instead.
	_ = godotenv.Load()

	cfg := Config{
		App: AppConfig{
			Name:        env("APP_NAME", "api-boilerplate"),
			Environment: env("APP_ENV", "development"),
			LogLevel:    env("LOG_LEVEL", "debug"),
		},
		HTTP: HTTPConfig{
			Host:         env("HTTP_HOST", "0.0.0.0"),
			Port:         env("HTTP_PORT", "8080"),
			ReadTimeout:  durationEnv("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: durationEnv("HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:  durationEnv("HTTP_IDLE_TIMEOUT", 60*time.Second),
		},
		Database: DatabaseConfig{
			URL: env("DATABASE_URL", "file:app.db?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"),
		},
		CORS: CORSConfig{
			AllowedOrigins: csvEnv("CORS_ALLOWED_ORIGINS", "http://localhost:8080"),
		},
	}

	if cfg.Database.URL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := env(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func csvEnv(key, fallback string) []string {
	value := env(key, fallback)
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
