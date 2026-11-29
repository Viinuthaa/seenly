package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	MigrationsDir   string
	TokenPepper     string
	IPSalt          string
	RecorderWorkers int
	RecorderBuffer  int
}

func Load() (Config, error) {
	cfg := Config{
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		MigrationsDir:   getenv("MIGRATIONS_DIR", "migrations"),
		TokenPepper:     os.Getenv("TOKEN_PEPPER"),
		IPSalt:          os.Getenv("IP_SALT"),
		RecorderWorkers: getint("RECORDER_WORKERS", 8),
		RecorderBuffer:  getint("RECORDER_BUFFER", 4096),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.TokenPepper) < 16 {
		return Config{}, errors.New("TOKEN_PEPPER must be at least 16 characters")
	}
	if len(cfg.IPSalt) < 16 {
		return Config{}, errors.New("IP_SALT must be at least 16 characters")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getint(key string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(key))
	if err != nil || v < 1 {
		return fallback
	}
	return v
}
