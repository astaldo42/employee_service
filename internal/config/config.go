package config

import (
	"os"
)

type Config struct {
	Port          string
	DatabaseURL   string
	MigrationsDir string
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   getenv("DATABASE_URL", "postgres://postgres:postgres@db:5432/employees?sslmode=disable"),
		MigrationsDir: getenv("MIGRATIONS_DIR", "migrations"),
	}
}
