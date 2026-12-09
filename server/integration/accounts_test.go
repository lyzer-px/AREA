package integration

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

const password = "correct horse battery staple"

func registerBody(username, email, password string) string {
	return `{"username":"` + username + `","email":"` + email + `","password":"` + password + `"}`
}

// addUser stores an account directly, as if it had registered earlier.
func (s *server) addUser(username, email, state string, confirmed bool) *models.User {
	s.t.Helper()
	u := &models.User{ID: uuid.New(), Username: username, Email: email, Role: models.RoleUser, State: state, Language: models.LanguageEN}
	if confirmed {
		now := time.Now()
		u.ConfirmedAt = &now
	}
	if err := repositories.NewUsers(s.db).Create(context.Background(), u); err != nil {
		s.t.Fatal(err)
	}
	return u
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name       string
		existing   [][2]string // username, email of active accounts
		banned     string      // email of a banned account
		body       string
		wantStatus int
		wantCode   string
		wantUsers  int64
		wantMails  []string
	}{
		{name: "new account", body: registerBody("jmk", "jm@example.com", password),
			wantStatus: http.StatusAccepted, wantUsers: 1, wantMails: []string{"confirm_email"}},
		{name: "email of an account, other case", existing: [][2]string{{"ada", "jm@example.com"}}, body: registerBody("jmk", "JM@Example.COM", password),
			wantStatus: http.StatusAccepted, wantUsers: 1, wantMails: []string{"account_exists"}},
		{name: "email of a banned account", banned: "jm@example.com", body: registerBody("jmk", "jm@example.com", password),
			wantStatus: http.StatusAccepted, wantUsers: 1},
		{name: "username taken, other case", existing: [][2]string{{"JMK", "other@example.com"}}, body: registerBody("jmk", "jm@example.com", password),
			wantStatus: http.StatusConflict, wantCode: "username_taken", wantUsers: 1},
		{name: "three bad fields", body: registerBody("jm k", "JM <jm@example.com>", "Password1234"),
			wantStatus: http.StatusUnprocessableEntity, wantCode: "invalid_input"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newServer(t)
			for _, e := range tc.existing {
				s.addUser(e[0], e[1], models.StateActive, true)
			}
			if tc.banned != "" {
				s.addUser("banned", tc.banned, models.StateBanned, true)
			}
			rec := s.post("/account", tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status %d %s, want %d", rec.Code, rec.Body, tc.wantStatus)
			}
			if tc.wantCode != "" {
				s.checkCode(rec, tc.wantCode)
			} else if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"confirmation_sent"}` {
				t.Errorf("body %s", got)
			}
			if n := s.count(&models.User{}); n != tc.wantUsers {
				t.Errorf("%d users, want %d", n, tc.wantUsers)
			}
			if got := s.templates(); strings.Join(got, ",") != strings.Join(tc.wantMails, ",") {
				t.Errorf("emails %v, want %v", got, tc.wantMails)
			}
		})
	}
}

// The new account is stored unconfirmed, with an Argon2id hash and a 24-hour link stored as a hash only.
func TestRegisterStoresTheAccount(t *testing.T) {
	s := newServer(t)
	if rec := s.post("/account", registerBody("JmK", " jm@example.com ", password)); rec.Code != http.StatusAccepted {
		t.Fatalf("status %d %s", rec.Code, rec.Body)
	}
	u, err := repositories.NewUsers(s.db).ByUsername(context.Background(), "jmk")
	if err != nil {
		t.Fatal(err)
	}
	if u.Username != "JmK" || u.Email != "jm@example.com" || u.ConfirmedAt != nil || u.Role != "user" || u.State != "active" || u.Language != "en" {
		t.Fatalf("user %+v", u)
	}
	if ok, _, err := auth.VerifyPassword(context.Background(), password, *u.PasswordHash); !ok || err != nil {
		t.Fatalf("stored hash %q does not verify: %v", *u.PasswordHash, err)
	}
	var tok models.AccountToken
	if err := s.db.Where("user_id = ?", u.ID).First(&tok).Error; err != nil {
		t.Fatal(err)
	}
	if tok.Purpose != "confirm_email" || tok.UsedAt != nil || time.Until(tok.ExpiresAt) < 23*time.Hour || time.Until(tok.ExpiresAt) > 24*time.Hour {
		t.Fatalf("token %+v: want an unused confirm_email link for 24 hours", tok)
	}
	if !bytes.Equal(auth.HashToken(s.emailedToken()), tok.TokenHash) {
		t.Error("the emailed token is not the stored one")
	}
}

// registered registers jmk through the API and returns the token of the emailed link.
func (s *server) registered() string {
	s.t.Helper()
	if rec := s.post("/account", registerBody("jmk", "jm@example.com", password)); rec.Code != http.StatusAccepted {
		s.t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	return s.emailedToken()
}

func confirmBody(token string) string { return `{"token":"` + token + `"}` }

// The cases of AREA-290, through the API, on PostgreSQL.
func TestConfirm(t *testing.T) {
	tests := []struct {
		name          string
		token         string // "emailed": the link's token; "reset": a reset_password token; else sent as is
		before        int    // confirmations of the same token before this one
		expired       bool
		wantStatus    int
		wantCode      string
		wantConfirmed bool
	}{
		{name: "fresh link", token: "emailed", wantStatus: http.StatusNoContent, wantConfirmed: true},
		{name: "used again", token: "emailed", before: 1, wantStatus: http.StatusConflict, wantCode: "already_confirmed", wantConfirmed: true},
		{name: "expired", token: "emailed", expired: true, wantStatus: http.StatusUnprocessableEntity, wantCode: "link_expired"},
		{name: "random token", token: strings.Repeat("x", 43), wantStatus: http.StatusUnprocessableEntity, wantCode: "link_invalid"},
		{name: "reset link sent to confirm", token: "reset", wantStatus: http.StatusUnprocessableEntity, wantCode: "link_invalid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newServer(t)
			token := s.registered()
			u, _ := repositories.NewUsers(s.db).ByUsername(context.Background(), "jmk")
			switch tc.token {
			case "emailed":
			case "reset":
				var hash []byte
				token, hash = auth.NewToken()
				if err := repositories.NewAccountTokens(s.db).Create(context.Background(), u.ID, models.PurposeResetPassword, hash, time.Now().Add(time.Hour)); err != nil {
					t.Fatal(err)
				}
			default:
				token = tc.token
			}
			for range tc.before {
				if rec := s.post("/account/confirm", confirmBody(token)); rec.Code != http.StatusNoContent {
					t.Fatalf("first confirmation: %d %s", rec.Code, rec.Body)
				}
			}
			if tc.expired {
				s.db.Exec("UPDATE account_tokens SET expires_at = now() - interval '1 second'")
			}

			rec := s.post("/account/confirm", confirmBody(token))
			if rec.Code != tc.wantStatus {
				t.Fatalf("status %d %s, want %d", rec.Code, rec.Body, tc.wantStatus)
			}
			if tc.wantCode != "" {
				s.checkCode(rec, tc.wantCode)
			}
			u, _ = repositories.NewUsers(s.db).ByID(context.Background(), u.ID)
			if confirmed := u.ConfirmedAt != nil; confirmed != tc.wantConfirmed {
				t.Errorf("confirmed = %v, want %v", confirmed, tc.wantConfirmed)
			}
		})
	}
}

// Case 6: two confirmations of one token at the same time: one succeeds, the other fails, and used_at is set once.
func TestConfirmConcurrently(t *testing.T) {
	s := newServer(t)
	token := s.registered()
	codes := make(chan int, 2)
	for range 2 {
		go func() { codes <- s.post("/account/confirm", confirmBody(token)).Code }()
	}
	a, b := <-codes, <-codes
	if (a == http.StatusNoContent) == (b == http.StatusNoContent) {
		t.Fatalf("statuses %d and %d: want exactly one 204", a, b)
	}
	var used int64
	s.db.Raw("SELECT count(*) FROM account_tokens WHERE used_at IS NOT NULL").Scan(&used)
	if used != 1 {
		t.Errorf("%d used tokens, want 1", used)
	}
}

// Cases 7 to 9: a new link replaces the old one; any email gets the same answer; one email a minute.
func TestResendConfirmation(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		state     string
		confirmed bool
		requests  int
		wantMails int
	}{
		{name: "unconfirmed account", email: "jm@example.com", state: models.StateActive, requests: 1, wantMails: 1},
		{name: "unknown email", email: "nobody@example.com", state: models.StateActive, requests: 1},
		{name: "confirmed account", email: "jm@example.com", state: models.StateActive, confirmed: true, requests: 1},
		{name: "banned account", email: "jm@example.com", state: models.StateBanned, requests: 1},
		{name: "twice within a minute", email: "jm@example.com", state: models.StateActive, requests: 2, wantMails: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newServer(t)
			u := s.addUser("jmk", "jm@example.com", tc.state, tc.confirmed)
			old, hash := auth.NewToken()
			if err := repositories.NewAccountTokens(s.db).Create(context.Background(), u.ID, models.PurposeConfirmEmail, hash, time.Now().Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
			for range tc.requests {
				rec := s.post("/account/confirm/resend", `{"email":"`+tc.email+`"}`)
				if rec.Code != http.StatusAccepted || strings.TrimSpace(rec.Body.String()) != `{"status":"confirmation_sent"}` {
					t.Fatalf("got %d %s, want the same 202 for any email", rec.Code, rec.Body)
				}
			}
			if n := len(s.mail.Messages()); n != tc.wantMails {
				t.Fatalf("%d emails, want %d", n, tc.wantMails)
			}
			if tc.wantMails == 0 {
				return
			}
			rec := s.post("/account/confirm", confirmBody(old))
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("old link: %d %s, want 422 link_invalid", rec.Code, rec.Body)
			}
			s.checkCode(rec, "link_invalid")
			if rec := s.post("/account/confirm", confirmBody(s.emailedToken())); rec.Code != http.StatusNoContent {
				t.Errorf("new link: %d %s, want 204", rec.Code, rec.Body)
			}
		})
	}
}

// Case 10: no GET acts on a token.
func TestConfirmIsNeverAGet(t *testing.T) {
	s := newServer(t)
	token := s.registered()
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/account/confirm?token="+token, nil))
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET: %d, want 404 or 405", rec.Code)
	}
	u, _ := repositories.NewUsers(s.db).ByUsername(context.Background(), "jmk")
	if u.ConfirmedAt != nil {
		t.Error("a GET confirmed the account")
	}
}
