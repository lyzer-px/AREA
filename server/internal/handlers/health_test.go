package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/lyzer-px/AREA/server/config"
)

func TestHealth(t *testing.T) {
	tests := []struct {
		name, status, dbError string
		ping                  func(context.Context) error
		code                  int
	}{
		{"up", "up", "", func(context.Context) error { return nil }, http.StatusOK},
		{"down", "down", "unreachable", func(context.Context) error { return errors.New("dial postgres://secret dsn") }, http.StatusServiceUnavailable},
		{"slow", "down", "timeout after 500 ms", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler), Ping: tt.ping})
			rec := send(h, http.MethodGet, "/health", "")
			var body struct {
				Status, Version string
				Checks          map[string]healthCheck
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body %q: %v", rec.Body, err)
			}
			db := body.Checks["database"]
			if rec.Code != tt.code || body.Status != tt.status || body.Version != testVersion || db.Status != tt.status || db.Error != tt.dbError {
				t.Fatalf("got %d %s, want %d with status %s and database error %q", rec.Code, rec.Body, tt.code, tt.status, tt.dbError)
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("body %s leaks the error", rec.Body)
			}
		})
	}
}
