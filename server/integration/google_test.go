package integration

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"

	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// fakeIdentity is Google answering claims for any code.
type fakeIdentity struct{ claims oauth.Claims }

func (fakeIdentity) AuthURL(string, string, string) string { return "" }
func (f fakeIdentity) Identify(context.Context, string, string, string) (oauth.Claims, error) {
	return f.claims, nil
}

func (s *server) google(c oauth.Claims) *usecases.GoogleSignIn {
	return usecases.NewGoogleSignIn(repositories.NewTx(s.db), repositories.NewUsers(s.db), repositories.NewGoogleIdentities(s.db),
		repositories.NewSessions(s.db), fakeIdentity{c}, s.mail, slog.New(slog.DiscardHandler), "http://web.test")
}

func (s *server) signInGoogle(c oauth.Claims) (*usecases.Session, error) {
	sess, _, err := s.google(c).WithGoogle(context.Background(), "code", "verifier", "nonce")
	return sess, err
}

func (s *server) identityOf(userID any) *models.GoogleIdentity {
	var g models.GoogleIdentity
	if err := s.db.Where("user_id = ?", userID).First(&g).Error; err != nil {
		return nil
	}
	return &g
}

func refused(t *testing.T, err error, code string) {
	t.Helper()
	var ue *usecases.Error
	if !errors.As(err, &ue) || ue.Kind != usecases.KindForbidden || ue.Code != code {
		t.Fatalf("error = %v, want forbidden %s", err, code)
	}
}

