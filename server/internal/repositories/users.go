package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Users runs the queries on USERS.
type Users struct{ db *gorm.DB }

// NewUsers returns the USERS repository.
func NewUsers(db *gorm.DB) *Users { return &Users{db: db} }

// Create inserts u. A username or an email already used, in any case, gives ErrDuplicate.
func (r *Users) Create(ctx context.Context, u *models.User) error {
	return translate(conn(ctx, r.db).Create(u).Error)
}

// ByEmail finds the account using email, without regard to case, or gives ErrNotFound.
func (r *Users) ByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.first(ctx, "lower(email) = lower(?)", email)
}

// ByUsername finds the account using username, without regard to case, or gives ErrNotFound.
func (r *Users) ByUsername(ctx context.Context, username string) (*models.User, error) {
	return r.first(ctx, "lower(username) = lower(?)", username)
}

// ByLogin finds the account whose username or email is login, without regard to case, or gives ErrNotFound (UC-A3).
func (r *Users) ByLogin(ctx context.Context, login string) (*models.User, error) {
	return r.first(ctx, "lower(username) = lower(?) OR lower(email) = lower(?)", login, login)
}

// ByID finds the account id, or gives ErrNotFound.
func (r *Users) ByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return r.first(ctx, "id = ?", id)
}

// Confirm marks the account id as confirmed at now (RG4).
func (r *Users) Confirm(ctx context.Context, id uuid.UUID, now time.Time) error {
	return conn(ctx, r.db).Model(&models.User{ID: id}).Update("confirmed_at", now).Error
}

// SetPasswordHash replaces the password hash of the account id, as a rehash with newer parameters does (3.7).
func (r *Users) SetPasswordHash(ctx context.Context, id uuid.UUID, hash string) error {
	return conn(ctx, r.db).Model(&models.User{ID: id}).Update("password_hash", hash).Error
}

// Delete removes the account id, with its tokens, sessions, passkeys and links (ON DELETE CASCADE).
func (r *Users) Delete(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Delete(&models.User{}, "id = ?", id).Error
}

func (r *Users) first(ctx context.Context, where string, args ...any) (*models.User, error) {
	var u models.User
	if err := conn(ctx, r.db).Where(where, args...).First(&u).Error; err != nil {
		return nil, translate(err)
	}
	return &u, nil
}

// The lockout rules (RG40): lockAfter failures within lockWindow lock password sign-in for lockFor.
const (
	lockAfter  = 5
	lockWindow = 15 * time.Minute
	lockFor    = 15 * time.Minute
)

// SignInLocks runs the queries on SIGN_IN_LOCKS. The identifier is the username, lowered by PostgreSQL itself so it
// always passes the table's CHECK (Go's and PostgreSQL's lower case differ on a few letters).
type SignInLocks struct{ db *gorm.DB }

// NewSignInLocks returns the SIGN_IN_LOCKS repository.
func NewSignInLocks(db *gorm.DB) *SignInLocks { return &SignInLocks{db: db} }

// Get gives the failures of username, or ErrNotFound when it has none.
func (r *SignInLocks) Get(ctx context.Context, username string) (*models.SignInLock, error) {
	var l models.SignInLock
	if err := conn(ctx, r.db).Where("identifier = lower(?)", username).First(&l).Error; err != nil {
		return nil, translate(err)
	}
	return &l, nil
}

// RecordFailure counts a failed sign-in of username at now, in one statement so concurrent failures all count.
// A window older than 15 minutes starts again at 1; the 5th failure of a window locks for 15 minutes.
func (r *SignInLocks) RecordFailure(ctx context.Context, username string, now time.Time) (*models.SignInLock, error) {
	var l models.SignInLock
	windowStart := now.Add(-lockWindow)
	err := conn(ctx, r.db).Raw(`
INSERT INTO sign_in_locks AS l (identifier, failed_count, window_started_at)
VALUES (lower(?), 1, ?)
ON CONFLICT (identifier) DO UPDATE SET
    failed_count      = CASE WHEN l.window_started_at <= ? THEN 1 ELSE l.failed_count + 1 END,
    window_started_at = CASE WHEN l.window_started_at <= ? THEN EXCLUDED.window_started_at ELSE l.window_started_at END,
    locked_until      = CASE WHEN l.window_started_at > ? AND l.failed_count + 1 >= ? THEN ? ELSE l.locked_until END
RETURNING *`, username, now, windowStart, windowStart, windowStart, lockAfter, now.Add(lockFor)).Scan(&l).Error
	if err != nil {
		return nil, err
	}
	return &l, nil
}

// Clear forgets the failures and the lock of username (RG41).
func (r *SignInLocks) Clear(ctx context.Context, username string) error {
	return conn(ctx, r.db).Where("identifier = lower(?)", username).Delete(&models.SignInLock{}).Error
}
