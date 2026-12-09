package repositories

import (
	"context"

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

func (r *Users) first(ctx context.Context, where string, args ...any) (*models.User, error) {
	var u models.User
	if err := conn(ctx, r.db).Where(where, args...).First(&u).Error; err != nil {
		return nil, translate(err)
	}
	return &u, nil
}
