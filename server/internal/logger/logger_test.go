package logger

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestNewDropsSecrets(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, slog.LevelInfo).Info("signed in",
		"user_id", "u1",
		"token", "s3cr3t-1", "Password", "s3cr3t-2", "smtp_secret", "s3cr3t-3",
		"api_key", "s3cr3t-4", "Authorization", "s3cr3t-5", "set_cookie", "s3cr3t-6",
		slog.Group("session", "access_token", "s3cr3t-7", "id", "s1"),
	)
	out := buf.String()
	if strings.Contains(out, "s3cr3t") {
		t.Errorf("a secret reached the log: %s", out)
	}
	for _, want := range []string{`"msg":"signed in"`, `"user_id":"u1"`, `"session":{"id":"s1"}`} {
		if !strings.Contains(out, want) {
			t.Errorf("log %s lacks %s", out, want)
		}
	}
}
