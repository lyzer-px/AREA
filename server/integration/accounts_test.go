package integration

import (
	"bytes"
	"context"
	"net/http"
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
