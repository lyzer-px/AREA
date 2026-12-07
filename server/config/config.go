// Package config reads and checks the environment variables, once at startup.
package config

import (
	"errors"
	"os"
)

// Config holds the server settings.
type Config struct {
	DatabaseURL string
}

// Load reads the configuration from the environment.
func Load() (Config, error) {
	c := Config{DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}
	return c, nil
}
