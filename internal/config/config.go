package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppEnv     string
	Host       string
	Port       string
	BasePath   string
	SQLitePath string
	JWTSecret  string
	JWTTTL     time.Duration
}

func Load() (Config, error) {
	ttlRaw := getEnv("JWT_TTL", "24h")
	ttl, err := time.ParseDuration(ttlRaw)
	if err != nil {
		return Config{}, fmt.Errorf("parse JWT_TTL: %w", err)
	}

	basePath := normalizeBasePath(getEnv("APP_BASE_PATH", "/api/v1"))
	if basePath == "" {
		return Config{}, fmt.Errorf("APP_BASE_PATH must not be empty")
	}

	cfg := Config{
		AppEnv:     getEnv("APP_ENV", "dev"),
		Host:       getEnv("APP_HOST", "0.0.0.0"),
		Port:       getEnv("APP_PORT", "8080"),
		BasePath:   basePath,
		SQLitePath: getEnv("SQLITE_PATH", "./data/app.db"),
		JWTSecret:  getEnv("JWT_SECRET", "change_me"),
		JWTTTL:     ttl,
	}

	return cfg, nil
}

func (c Config) Addr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func normalizeBasePath(path string) string {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return ""
	}

	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}

	return strings.TrimRight(trimmed, "/")
}
