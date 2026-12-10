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

func (s *stubAccounts) Confirm(_ context.Context, token string) error {
	s.args = []string{token}
	return s.err
}

func (s *stubAccounts) ResendConfirmation(_ context.Context, email string) error {
	s.args = []string{email}
	return s.err
}

func (s *stubAccounts) RequestPasswordReset(_ context.Context, email string) error {
	s.args = []string{email}
	return s.err
}

func (s *stubAccounts) ResetPassword(_ context.Context, token, newPassword string) (int, error) {
	s.args = []string{token, newPassword}
	return 2, s.err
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

func TestConfirmAccount(t *testing.T) {
	tests := []struct {
		name, method, target, body string
		err                        error
		status                     int
		code                       string
	}{
		{name: "confirmed", method: http.MethodPost, target: "/account/confirm", body: `{"token":"t0k"}`, status: http.StatusNoContent},
		{name: "already confirmed", method: http.MethodPost, target: "/account/confirm", body: `{"token":"t0k"}`,
			err: usecases.Conflict("already_confirmed"), status: http.StatusConflict, code: "already_confirmed"},
		{name: "expired", method: http.MethodPost, target: "/account/confirm", body: `{"token":"t0k"}`,
			err: usecases.Invalid("link_expired"), status: http.StatusUnprocessableEntity, code: "link_expired"},
		{name: "unknown", method: http.MethodPost, target: "/account/confirm", body: `{"token":"t0k"}`,
			err: usecases.Invalid("link_invalid"), status: http.StatusUnprocessableEntity, code: "link_invalid"},
		{name: "no token", method: http.MethodPost, target: "/account/confirm", body: `{}`, status: http.StatusUnprocessableEntity, code: "invalid_input"},
		{name: "never on a GET", method: http.MethodGet, target: "/account/confirm?token=t0k", status: http.StatusNotFound, code: "not_found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stub := &stubAccounts{err: tc.err}
			rec := send(accountRouter(stub), tc.method, tc.target, tc.body)
			if tc.code != "" {
				checkProblem(t, rec, tc.status, tc.code)
				return
			}
			if rec.Code != tc.status || rec.Body.Len() != 0 || len(stub.args) != 1 || stub.args[0] != "t0k" {
				t.Fatalf("got %d %q, Confirm got %q; want %d, no body, token t0k", rec.Code, rec.Body, stub.args, tc.status)
			}
		})
	}
}

// The same 202 for any email: the use case never tells the handler more.
func TestResendConfirmation(t *testing.T) {
	stub := &stubAccounts{}
	rec := send(accountRouter(stub), http.MethodPost, "/account/confirm/resend", `{"email":"jm@example.com"}`)
	if rec.Code != http.StatusAccepted || strings.TrimSpace(rec.Body.String()) != `{"status":"confirmation_sent"}` || stub.args[0] != "jm@example.com" {
		t.Fatalf("got %d %s, ResendConfirmation got %q", rec.Code, rec.Body, stub.args)
	}
	checkProblem(t, send(accountRouter(stub), http.MethodPost, "/account/confirm/resend", `{}`), http.StatusUnprocessableEntity, "invalid_input")
}

// The same 202 for any email (TH2).
func TestRequestPasswordReset(t *testing.T) {
	stub := &stubAccounts{}
	rec := send(accountRouter(stub), http.MethodPost, "/password-reset", `{"email":"jm@example.com"}`)
	if rec.Code != http.StatusAccepted || strings.TrimSpace(rec.Body.String()) != `{"status":"reset_email_sent"}` || stub.args[0] != "jm@example.com" {
		t.Fatalf("got %d %s, RequestPasswordReset got %q", rec.Code, rec.Body, stub.args)
	}
	checkProblem(t, send(accountRouter(stub), http.MethodPost, "/password-reset", `{}`), http.StatusUnprocessableEntity, "invalid_input")
}

func TestResetPassword(t *testing.T) {
	const body = `{"token":"t0k","new_password":"correct horse battery staple"}`
	tests := []struct {
		name, body string
		err        error
		status     int
		code       string // problem code; empty: success
		location   string // first errors[].location
	}{
		{name: "reset", body: body, status: http.StatusNoContent},
		{name: "expired", body: body, err: usecases.Invalid("link_expired"), status: http.StatusUnprocessableEntity, code: "link_expired"},
		{name: "used", body: body, err: usecases.Invalid("link_invalid"), status: http.StatusUnprocessableEntity, code: "link_invalid"},
		{name: "bad password", body: body, err: usecases.Invalid("invalid_input", usecases.FieldError{Location: "body.new_password", Message: "too_short"}),
			status: http.StatusUnprocessableEntity, code: "invalid_input", location: "body.new_password"},
		{name: "no new password", body: `{"token":"t0k"}`, status: http.StatusUnprocessableEntity, code: "invalid_input"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stub := &stubAccounts{err: tc.err}
			rec := send(accountRouter(stub), http.MethodPost, "/password-reset/confirm", tc.body)
			if tc.code == "" {
				// The closed sessions are logged, never returned (3.6).
				if rec.Code != tc.status || rec.Body.Len() != 0 || strings.Join(stub.args, " ") != "t0k correct horse battery staple" {
					t.Fatalf("got %d %q, ResetPassword got %q; want %d, no body", rec.Code, rec.Body, stub.args, tc.status)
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
