// Package config reads and checks the environment variables, once at startup.
package config

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
)

// version is set at build time: go build -ldflags "-X github.com/lyzer-px/AREA/server/config.version=1.2.3".
var version = "dev"

// Config holds the server settings.
type Config struct {
	DatabaseURL         string
	EncryptionKey       []byte // decoded, 32 bytes
	PublicURL           string // the web client, no trailing slash
	ServerURL           string // this server, no trailing slash
	SMTPHost            string
	SMTPPort            int
	SMTPUsername        string
	SMTPPassword        string
	SMTPFrom            string
	GoogleClientID      string // empty with GoogleClientSecret: Google sign-in is off
	GoogleClientSecret  string
	DiscordClientID     string // empty with DiscordClientSecret: Discord shows disabled in the catalogue
	DiscordClientSecret string
	GitHubClientID      string // empty with GitHubClientSecret: GitHub shows disabled in the catalogue
	GitHubClientSecret  string
	LogLevel            slog.Level
	Env                 string // the stage: dev, staging or prod
	Version             string
}

var logLevels = map[string]slog.Level{
	"":      slog.LevelInfo,
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

// Load reads the configuration from the process environment only, never from a .env file:
// in development the shell sources .env before the server starts.
// It checks every variable and returns one error listing every problem, one per line.
// A problem names the variable and the rule, never the value.
func Load() (*Config, error) {
	var problems []error
	bad := func(name, rule string) { problems = append(problems, fmt.Errorf("%s: %s", name, rule)) }
	// mustGetenv records a missing variable instead of exiting, so every problem is reported at once.
	mustGetenv := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			bad(name, "required")
		}
		return v
	}
	port := func(name string) int {
		v := mustGetenv(name)
		p, err := strconv.Atoi(v)
		if v != "" && (err != nil || p < 1 || p > 65535) {
			bad(name, "must be an integer from 1 to 65535")
		}
		return p
	}
	baseURL := func(name string) string {
		v := mustGetenv(name)
		if u, err := url.Parse(v); v != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.HasSuffix(v, "/")) {
			bad(name, "must be an absolute http or https URL with no trailing slash")
		}
		return v
	}

	c := &Config{
		DatabaseURL:         postgresURL(mustGetenv("POSTGRES_USER"), mustGetenv("POSTGRES_PASSWORD"), mustGetenv("POSTGRES_HOST"), port("POSTGRES_PORT"), mustGetenv("POSTGRES_DB")),
		PublicURL:           baseURL("AREA_PUBLIC_URL"),
		ServerURL:           baseURL("AREA_SERVER_URL"),
		SMTPHost:            mustGetenv("SMTP_HOST"),
		SMTPPort:            port("SMTP_PORT"),
		SMTPUsername:        os.Getenv("SMTP_USERNAME"),
		SMTPPassword:        os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:            mustGetenv("SMTP_FROM"),
		GoogleClientID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		DiscordClientID:     os.Getenv("DISCORD_CLIENT_ID"),
		DiscordClientSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
		GitHubClientID:      os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret:  os.Getenv("GITHUB_CLIENT_SECRET"),
		Version:             version,
	}

	if v := mustGetenv("AREA_ENCRYPTION_KEY"); v != "" {
		key, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(key) != 32 {
			bad("AREA_ENCRYPTION_KEY", "must be 32 bytes in base64 (openssl rand -base64 32)")
		}
		c.EncryptionKey = key
	}
	level, ok := logLevels[os.Getenv("LOG_LEVEL")]
	if !ok {
		bad("LOG_LEVEL", "must be debug, info, warn or error")
	}
	c.LogLevel = level
	if c.Env = cmp.Or(os.Getenv("AREA_ENV"), "dev"); !slices.Contains([]string{"dev", "staging", "prod"}, c.Env) {
		bad("AREA_ENV", "must be dev, staging or prod")
	}
	if _, err := mail.ParseAddress(c.SMTPFrom); c.SMTPFrom != "" && err != nil {
		bad("SMTP_FROM", "must be an email address, such as AREA <no-reply@example.com>")
	}
	if (c.GoogleClientID == "") != (c.GoogleClientSecret == "") {
		bad("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET", "must be both set or both empty")
	}
	if (c.DiscordClientID == "") != (c.DiscordClientSecret == "") {
		bad("DISCORD_CLIENT_ID, DISCORD_CLIENT_SECRET", "must be both set or both empty")
	}

	if (c.GitHubClientID == "") != (c.GitHubClientSecret == "") {
		bad("GITHUB_CLIENT_ID, GITHUB_CLIENT_SECRET", "must be both set or both empty")
	}

	if len(problems) > 0 {
		return nil, fmt.Errorf("invalid configuration:\n%w", errors.Join(problems...))
	}
	return c, nil
}

// postgresURL builds the connection URL from its parts; UserPassword escapes special characters in the password.
func postgresURL(user, password, host string, port int, db string) string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(host, strconv.Itoa(port)),
		Path:   "/" + db,
	}).String()
}

// LogValue hides the secrets, so logging the configuration never prints one.
func (c *Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("database_url", redactURL(c.DatabaseURL)),
		slog.String("encryption_key", secret(len(c.EncryptionKey) > 0)),
		slog.String("public_url", c.PublicURL),
		slog.String("server_url", c.ServerURL),
		slog.String("smtp_host", c.SMTPHost),
		slog.Int("smtp_port", c.SMTPPort),
		slog.String("smtp_username", c.SMTPUsername),
		slog.String("smtp_password", secret(c.SMTPPassword != "")),
		slog.String("smtp_from", c.SMTPFrom),
		slog.String("google_client_id", c.GoogleClientID),
		slog.String("google_client_secret", secret(c.GoogleClientSecret != "")),
		slog.String("discord_client_id", c.DiscordClientID),
		slog.String("discord_client_secret", secret(c.DiscordClientSecret != "")),
		slog.String("github_client_id", c.GitHubClientID),
		slog.String("github_client_secret", secret(c.GitHubClientSecret != "")),
		slog.String("log_level", c.LogLevel.String()),
		slog.String("env", c.Env),
		slog.String("version", c.Version),
	)
}

func secret(set bool) string {
	if set {
		return "[set]"
	}
	return "[empty]"
}

// redactURL replaces the password of a database URL with [set]. A value that does not parse is hidden whole.
func redactURL(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return secret(s != "")
	}
	if _, ok := u.User.Password(); !ok {
		return s
	}
	return strings.Replace(u.Redacted(), ":xxxxx@", ":[set]@", 1)
}
