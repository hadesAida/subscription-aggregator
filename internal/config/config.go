package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv   string
	AppPort  int
	LogLevel string

	DBHost    string
	DBPort    int
	DBName    string
	DBUser    string
	DBPass    string
	DBSSLMode string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	port, err := atoiEnv("APP_PORT", 8080)
	if err != nil {
		return Config{}, err
	}

	dbPort, err := atoiEnv("DB_PORT", 5432)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppEnv:   getenv("APP_ENV", "local"),
		AppPort:  port,
		LogLevel: getenv("LOG_LEVEL", "info"),

		DBHost:    getenv("DB_HOST", "localhost"),
		DBPort:    dbPort,
		DBName:    getenv("DB_NAME", "subscriptions"),
		DBUser:    getenv("DB_USER", "postgres"),
		DBPass:    getenv("DB_PASSWORD", "postgres"),
		DBSSLMode: getenv("DB_SSLMODE", "disable"),
	}

	return cfg, nil
}

func (c Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBName, c.DBUser, c.DBPass, c.DBSSLMode,
	)
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func atoiEnv(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return n, nil
}
func (c Config) PostgresURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}
