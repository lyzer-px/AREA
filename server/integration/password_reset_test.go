package integration

// AREA-294, UC-A6: the ticket's cases, numbered as in the ticket, through the router on PostgreSQL.

import (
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

const newPassword = "a brand new long passphrase"

func resetBody(token, password string) string {
	return `{"token":"` + token + `","new_password":"` + password + `"}`
}

// requestReset asks for a reset link for email: the answer is always the same 202 (TH2).
func (s *server) requestReset(email string) {
	s.t.Helper()
	rec := s.post("/password-reset", `{"email":"`+email+`"}`)
	if rec.Code != http.StatusAccepted || strings.TrimSpace(rec.Body.String()) != `{"status":"reset_email_sent"}` {
		s.t.Fatalf("POST /password-reset %s: %d %s", email, rec.Code, rec.Body)
	}
}

// resetToken requests a link for jmk and gives its token, read from the email.
func (s *server) resetToken() string {
	s.t.Helper()
	s.requestReset("jm@example.com")
	return s.linkToken("/reset-password")
}

// reset sets newPassword with token and checks the answer is 204.
func (s *server) reset(token string) {
	s.t.Helper()
	if rec := s.post("/password-reset/confirm", resetBody(token, newPassword)); rec.Code != http.StatusNoContent {
		s.t.Fatalf("reset: %d %s", rec.Code, rec.Body)
	}
}

// addGoogleIdentity links a Google identity to userID, as Google sign-in will (UC-A4).
func (s *server) addGoogleIdentity(userID uuid.UUID) {
	s.t.Helper()
	if err := s.db.Exec("INSERT INTO google_identities (id, user_id, subject, email, linked_at) VALUES (?, ?, 'google-sub-1', 'jm@example.com', now())",
		uuid.New(), userID).Error; err != nil {
		s.t.Fatal(err)
	}
}

func TestPasswordReset(t *testing.T) {
	ctx := context.Background()

	t.Run("1. confirmed account: one email with the username and a link; a token for 1 hour", func(t *testing.T) {
		s := newServer(t)
		u := s.addSignInUser(models.StateActive, true, passwordHash())
		before := time.Now()
		token := s.resetToken()
		if got := s.templates(); len(got) != 1 || got[0] != "reset_password" || s.mail.Messages()[0].To != "jm@example.com" {
			t.Fatalf("emails %v: want one reset_password to jm@example.com", got)
		}
		var tok models.AccountToken
		if err := s.db.Where("user_id = ? AND purpose = ?", u.ID, models.PurposeResetPassword).First(&tok).Error; err != nil {
			t.Fatal(err)
		}
		if string(tok.TokenHash) != string(auth.HashToken(token)) || tok.ExpiresAt.Before(before.Add(time.Hour)) || tok.ExpiresAt.After(time.Now().Add(time.Hour)) {
			t.Errorf("token %+v: want the link's hash, expiring 1 hour after the request", tok)
		}
	})

	t.Run("2. unknown, unconfirmed and banned: the same 202, no email, no token", func(t *testing.T) {
		s := newServer(t)
		s.addUser("ada", "ada@example.com", models.StateActive, false)
		s.addUser("bob", "bob@example.com", models.StateBanned, true)
		for _, email := range []string{"nobody@example.com", "ada@example.com", "bob@example.com"} {
			s.requestReset(email)
		}
		if got := s.templates(); len(got) != 0 || s.count(&models.AccountToken{}) != 0 {
			t.Fatalf("emails %v, %d tokens: want none", got, s.count(&models.AccountToken{}))
		}
	})

	t.Run("3. Google-only account: the reset_password_google email", func(t *testing.T) {
		s := newServer(t)
		s.addUser("jmk", "jm@example.com", models.StateActive, true) // no password (RG5)
		s.resetToken()
		if got := s.templates(); len(got) != 1 || got[0] != "reset_password_google" {
			t.Fatalf("emails %v: want reset_password_google", got)
		}
	})

	t.Run("4. a new request ends the older link", func(t *testing.T) {
		// The minute between two reset emails is in memory, so it is tested on the use case with a fake clock.
		s := newServer(t)
		u := s.addSignInUser(models.StateActive, true, passwordHash())
		old, hash := auth.NewToken()
		if err := repositories.NewAccountTokens(s.db).Create(ctx, u.ID, models.PurposeResetPassword, hash, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		token := s.resetToken()
		rec := s.post("/password-reset/confirm", resetBody(old, newPassword))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("the older link: %d %s", rec.Code, rec.Body)
		}
		s.checkCode(rec, "link_invalid")
		s.reset(token)
	})

	t.Run("5. the old password fails, the new one signs in", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.reset(s.resetToken())
		if rec, _ := s.signIn("jmk", password); rec.Code != http.StatusUnauthorized {
			t.Errorf("old password: %d, want 401", rec.Code)
		}
		if rec, _ := s.signIn("jmk", newPassword); rec.Code != http.StatusCreated {
			t.Errorf("new password: %d %s, want 201", rec.Code, rec.Body)
		}
	})

	t.Run("6. both sessions end", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		_, first := s.signIn("jmk", password)
		_, second := s.signIn("jmk", password)
		s.reset(s.resetToken())
		for _, token := range []string{first, second} {
			if rec := s.signOut(bearer(token)); rec.Code != http.StatusUnauthorized {
				t.Errorf("a session from before: %d, want 401", rec.Code)
			}
		}
		if n := s.count(&models.Session{}); n != 0 {
			t.Errorf("%d sessions left, want 0", n)
		}
	})

	t.Run("7. a locked username signs in at once after the reset", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.fail("jmk", 5)
		if l := s.lock("jmk"); l == nil || l.LockedUntil == nil {
			t.Fatal("jmk is not locked")
		}
		s.reset(s.resetToken())
		if rec, _ := s.signIn("jmk", newPassword); rec.Code != http.StatusCreated {
			t.Fatalf("after the reset: %d %s, want 201", rec.Code, rec.Body)
		}
	})

	t.Run("8. passkeys and the Google identity stay", func(t *testing.T) {
		s := newServer(t)
		u := s.addSignInUser(models.StateActive, true, passwordHash())
		s.addGoogleIdentity(u.ID)
		if err := s.db.Exec("INSERT INTO passkeys (id, user_id, credential_id, public_key, sign_count, name, created_at) VALUES (?, ?, 'cred', 'key', 0, 'Laptop', now())",
			uuid.New(), u.ID).Error; err != nil {
			t.Fatal(err)
		}
		s.reset(s.resetToken())
		var passkeys, identities int64
		s.db.Raw("SELECT count(*) FROM passkeys").Scan(&passkeys)
		s.db.Raw("SELECT count(*) FROM google_identities").Scan(&identities)
		if passkeys != 1 || identities != 1 {
			t.Errorf("%d passkeys, %d Google identities: want both kept", passkeys, identities)
		}
	})

	refused := []struct {
		name, code string
		token      func(s *server) string
	}{
		{"9. the same link twice: link_invalid", "link_invalid", func(s *server) string {
			token := s.resetToken()
			s.reset(token)
			return token
		}},
		{"10. past 1 hour: link_expired", "link_expired", func(s *server) string {
			token := s.resetToken()
			if err := s.db.Exec("UPDATE account_tokens SET expires_at = expires_at - interval '1 hour'").Error; err != nil {
				s.t.Fatal(err)
			}
			return token
		}},
		{"12. a confirm_email token: link_invalid", "link_invalid", func(s *server) string {
			var u models.User
			s.db.First(&u)
			token, hash := auth.NewToken()
			if err := repositories.NewAccountTokens(s.db).Create(ctx, u.ID, models.PurposeConfirmEmail, hash, time.Now().Add(time.Hour)); err != nil {
				s.t.Fatal(err)
			}
			return token
		}},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			s := newServer(t)
			s.addSignInUser(models.StateActive, true, passwordHash())
			token := tc.token(s)
			rec := s.post("/password-reset/confirm", resetBody(token, "yet another long passphrase"))
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			s.checkCode(rec, tc.code)
		})
	}

	t.Run("11. 8 characters: 422 at body.new_password; the same link then works", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		token := s.resetToken()
		rec := s.post("/password-reset/confirm", resetBody(token, "8 chars!"))
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"location":"body.new_password"`) {
			t.Fatalf("status %d, body %s: want 422 at body.new_password", rec.Code, rec.Body)
		}
		s.reset(token)
	})

	t.Run("13. Google-only: signs in with its username and the new password; Google stays linked", func(t *testing.T) {
		s := newServer(t)
		u := s.addUser("jmk", "jm@example.com", models.StateActive, true)
		s.addGoogleIdentity(u.ID)
		s.reset(s.resetToken())
		if rec, _ := s.signIn("jmk", newPassword); rec.Code != http.StatusCreated {
			t.Fatalf("sign-in: %d %s, want 201", rec.Code, rec.Body)
		}
		// shortcut: Google sign-in does not exist yet (UC-A4); this checks the identity it will use is kept.
		var identities int64
		s.db.Raw("SELECT count(*) FROM google_identities WHERE user_id = ?", u.ID).Scan(&identities)
		if identities != 1 {
			t.Error("the Google identity is gone")
		}
	})
}

// A link used by two requests at once works once (RG13).
func TestResetPasswordConcurrently(t *testing.T) {
	s := newServer(t)
	s.addSignInUser(models.StateActive, true, passwordHash())
	token := s.resetToken()
	codes := make(chan int, 2)
	for range 2 {
		go func() { codes <- s.post("/password-reset/confirm", resetBody(token, newPassword)).Code }()
	}
	a, b := <-codes, <-codes
	if (a == http.StatusNoContent) == (b == http.StatusNoContent) {
		t.Fatalf("statuses %d and %d: want exactly one 204", a, b)
	}
}
