// Package config reads settings from environment variables.
package config

import (
	"os"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string
	Location    *time.Location // time zone used for event dates and times
	AutoMigrate bool
	GinMode     string
}

func Load() (*Config, error) {
	loc, err := time.LoadLocation(env("APP_TIMEZONE", "Asia/Kolkata"))
	if err != nil {
		return nil, err
	}
	return &Config{
		Port: env("PORT", "8080"),
		// timezone=UTC makes PostgreSQL DATE values round-trip exactly.
		DatabaseURL: env("DATABASE_URL",
			"host=localhost port=5432 user=postgres password=postgres dbname=event_booking sslmode=disable timezone=UTC"),
		Location:    loc,
		AutoMigrate: env("AUTO_MIGRATE", "true") == "true",
		GinMode:     env("GIN_MODE", "debug"),
	}, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
