package config

import "os"

type Config struct {
	AppEnv      string
	DatabaseURL string
	HTTPPort    string
}

func FromEnv() Config {
	return Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://weekpilot:weekpilot@localhost:5433/weekpilot?sslmode=disable"),
		HTTPPort:    getEnv("HTTP_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
