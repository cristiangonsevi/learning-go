package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	DSN       string
	JWTSecret string
	Port      int
}

func Load() (*Config, error) {
	cfg := &Config{
		DSN:       getEnvStr("DATABASE_URL", ""),
		JWTSecret: getEnvStr("JWT_SECRET", ""),
		Port:      getEnvInt("PORT", 8080),
	}

	err := validate(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func getEnvStr(name string, fallback string) string {
	if val, ok := os.LookupEnv(name); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvInt(name string, fallback int) int {
	if val, ok := os.LookupEnv(name); ok && val != "" {
		value, _ := strconv.Atoi(val)
		return value
	}
	return fallback
}

func validate(config *Config) error {
	if config.DSN == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	u, err := url.Parse(config.DSN)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return fmt.Errorf("DATABASE_URL is invalid")
	}

	return nil
}
