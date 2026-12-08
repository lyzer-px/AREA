// Package config reads and checks the environment variables, once at startup.
package config

import (
	"errors"
	"net/url"
	"os"
)

// Config holds the server settings.
type Config struct {
	DatabaseURL string
}

// Load reads the configuration from the environment only; it never reads .env.
// DATABASE_URL wins when set, as in docker-compose.yml. Otherwise the URL is
// built from the POSTGRES_* variables, for a server run outside Docker.
func Load() (Config, error) {
	c := Config{DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.DatabaseURL == "" {
		// No defaults: every value comes from the environment.
		user, password, db := os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_DB")
		if user == "" || password == "" || db == "" {
			return Config{}, errors.New("set DATABASE_URL, or POSTGRES_USER, POSTGRES_PASSWORD and POSTGRES_DB")
		}
		c.DatabaseURL = (&url.URL{
			Scheme: "postgres",
			// UserPassword escapes special characters in the password.
			User: url.UserPassword(user, password),
			Host: "localhost:5432",
			Path: "/" + db,
		}).String()
	}
	return c, nil
}
