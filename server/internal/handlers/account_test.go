package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// stubAccounts answers with err and records the last call.
type stubAccounts struct {
	err  error
	args []string
}

func (s *stubAccounts) Register(_ context.Context, username, email, password string) error {
	s.args = []string{username, email, password}
	return s.err
}

func accountRouter(s *stubAccounts) http.Handler {
	return NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler), Accounts: s})
}

func TestRegisterAccount(t *testing.T) {
	const body = `{"username":"jmk","email":"jm@example.com","password":"correct horse battery staple"}`
	tests := []struct {
		name, body string
		err        error
		status     int
		code       string // problem code; empty: success
		location   string // first errors[].location
	}{
		{name: "registered, or the email has an account", body: body, status: http.StatusAccepted},
		{name: "bad password", body: body, err: usecases.Invalid("invalid_input", usecases.FieldError{Location: "body.password", Message: "too_short"}),
			status: http.StatusUnprocessableEntity, code: "invalid_input", location: "body.password"},
		{name: "username taken", body: body, err: usecases.Conflict("username_taken"), status: http.StatusConflict, code: "username_taken"},
		{name: "missing field", body: `{"username":"jmk","email":"jm@example.com"}`, status: http.StatusUnprocessableEntity, code: "invalid_input"},
		{name: "unknown field", body: `{"username":"jmk","email":"jm@example.com","password":"x","role":"admin"}`, status: http.StatusUnprocessableEntity, code: "invalid_input"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stub := &stubAccounts{err: tc.err}
			rec := send(accountRouter(stub), http.MethodPost, "/account", tc.body)
			if tc.code == "" {
				if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != `{"status":"confirmation_sent"}` {
					t.Fatalf("got %d %s, want %d {\"status\":\"confirmation_sent\"}", rec.Code, rec.Body, tc.status)
				}
				if strings.Join(stub.args, " ") != "jmk jm@example.com correct horse battery staple" {
					t.Errorf("Register got %q", stub.args)
				}
				return
			}
			p := checkProblem(t, rec, tc.status, tc.code)
			if tc.location != "" && (len(p.Errors) == 0 || p.Errors[0].Location != tc.location) {
				t.Errorf("errors %+v, want %s first", p.Errors, tc.location)
			}
		})
	}
}
