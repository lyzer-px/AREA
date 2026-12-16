package usecases

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// signInFakes are in-memory USERS, SIGN_IN_LOCKS and SESSIONS, recording the calls SignIn makes.
type signInFakes struct {
	users    map[string]*models.User // by lower-case username
	lock     *models.SignInLock
	calls    []string
	sessions []*models.Session
	rehashed string
}

func (f *signInFakes) ByLogin(_ context.Context, login string) (*models.User, error) {
	f.calls = append(f.calls, "ByLogin")
	for _, u := range f.users {
		if strings.EqualFold(u.Username, login) || strings.EqualFold(u.Email, login) {
			c := *u
			return &c, nil
		}
	}
	return nil, repositories.ErrNotFound
}

func (f *signInFakes) SetPasswordHash(_ context.Context, _ uuid.UUID, hash string) error {
	f.rehashed = hash
	return nil
}

func (f *signInFakes) Get(context.Context, string) (*models.SignInLock, error) {
	if f.lock == nil {
		return nil, repositories.ErrNotFound
	}
	return f.lock, nil
}

func (f *signInFakes) RecordFailure(context.Context, string, time.Time) (*models.SignInLock, error) {
	f.calls = append(f.calls, "RecordFailure")
	return f.lock, nil
}

func (f *signInFakes) Clear(context.Context, string) error {
	f.calls = append(f.calls, "Clear")
	return nil
}

func (f *signInFakes) Create(_ context.Context, userID uuid.UUID, hash []byte, createdAt time.Time) (*models.Session, error) {
	s := &models.Session{ID: uuid.New(), UserID: userID, TokenHash: hash, CreatedAt: createdAt, ExpiresAt: createdAt.Add(models.SessionTTL)}
	f.sessions = append(f.sessions, s)
	return s, nil
}

func (f *signInFakes) ByHash(_ context.Context, hash []byte) (*models.Session, *models.User, error) {
	for _, s := range f.sessions {
		if bytes.Equal(s.TokenHash, hash) {
			for _, u := range f.users {
				if u.ID == s.UserID {
					c := *u
					return s, &c, nil
				}
			}
		}
	}
	return nil, nil, repositories.ErrNotFound
}

func (f *signInFakes) Delete(_ context.Context, id uuid.UUID) error {
	for i, s := range f.sessions {
		if s.ID == id {
			f.sessions = append(f.sessions[:i], f.sessions[i+1:]...)
		}
	}
	return nil
}

const (
	rightPassword = "correct horse battery staple"
	storedHash    = "$argon2id$stored"
)

var signInNow = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

// newSignInTest returns SignIn on fakes holding one account jmk, with a fake clock and a fake Argon2id that records
// the hash it was given.
func newSignInTest(state string, confirmed bool, passwordHash *string) (*SignIn, *signInFakes, *[]string) {
	u := &models.User{ID: uuid.New(), Username: "jmk", Email: "jmk@example.com", Role: models.RoleUser, State: state, Language: models.LanguageEN, PasswordHash: passwordHash}
	if confirmed {
		u.ConfirmedAt = &signInNow
	}
	f := &signInFakes{users: map[string]*models.User{"jmk": u}}
	s := NewSignIn(f, f, f)
	s.now = func() time.Time { return signInNow }
	var verified []string
	s.verify = func(_ context.Context, password, hash string) (bool, bool, error) {
		verified = append(verified, hash)
		return password == rightPassword && hash == storedHash, false, nil
	}
	return s, f, &verified
}

func ptr(s string) *string { return &s }

