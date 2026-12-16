package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// passwordHash is the hash of password, computed once: Argon2id takes about 100 ms.
var passwordHash = sync.OnceValue(func() string {
	h, err := auth.HashPassword(context.Background(), password)
	if err != nil {
		panic(err)
	}
	return h
})

// addSignInUser stores an account jmk with password, as if it had registered earlier.
func (s *server) addSignInUser(state string, confirmed bool, hash string) *models.User {
	s.t.Helper()
	u := s.addUser("jmk", "jm@example.com", state, confirmed)
	if err := repositories.NewUsers(s.db).SetPasswordHash(context.Background(), u.ID, hash); err != nil {
		s.t.Fatal(err)
	}
	return u
}

func signInBody(username, password, client string) string {
	return `{"username":"` + username + `","password":"` + password + `","client":"` + client + `"}`
}

// signIn posts the credentials as the mobile app, so the token comes back in the body.
func (s *server) signIn(username, password string) (*httptest.ResponseRecorder, string) {
	rec := s.post("/sessions", signInBody(username, password, "mobile"))
	var out struct{ Session struct{ Token string } }
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out.Session.Token
}

// fail signs in n times with a wrong password, each answered 401.
func (s *server) fail(username string, n int) {
	s.t.Helper()
	for range n {
		if rec, _ := s.signIn(username, "wrong password, surely"); rec.Code != http.StatusUnauthorized {
			s.t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
	}
}

// lock is the SIGN_IN_LOCKS row of identifier, or nil.
func (s *server) lock(identifier string) *models.SignInLock {
	s.t.Helper()
	l, err := repositories.NewSignInLocks(s.db).Get(context.Background(), identifier)
	if err != nil {
		return nil
	}
	return l
}

// later moves the failures back by d, as if d had passed.
func (s *server) later(d time.Duration) {
	s.t.Helper()
	err := s.db.Exec("UPDATE sign_in_locks SET window_started_at = window_started_at - make_interval(secs => ?), locked_until = locked_until - make_interval(secs => ?)",
		d.Seconds(), d.Seconds()).Error
	if err != nil {
		s.t.Fatal(err)
	}
}

func TestSignIn(t *testing.T) {
	t.Run("1. right password: a session of exactly 7 days, stored by its hash", func(t *testing.T) {
		s := newServer(t)
		u := s.addSignInUser(models.StateActive, true, passwordHash())
		rec, token := s.signIn("jmk", password)
		if rec.Code != http.StatusCreated || token == "" {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		var sess models.Session
		if err := s.db.Where("user_id = ?", u.ID).First(&sess).Error; err != nil {
			t.Fatal(err)
		}
		if sess.ExpiresAt.Sub(sess.CreatedAt) != 7*24*time.Hour || !bytes.Equal(sess.TokenHash, auth.HashToken(token)) {
			t.Errorf("session %+v", sess)
		}
	})

	t.Run("2. username in another case", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		if rec, _ := s.signIn("JMK", password); rec.Code != http.StatusCreated {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
	})

	t.Run("2b. email in another case", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		if rec, _ := s.signIn("JM@example.com", password); rec.Code != http.StatusCreated {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
	})

	t.Run("2c. the email and the username share one lock", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.fail("jm@example.com", 5)
		rec, _ := s.signIn("jmk", password)
		s.checkCode(rec, "too_many_attempts")
	})

	t.Run("3b. an unknown email longer than 30 characters is counted under itself", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.fail("someone.with.a.long.address@example.com", 1)
		if l := s.lock("someone.with.a.long.address@example.com"); l == nil || l.FailedCount != 1 {
			t.Errorf("lock %+v, want failed_count 1", l)
		}
	})

	t.Run("3 and 4. wrong password and unknown username: the same 401, both counted", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		wrong, _ := s.signIn("jmk", "wrong password, surely")
		unknown, _ := s.signIn("nobody", password)
		s.checkCode(wrong, "wrong_credentials")
		if wrong.Code != http.StatusUnauthorized || unknown.Code != wrong.Code || unknown.Body.String() != wrong.Body.String() {
			t.Fatalf("wrong password: %d %s; unknown username: %d %s", wrong.Code, wrong.Body, unknown.Code, unknown.Body)
		}
		for _, name := range []string{"jmk", "nobody"} {
			if l := s.lock(name); l == nil || l.FailedCount != 1 {
				t.Errorf("lock of %s: %+v, want failed_count 1", name, l)
			}
		}
	})

	t.Run("5. five failures lock, even the right password then gets 429", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.fail("jmk", 5)
		if l := s.lock("jmk"); l == nil || l.LockedUntil == nil {
			t.Fatalf("lock %+v, want locked_until set", l)
		}
		rec, _ := s.signIn("jmk", password)
		s.checkCode(rec, "too_many_attempts")
		retry, err := strconv.Atoi(rec.Header().Get("Retry-After"))
		if rec.Code != http.StatusTooManyRequests || err != nil || retry < 890 || retry > 900 {
			t.Fatalf("status %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
		}
	})

	t.Run("6. a failure after 15 minutes starts a new window", func(t *testing.T) {
		s := newServer(t)
		s.fail("jmk", 4)
		s.later(16 * time.Minute)
		s.fail("jmk", 1)
		if l := s.lock("jmk"); l == nil || l.FailedCount != 1 || l.LockedUntil != nil {
			t.Fatalf("lock %+v, want failed_count 1 and no lock", l)
		}
	})

	t.Run("7. 15 minutes after a lock, the right password signs in and clears it", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.fail("jmk", 5)
		s.later(15 * time.Minute)
		if rec, _ := s.signIn("jmk", password); rec.Code != http.StatusCreated {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		if l := s.lock("jmk"); l != nil {
			t.Errorf("lock %+v, want none", l)
		}
	})

	t.Run("8. a success after four failures clears them", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		s.fail("jmk", 4)
		if rec, _ := s.signIn("jmk", password); rec.Code != http.StatusCreated {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		if l := s.lock("jmk"); l != nil {
			t.Errorf("lock %+v, want none", l)
		}
	})

	t.Run("9. unconfirmed: 403 with the right password, 401 with a wrong one", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, false, passwordHash())
		rec, _ := s.signIn("jmk", password)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		s.checkCode(rec, "account_not_confirmed")
		rec, _ = s.signIn("jmk", "wrong password, surely")
		s.checkCode(rec, "wrong_credentials")
	})

	for _, state := range []string{models.StateDisabled, models.StateBanned} {
		t.Run("10. "+state+": 403 with the right password", func(t *testing.T) {
			s := newServer(t)
			s.addSignInUser(state, true, passwordHash())
			rec, _ := s.signIn("jmk", password)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			s.checkCode(rec, "account_unavailable")
			if s.count(&models.Session{}) != 0 {
				t.Error("a session was opened")
			}
		})
	}

	t.Run("11. a hash with t=2 is replaced by one with t=3", func(t *testing.T) {
		s := newServer(t)
		salt := make([]byte, 16)
		_, _ = rand.Read(salt)
		phc := base64.RawStdEncoding
		older := "$argon2id$v=19$m=65536,t=2,p=1$" + phc.EncodeToString(salt) + "$" +
			phc.EncodeToString(argon2.IDKey([]byte(password), salt, 2, 65536, 1, 32))
		u := s.addSignInUser(models.StateActive, true, older)
		if rec, _ := s.signIn("jmk", password); rec.Code != http.StatusCreated {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		var stored models.User
		if err := s.db.First(&stored, "id = ?", u.ID).Error; err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(*stored.PasswordHash, "$argon2id$v=19$m=65536,t=3,p=1$") {
			t.Errorf("stored hash %q, want t=3", *stored.PasswordHash)
		}
		if rec, _ := s.signIn("jmk", password); rec.Code != http.StatusCreated {
			t.Errorf("the new hash does not verify: %d", rec.Code)
		}
	})
}

// RecordFailure is one statement, so failures arriving together are all counted.
func TestRecordFailureConcurrently(t *testing.T) {
	s := newServer(t)
	locks := repositories.NewSignInLocks(s.db)
	now := time.Now()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := locks.RecordFailure(context.Background(), "JMK", now); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if l := s.lock("jmk"); l == nil || l.FailedCount != 8 || l.LockedUntil == nil {
		t.Fatalf("lock %+v, want 8 failures and a lock", l)
	}
}
