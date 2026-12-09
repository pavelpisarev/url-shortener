package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL      string
	RedisURL         string
	PostgresMaxConns int32
	Port             int
	BaseURL          string
	LogLevel         string
}

func Load() (Config, error) {
	loadDotEnv()

	databaseURL, err := resolveDatabaseURL()
	if err != nil {
		return Config{}, err
	}

	redisURL, err := resolveRedisURL()
	if err != nil {
		return Config{}, err
	}

	maxConns, err := getEnvInt32Strict("POSTGRES_MAX_CONNS", 10)
	if err != nil {
		return Config{}, err
	}

	return Config{
		DatabaseURL:      databaseURL,
		RedisURL:         redisURL,
		PostgresMaxConns: maxConns,
		Port:             getEnvInt("PORT", 8080),
		BaseURL:          getEnv("BASE_URL", "http://localhost:8080"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
	}, nil
}

func resolveDatabaseURL() (string, error) {
	raw := strings.TrimSpace(os.Getenv("POSTGRES_URL"))
	if raw == "" {
		return "", fmt.Errorf("POSTGRES_URL is required")
	}
	return validatePostgresURL(raw)
}

func resolveRedisURL() (string, error) {
	raw := strings.TrimSpace(os.Getenv("REDIS_URL"))
	if raw == "" {
		return "", nil
	}
	return validateRedisURL(raw)
}

func validatePostgresURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse POSTGRES_URL: %w", err)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", fmt.Errorf("POSTGRES_URL: unsupported scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("POSTGRES_URL: host is required")
	}
	return raw, nil
}

func validateRedisURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse REDIS_URL: %w", err)
	}
	if u.Scheme != "redis" && u.Scheme != "rediss" {
		return "", fmt.Errorf("REDIS_URL: unsupported scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("REDIS_URL: host is required")
	}
	return raw, nil
}

func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			_ = godotenv.Load(path)
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func getEnvInt32Strict(key string, def int32) (int32, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a positive 32-bit integer", key)
	}
	return int32(n), nil
}
