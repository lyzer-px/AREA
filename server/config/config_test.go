package config

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"strings"
	"testing"
)

var (
	key32 = base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	key16 = base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
)

// setEnv sets every variable Load reads: the valid base, then the changes. An empty value counts as unset.
func setEnv(t *testing.T, changes map[string]string) {
	t.Helper()
	env := map[string]string{
		"POSTGRES_USER":         "area",
		"POSTGRES_PASSWORD":     "db-secret",
		"POSTGRES_HOST":         "localhost",
		"POSTGRES_PORT":         "5432",
		"POSTGRES_DB":           "area",
		"AREA_ENCRYPTION_KEY":   key32,
		"AREA_PUBLIC_URL":       "http://localhost:8081",
		"AREA_SERVER_URL":       "https://api.example.com",
		"SMTP_HOST":             "localhost",
		"SMTP_PORT":             "1025",
		"SMTP_USERNAME":         "",
		"SMTP_PASSWORD":         "smtp-secret",
		"SMTP_FROM":             "AREA <no-reply@area.local>",
		"GOOGLE_CLIENT_ID":      "",
		"GOOGLE_CLIENT_SECRET":  "",
		"DISCORD_CLIENT_ID":     "",
		"DISCORD_CLIENT_SECRET": "",
		"LOG_LEVEL":             "",
		"AREA_ENV":              "",
	}
	for k, v := range changes {
		env[k] = v
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoadValid(t *testing.T) {
	setEnv(t, map[string]string{"POSTGRES_PASSWORD": "p@ss/w:rd"})
	c, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(c.EncryptionKey) != 32 || c.SMTPPort != 1025 || c.LogLevel != slog.LevelInfo || c.Env != "dev" ||
		c.PublicURL != "http://localhost:8081" || c.DatabaseURL != "postgres://area:p%40ss%2Fw%3Ard@localhost:5432/area" || c.SMTPFrom != "AREA <no-reply@area.local>" || c.Version == "" {
		t.Fatalf("Load() = %+v", c)
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr []string // the variables the error must name; none: Load must succeed
	}{
		{"missing variables are all listed", map[string]string{"POSTGRES_HOST": "", "POSTGRES_PASSWORD": "", "SMTP_HOST": ""}, []string{"POSTGRES_HOST", "POSTGRES_PASSWORD", "SMTP_HOST"}},
		{"database port not a number", map[string]string{"POSTGRES_PORT": "abc"}, []string{"POSTGRES_PORT"}},
		{"key not base64", map[string]string{"AREA_ENCRYPTION_KEY": "not base64!"}, []string{"AREA_ENCRYPTION_KEY"}},
		{"key of 16 bytes", map[string]string{"AREA_ENCRYPTION_KEY": key16}, []string{"AREA_ENCRYPTION_KEY"}},
		{"URL with no scheme", map[string]string{"AREA_PUBLIC_URL": "localhost:8081"}, []string{"AREA_PUBLIC_URL"}},
		{"URL with a trailing slash", map[string]string{"AREA_SERVER_URL": "http://localhost:8080/"}, []string{"AREA_SERVER_URL"}},
		{"port not a number", map[string]string{"SMTP_PORT": "abc"}, []string{"SMTP_PORT"}},
		{"port out of range", map[string]string{"SMTP_PORT": "70000"}, []string{"SMTP_PORT"}},
		{"sender not an address", map[string]string{"SMTP_FROM": "AREA no-reply"}, []string{"SMTP_FROM"}},
		{"unknown log level", map[string]string{"LOG_LEVEL": "verbose"}, []string{"LOG_LEVEL"}},
		{"log level set", map[string]string{"LOG_LEVEL": "debug"}, nil},
		{"unknown stage", map[string]string{"AREA_ENV": "production"}, []string{"AREA_ENV"}},
		{"stage set", map[string]string{"AREA_ENV": "prod"}, nil},
		{"only the Google client id", map[string]string{"GOOGLE_CLIENT_ID": "id"}, []string{"GOOGLE_CLIENT_ID"}},
		{"both Google values", map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "s"}, nil},
		{"only the Discord client id", map[string]string{"DISCORD_CLIENT_ID": "id"}, []string{"DISCORD_CLIENT_ID"}},
		{"only the Discord secret", map[string]string{"DISCORD_CLIENT_SECRET": "discord-secret"}, []string{"DISCORD_CLIENT_SECRET"}},
		{"both Discord values", map[string]string{"DISCORD_CLIENT_ID": "id", "DISCORD_CLIENT_SECRET": "s"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)
			_, err := Load()
			if len(tt.wantErr) == 0 {
				if err != nil {
					t.Fatalf("Load() error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Load() succeeded, want an error")
			}
			for _, name := range tt.wantErr {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error %q does not name %s", err, name)
				}
			}
		})
	}
}

func TestLoadErrorHidesValues(t *testing.T) {
	setEnv(t, map[string]string{"AREA_ENCRYPTION_KEY": key16, "SMTP_PORT": "abc", "SMTP_PASSWORD": "smtp-secret",
		"DISCORD_CLIENT_SECRET": "discord-secret"})
	_, err := Load()
	if err == nil {
		t.Fatal("Load() succeeded, want an error")
	}
	for _, v := range []string{key16, "smtp-secret", "abc", "discord-secret"} {
		if strings.Contains(err.Error(), v) {
			t.Errorf("error %q contains the value %q", err, v)
		}
	}
}

func TestLogValueHidesSecrets(t *testing.T) {
	setEnv(t, map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "google-secret",
		"DISCORD_CLIENT_ID": "id", "DISCORD_CLIENT_SECRET": "discord-secret"})
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("starting", "config", c)
	out := buf.String()
	if !strings.Contains(out, "[set]") {
		t.Errorf("log %s has no [set]", out)
	}
	for _, v := range []string{key32, "db-secret", "smtp-secret", "google-secret", "discord-secret"} {
		if strings.Contains(out, v) {
			t.Errorf("log %s contains the secret %q", out, v)
		}
	}
}
