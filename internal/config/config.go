package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	loadStrEnv = loadStringEnv
	loadIntEnv = loadIntegerEnv
)

type DBConfig struct {
	Name string
}

type Config struct {
	DBConfig
	Port int
	Env  string
}

func (c *Config) validate() error {
	var errGroup error

	if c.Name == "" {
		errGroup = errors.Join(errGroup, errors.New("DB_NAME is required"))
	}

	return errGroup
}

var config *Config

func LoadConfig() (*Config, error) {

	if config != nil {
		return config, nil
	}

	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found. Not file loaded")
	}

	cfg := &Config{
		DBConfig: DBConfig{
			Name: loadStrEnv("DB_NAME", "finances.db"),
		},
		Port: loadIntEnv("PORT", 8080),
		Env:  loadStrEnv("ENV", "dev"),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	config = cfg
	return config, nil
}

func loadStringEnv(envName, fallback string) string {
	if value, exists := os.LookupEnv(envName); exists {
		return value
	}
	return fallback
}

func loadIntegerEnv(envName string, fallback int) int {
	if value, exists := os.LookupEnv(envName); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
		slog.Warn("Invalid integer value for environment variable", "env", envName, "value", value)
	}
	return fallback
}
