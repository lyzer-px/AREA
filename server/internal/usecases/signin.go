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
	ByUsername(ctx context.Context, username string) (*models.User, error)
	SetPasswordHash(ctx context.Context, id uuid.UUID, hash string) error
}

// SignInLockRepository is what SignIn needs from SIGN_IN_LOCKS.
type SignInLockRepository interface {
	Get(ctx context.Context, username string) (*models.SignInLock, error)
	RecordFailure(ctx context.Context, username string, now time.Time) (*models.SignInLock, error)
	Clear(ctx context.Context, username string) error
}

// SessionRepository is what SignIn needs from SESSIONS.
type SessionRepository interface {
	Create(ctx context.Context, userID uuid.UUID, hash []byte, createdAt time.Time) (*models.Session, error)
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

// WithPassword carries out UC-A3, in the order of 3.5: the lock, then the password, then the account's state, so a
// stranger learns neither whether a username exists nor the state of an account (TH2).
func (u *SignIn) WithPassword(ctx context.Context, username, password string) (*Session, string, error) {
	now := u.now()
	lock, err := u.locks.Get(ctx, username)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
	case err != nil:
		return nil, "", err
	case lock.LockedUntil != nil && lock.LockedUntil.After(now):
		return nil, "", Limited("too_many_attempts", lock.LockedUntil.Sub(now)) // 2b: no password check
	}

	user, err := u.users.ByUsername(ctx, username)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return nil, "", err
	}
	hash := auth.DummyHash // an unknown username, or a Google-only account, takes as long as a wrong password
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
		if _, err := u.locks.RecordFailure(ctx, username, now); err != nil {
			return nil, "", err
		}
		return nil, "", Unauthenticated("wrong_credentials") // 2a
	}

	if err := u.locks.Clear(ctx, username); err != nil { // RG41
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