func TestSignInWithGoogle(t *testing.T) {
	verified := func(sub, email string) oauth.Claims {
		return oauth.Claims{Subject: sub, Email: email, EmailVerified: true}
	}

	// Case 4: 6a, a new account.
	t.Run("6a new account", func(t *testing.T) {
		s := newServer(t)
		sess, err := s.signInGoogle(verified("g1", "jean.marc+area@gmail.com"))
		if err != nil {
			t.Fatal(err)
		}
		u := sess.User
		if u.Username != "jean.marc" || u.PasswordHash != nil || u.ConfirmedAt == nil || u.Role != models.RoleUser || u.Email != "jean.marc+area@gmail.com" {
			t.Errorf("user = %+v", u)
		}
		if g := s.identityOf(u.ID); g == nil || g.Subject != "g1" {
			t.Errorf("identity = %+v", g)
		}
		if s.count(&models.Session{}) != 1 || len(s.mail.Messages()) != 0 {
			t.Errorf("sessions %d, emails %d, want 1 and 0", s.count(&models.Session{}), len(s.mail.Messages()))
		}
	})

	// Case 5: the username taken.
	t.Run("6a username taken", func(t *testing.T) {
		s := newServer(t)
		s.addUser("JMK", "other@example.com", models.StateActive, true)
		sess, err := s.signInGoogle(verified("g1", "jmk@gmail.com"))
		if err != nil || sess.User.Username != "jmk2" {
			t.Fatalf("user = %+v, %v, want jmk2", sess, err)
		}
		sess, err = s.signInGoogle(verified("g2", "jmk@outlook.com"))
		if err != nil || sess.User.Username != "jmk3" {
			t.Fatalf("user = %+v, %v, want jmk3", sess, err)
		}
	})

	// Case 6: an existing link.
	t.Run("existing link", func(t *testing.T) {
		s := newServer(t)
		first, err := s.signInGoogle(verified("g1", "jmk@gmail.com"))
		if err != nil {
			t.Fatal(err)
		}
		// The Google email changed since: the subject decides.
		again, err := s.signInGoogle(verified("g1", "new@gmail.com"))
		if err != nil || again.User.ID != first.User.ID || s.count(&models.GoogleIdentity{}) != 1 || s.count(&models.User{}) != 1 {
			t.Fatalf("second sign-in: %+v, %v", again, err)
		}
	})

	// Case 7: 6b, linked to a confirmed account, which is told by email.
	t.Run("6b link", func(t *testing.T) {
		s := newServer(t)
		local := s.addUser("jmk", "JM@example.com", models.StateActive, true)
		sess, err := s.signInGoogle(verified("g1", "jm@example.com"))
		if err != nil || sess.User.ID != local.ID || s.identityOf(local.ID) == nil {
			t.Fatalf("sign-in: %+v, %v", sess, err)
		}
		if m := s.mail.Messages(); len(m) != 1 || m[0].Template != "google_linked" || m[0].To != "JM@example.com" {
			t.Errorf("emails = %+v, want one google_linked", m)
		}
	})

	// Case 8: 6c, an unconfirmed account is replaced.
	t.Run("6c replace unconfirmed", func(t *testing.T) {
		s := newServer(t)
		if rec := s.post("/account", registerBody("squatter", "jm@example.com", "correct horse battery staple")); rec.Code != 202 {
			t.Fatalf("register: %d %s", rec.Code, rec.Body)
		}
		if s.count(&models.AccountToken{}) != 1 {
			t.Fatal("no confirmation token")
		}
		sess, err := s.signInGoogle(verified("g1", "jm@example.com"))
		if err != nil || sess.User.Username != "jmuser" || sess.User.PasswordHash != nil {
			t.Fatalf("sign-in: %+v, %v", sess, err)
		}
		if s.count(&models.User{}) != 1 || s.count(&models.AccountToken{}) != 0 {
			t.Errorf("users %d, tokens %d, want 1 and 0", s.count(&models.User{}), s.count(&models.AccountToken{}))
		}
	})

	// Case 9: 6d, not verified.
	t.Run("6d unverified", func(t *testing.T) {
		s := newServer(t)
		local := s.addUser("jmk", "jm@example.com", models.StateActive, true)
		_, err := s.signInGoogle(oauth.Claims{Subject: "g1", Email: "jm@example.com"})
		refused(t, err, "google_email_unverified")
		if s.identityOf(local.ID) != nil || s.count(&models.Session{}) != 0 {
			t.Error("something was linked or opened")
		}
	})

	// Case 10: 6e, banned.
	t.Run("6e banned", func(t *testing.T) {
		s := newServer(t)
		s.addUser("jmk", "jm@example.com", models.StateBanned, true)
		_, err := s.signInGoogle(verified("g1", "jm@example.com"))
		refused(t, err, "account_unavailable")
		if s.count(&models.User{}) != 1 || s.count(&models.GoogleIdentity{}) != 0 || s.count(&models.Session{}) != 0 {
			t.Error("something was created")
		}
	})

	// Case 11: 7a, the linked account disabled since.
	t.Run("7a disabled", func(t *testing.T) {
		s := newServer(t)
		first, err := s.signInGoogle(verified("g1", "jm@example.com"))
		if err != nil {
			t.Fatal(err)
		}
		s.db.Model(&models.User{}).Where("id = ?", first.User.ID).Update("state", models.StateDisabled)
		_, err = s.signInGoogle(verified("g1", "jm@example.com"))
		refused(t, err, "account_unavailable")
		if s.count(&models.Session{}) != 1 {
			t.Errorf("sessions = %d, want only the first", s.count(&models.Session{}))
		}
	})

	// A disabled confirmed account with the email: refused, and the link is rolled back.
	t.Run("7a after a 6b link", func(t *testing.T) {
		s := newServer(t)
		local := s.addUser("jmk", "jm@example.com", models.StateDisabled, true)
		_, err := s.signInGoogle(verified("g1", "jm@example.com"))
		refused(t, err, "account_unavailable")
		if s.identityOf(local.ID) != nil || len(s.mail.Messages()) != 0 {
			t.Error("the identity stayed linked, or an email went")
		}
	})
}

// Two first sign-ins at once with the same Google account give one account and two sessions.
func TestSignInWithGoogleConcurrently(t *testing.T) {
	s := newServer(t)
	c := oauth.Claims{Subject: "g1", Email: "jm@example.com", EmailVerified: true}
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Go(func() { _, errs[i] = s.signInGoogle(c) })
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Errorf("sign-in: %v", err)
		}
	}
	if s.count(&models.User{}) != 1 || s.count(&models.GoogleIdentity{}) != 1 || s.count(&models.Session{}) != 4 {
		t.Errorf("users %d, identities %d, sessions %d, want 1, 1, 4", s.count(&models.User{}), s.count(&models.GoogleIdentity{}), s.count(&models.Session{}))
	}
}
