// Package config reads and checks the environment variables, once at startup.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// version is set at build time: go build -ldflags "-X github.com/lyzer-px/AREA/server/config.version=1.2.3".
var version = "dev"

// Config holds the server settings.
type Config struct {
	DatabaseURL        string
	EncryptionKey      []byte // decoded, 32 bytes
	PublicURL          string // the web client, no trailing slash
	ServerURL          string // this server, no trailing slash
	SMTPHost           string
	SMTPPort           int
	SMTPUsername       string
	SMTPPassword       string
	SMTPFrom           string
	GoogleClientID     string // empty with GoogleClientSecret: Google sign-in is off
	GoogleClientSecret string
	LogLevel           slog.Level
	Version            string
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
	required := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			bad(name, "required")
		}
		return v
	}
	baseURL := func(name string) string {
		v := required(name)
		if u, err := url.Parse(v); v != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.HasSuffix(v, "/")) {
			bad(name, "must be an absolute http or https URL with no trailing slash")
		}
		return v
	}

	c := &Config{
		DatabaseURL:        required("DATABASE_URL"),
		PublicURL:          baseURL("AREA_PUBLIC_URL"),
		ServerURL:          baseURL("AREA_SERVER_URL"),
		SMTPHost:           required("SMTP_HOST"),
		SMTPUsername:       os.Getenv("SMTP_USERNAME"),
		SMTPPassword:       os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:           required("SMTP_FROM"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		Version:            version,
	}

	if v := required("AREA_ENCRYPTION_KEY"); v != "" {
		key, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(key) != 32 {
			bad("AREA_ENCRYPTION_KEY", "must be 32 bytes in base64 (openssl rand -base64 32)")
		}
		c.EncryptionKey = key
	}
	if v := required("SMTP_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			bad("SMTP_PORT", "must be an integer from 1 to 65535")
		}
		c.SMTPPort = port
	}
	level, ok := logLevels[os.Getenv("LOG_LEVEL")]
	if !ok {
		bad("LOG_LEVEL", "must be debug, info, warn or error")
	}
	c.LogLevel = level
	if (c.GoogleClientID == "") != (c.GoogleClientSecret == "") {
		bad("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET", "must be both set or both empty")
	}

	if len(problems) > 0 {
		return nil, fmt.Errorf("invalid configuration:\n%w", errors.Join(problems...))
	}
	return c, nil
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
		slog.String("log_level", c.LogLevel.String()),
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
