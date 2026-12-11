package config

import (
	"fmt"
	"log"
	"os"
)

type Config struct {
	DBHost string
}

func Load() *Config {
	cfg := &Config{
		DBHost: getEnvStr("DB_HOST", ""),
	}

	err := validate(cfg)
	if err != nil {
		log.Fatal(err)
	}

	return cfg
}

func getEnvStr(name string, fallback string) string {
	if val, ok := os.LookupEnv(name); ok && val != "" {
		return val
	}
	return fallback
}

func validate(config *Config) error {
	if config.DBHost == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	return nil
}
