package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// SignInUserRepository is what SignIn needs from USERS (L5).
type SignInUserRepository interface {
	ByLogin(ctx context.Context, login string) (*models.User, error)
	SetPasswordHash(ctx context.Context, id uuid.UUID, hash string) error
}

// SignInLockRepository is what SignIn needs from SIGN_IN_LOCKS.
type SignInLockRepository interface {
	Get(ctx context.Context, key string) (*models.SignInLock, error)
	RecordFailure(ctx context.Context, key string, now time.Time) (*models.SignInLock, error)
	Clear(ctx context.Context, key string) error
}

// SessionRepository is what SignIn needs from SESSIONS.
type SessionRepository interface {
	Create(ctx context.Context, userID uuid.UUID, hash []byte, createdAt time.Time) (*models.Session, error)
	ByHash(ctx context.Context, hash []byte) (*models.Session, *models.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// Session is a session just opened, with its user. The clear token is returned beside it, never stored (RG9).
type Session struct {
	models.Session
	User *models.User
}

// SignIn opens and checks sessions (UC-A3).
type SignIn struct {
	users    SignInUserRepository
	locks    SignInLockRepository
	sessions SessionRepository
	now      func() time.Time                                                              // replaced in tests
	verify   func(ctx context.Context, password, hash string) (ok, rehash bool, err error) // replaced in tests
}

// NewSignIn returns the sign-in use cases.
func NewSignIn(users SignInUserRepository, locks SignInLockRepository, sessions SessionRepository) *SignIn {
	return &SignIn{users: users, locks: locks, sessions: sessions, now: time.Now, verify: auth.VerifyPassword}
}

// WithPassword carries out UC-A3, in the order of 3.5: the account, then the lock, then the password, then the account's
// state, so a stranger learns neither whether a username or an email exists nor the state of an account (TH2). The lock
// belongs to the account, so its username and its email share one count.
func (u *SignIn) WithPassword(ctx context.Context, login, password string) (*Session, string, error) {
	now := u.now()
	user, err := u.users.ByLogin(ctx, login)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return nil, "", err
	}
	key := login // an unknown login is counted under itself, as an unknown username always was
	if user != nil {
		key = user.Username
	}
	lock, err := u.locks.Get(ctx, key)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
	case err != nil:
		return nil, "", err
	case lock.LockedUntil != nil && lock.LockedUntil.After(now):
		return nil, "", Limited("too_many_attempts", lock.LockedUntil.Sub(now)) // 2b: no password check
	}

	hash := auth.DummyHash // an unknown login, or a Google-only account, takes as long as a wrong password
	if user != nil && user.PasswordHash != nil {
		hash = *user.PasswordHash
	}
	ok, rehash, err := u.verify(ctx, password, hash)
	if err != nil {
		return nil, "", err
	}
	// shortcut: failures checked during the ~100 ms hash can pass the 5th before the lock lands; fine for one
	// person guessing, revisit with a row lock if the lockout must be exact.
	if !ok || hash == auth.DummyHash {
		if _, err := u.locks.RecordFailure(ctx, key, now); err != nil {
			return nil, "", err
		}
		return nil, "", Unauthenticated("wrong_credentials") // 2a
	}

	if err := u.locks.Clear(ctx, key); err != nil { // RG41
		return nil, "", err
	}
	if rehash {
		newHash, err := auth.HashPassword(ctx, password)
		if err != nil {
			return nil, "", err
		}
		if err := u.users.SetPasswordHash(ctx, user.ID, newHash); err != nil {
			return nil, "", err
		}
	}
	switch {
	case user.ConfirmedAt == nil:
		return nil, "", Forbidden("account_not_confirmed") // 3a
	case user.State != models.StateActive:
		return nil, "", Forbidden("account_unavailable") // 3b
	}

	token, tokenHash := auth.NewToken()
	s, err := u.sessions.Create(ctx, user.ID, tokenHash, now)
	if err != nil {
		return nil, "", err
	}
	return &Session{Session: *s, User: user}, token, nil
}

// Lookup finds the user and the session of token, for each signed-in request (3.6 Authentication). An unknown or
// expired session, or one whose account is no longer active and confirmed, is refused: the state is read at each
// request, so a disabled or banned user is out at once (3.7 Authorization).
func (u *SignIn) Lookup(ctx context.Context, token string) (*models.User, uuid.UUID, error) {
	s, user, err := u.sessions.ByHash(ctx, auth.HashToken(token))
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return nil, uuid.Nil, Unauthenticated("not_signed_in")
	case err != nil:
		return nil, uuid.Nil, err
	case !u.now().Before(s.ExpiresAt), user.State != models.StateActive, user.ConfirmedAt == nil:
		return nil, uuid.Nil, Unauthenticated("not_signed_in")
	}
	return user, s.ID, nil
}

// SignOut ends the session sessionID, and only it: the user's other devices stay signed in (UC-A5, RG11).
func (u *SignIn) SignOut(ctx context.Context, sessionID uuid.UUID) error {
	return u.sessions.Delete(ctx, sessionID)
}
