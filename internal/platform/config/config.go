package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	SessionSecret   string
	Env             string
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://localhost:5432/todo"),
		SessionSecret:   getEnv("SESSION_SECRET", "dev-secret-change-in-production"),
		Env:             getEnv("ENV", "development"),
		ShutdownTimeout: getDurationEnv("SHUTDOWN_TIMEOUT", 10*time.Second),
	}

	if cfg.Env == "production" {
		if os.Getenv("DATABASE_URL") == "" {
			return Config{}, fmt.Errorf("DATABASE_URL is required in production")
		}
		if os.Getenv("SESSION_SECRET") == "" {
			return Config{}, fmt.Errorf("SESSION_SECRET is required in production")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	secs, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return time.Duration(secs) * time.Second
}
