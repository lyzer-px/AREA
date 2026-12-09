package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// AccountTokens runs the queries on ACCOUNT_TOKENS, the single-use email links.
type AccountTokens struct{ db *gorm.DB }

// NewAccountTokens returns the ACCOUNT_TOKENS repository.
func NewAccountTokens(db *gorm.DB) *AccountTokens { return &AccountTokens{db: db} }

// Create stores a new link of userID, by the SHA-256 of its token (RG9).
func (r *AccountTokens) Create(ctx context.Context, userID uuid.UUID, purpose string, hash []byte, expiresAt time.Time) error {
	t := models.AccountToken{ID: uuid.New(), UserID: userID, Purpose: purpose, TokenHash: hash, ExpiresAt: expiresAt}
	return translate(conn(ctx, r.db).Create(&t).Error)
}

// InvalidateFor ends the unused links of userID for purpose, when a newer one replaces them (3.7 Tokens).
func (r *AccountTokens) InvalidateFor(ctx context.Context, userID uuid.UUID, purpose string) error {
	return conn(ctx, r.db).Model(&models.AccountToken{}).
		Where("user_id = ? AND purpose = ? AND used_at IS NULL", userID, purpose).
		Update("used_at", time.Now()).Error
}