func TestSignInWithPassword(t *testing.T) {
	tests := []struct {
		name               string
		state              string
		confirmed          bool
		hash               *string
		locked             bool
		username, password string
		wantKind           Kind // 0: signed in
		wantCode           string
		wantVerified       string // the hash Argon2id was run on; empty: not run
		wantCalls          string
	}{
		{name: "right password", state: models.StateActive, confirmed: true, hash: ptr(storedHash), username: "jmk", password: rightPassword,
			wantVerified: storedHash, wantCalls: "ByLogin Clear"},
		{name: "username in another case", state: models.StateActive, confirmed: true, hash: ptr(storedHash), username: "JMK", password: rightPassword,
			wantVerified: storedHash, wantCalls: "ByLogin Clear"},
		{name: "email in another case", state: models.StateActive, confirmed: true, hash: ptr(storedHash), username: "JMK@Example.com", password: rightPassword,
			wantVerified: storedHash, wantCalls: "ByLogin Clear"},
		{name: "wrong password with the email", state: models.StateActive, confirmed: true, hash: ptr(storedHash), username: "jmk@example.com", password: "wrong",
			wantKind: KindUnauthenticated, wantCode: "wrong_credentials", wantVerified: storedHash, wantCalls: "ByLogin RecordFailure"},
		{name: "wrong password", state: models.StateActive, confirmed: true, hash: ptr(storedHash), username: "jmk", password: "wrong",
			wantKind: KindUnauthenticated, wantCode: "wrong_credentials", wantVerified: storedHash, wantCalls: "ByLogin RecordFailure"},
		{name: "unknown username runs Argon2id on the dummy hash", state: models.StateActive, username: "nobody", password: rightPassword,
			wantKind: KindUnauthenticated, wantCode: "wrong_credentials", wantVerified: auth.DummyHash, wantCalls: "ByLogin RecordFailure"},
		{name: "Google-only account", state: models.StateActive, confirmed: true, username: "jmk", password: rightPassword,
			wantKind: KindUnauthenticated, wantCode: "wrong_credentials", wantVerified: auth.DummyHash, wantCalls: "ByLogin RecordFailure"},
		{name: "locked: no password check, even the right one", state: models.StateActive, confirmed: true, hash: ptr(storedHash), locked: true,
			username: "jmk", password: rightPassword, wantKind: KindLimited, wantCode: "too_many_attempts", wantCalls: "ByLogin"},
		{name: "locked account, signed in with its email", state: models.StateActive, confirmed: true, hash: ptr(storedHash), locked: true,
			username: "jmk@example.com", password: rightPassword, wantKind: KindLimited, wantCode: "too_many_attempts", wantCalls: "ByLogin"},
		{name: "unconfirmed, right password", state: models.StateActive, hash: ptr(storedHash), username: "jmk", password: rightPassword,
			wantKind: KindForbidden, wantCode: "account_not_confirmed", wantVerified: storedHash, wantCalls: "ByLogin Clear"},
		{name: "unconfirmed, wrong password: the state is not shown", state: models.StateActive, hash: ptr(storedHash), username: "jmk", password: "wrong",
			wantKind: KindUnauthenticated, wantCode: "wrong_credentials", wantVerified: storedHash, wantCalls: "ByLogin RecordFailure"},
		{name: "disabled", state: models.StateDisabled, confirmed: true, hash: ptr(storedHash), username: "jmk", password: rightPassword,
			wantKind: KindForbidden, wantCode: "account_unavailable", wantVerified: storedHash, wantCalls: "ByLogin Clear"},
		{name: "banned", state: models.StateBanned, confirmed: true, hash: ptr(storedHash), username: "jmk", password: rightPassword,
			wantKind: KindForbidden, wantCode: "account_unavailable", wantVerified: storedHash, wantCalls: "ByLogin Clear"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, f, verified := newSignInTest(tc.state, tc.confirmed, tc.hash)
			if tc.locked {
				until := signInNow.Add(10 * time.Minute)
				f.lock = &models.SignInLock{Identifier: "jmk", FailedCount: 5, WindowStartedAt: signInNow, LockedUntil: &until}
			}
			sess, token, err := s.WithPassword(context.Background(), tc.username, tc.password)

			if got := strings.Join(*verified, ","); got != tc.wantVerified {
				t.Errorf("Argon2id ran on %q, want %q", got, tc.wantVerified)
			}
			if got := strings.Join(f.calls, " "); got != tc.wantCalls {
				t.Errorf("calls %q, want %q", got, tc.wantCalls)
			}
			if tc.wantKind != 0 {
				var ue *Error
				if !errors.As(err, &ue) || ue.Kind != tc.wantKind || ue.Code != tc.wantCode {
					t.Fatalf("err %v, want kind %d %s", err, tc.wantKind, tc.wantCode)
				}
				if tc.locked && ue.RetryAfter != 10*time.Minute {
					t.Errorf("RetryAfter %v, want the rest of the lock", ue.RetryAfter)
				}
				if len(f.sessions) != 0 {
					t.Error("a session was opened")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(f.sessions) != 1 || !sess.ExpiresAt.Equal(signInNow.Add(7*24*time.Hour)) || sess.User.Username != "jmk" {
				t.Fatalf("sessions %v, returned %+v", f.sessions, sess)
			}
			if !bytes.Equal(f.sessions[0].TokenHash, auth.HashToken(token)) {
				t.Error("the stored hash is not the token's SHA-256")
			}
		})
	}
}

func TestSignInRehashes(t *testing.T) {
	s, f, _ := newSignInTest(models.StateActive, true, ptr(storedHash))
	s.verify = func(context.Context, string, string) (bool, bool, error) { return true, true, nil }
	if _, _, err := s.WithPassword(context.Background(), "jmk", rightPassword); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(f.rehashed, "$argon2id$v=19$m=65536,t=3,p=1$") {
		t.Errorf("rehashed to %q, want the current parameters", f.rehashed)
	}
}

// Cases 8 and 9 of AREA-293: an expired session, or one whose account is no longer active and confirmed, is refused.
func TestLookup(t *testing.T) {
	tests := []struct {
		name      string
		state     string
		confirmed bool
		after     time.Duration // time passed since sign-in
		token     string        // empty: the token of the session
		wantOK    bool
	}{
		{name: "valid", state: models.StateActive, confirmed: true, after: time.Hour, wantOK: true},
		{name: "a second before the end", state: models.StateActive, confirmed: true, after: models.SessionTTL - time.Second, wantOK: true},
		{name: "expired", state: models.StateActive, confirmed: true, after: models.SessionTTL},
		{name: "unknown token", state: models.StateActive, confirmed: true, token: "unknown"},
		{name: "disabled since", state: models.StateDisabled, confirmed: true},
		{name: "banned since", state: models.StateBanned, confirmed: true},
		{name: "not confirmed", state: models.StateActive},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, f, _ := newSignInTest(tc.state, tc.confirmed, ptr(storedHash))
			token, hash := auth.NewToken()
			sess, _ := f.Create(context.Background(), f.users["jmk"].ID, hash, signInNow)
			s.now = func() time.Time { return signInNow.Add(tc.after) }
			if tc.token != "" {
				token = tc.token
			}
			user, id, err := s.Lookup(context.Background(), token)
			if tc.wantOK {
				if err != nil || user.Username != "jmk" || id != sess.ID {
					t.Fatalf("user %v, session %v, err %v", user, id, err)
				}
				return
			}
			var ue *Error
			if !errors.As(err, &ue) || ue.Kind != KindUnauthenticated || ue.Code != "not_signed_in" {
				t.Fatalf("err %v, want not_signed_in", err)
			}
		})
	}
}
