package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Sessions runs the queries on SESSIONS.
type Sessions struct{ db *gorm.DB }

// NewSessions returns the SESSIONS repository.
func NewSessions(db *gorm.DB) *Sessions { return &Sessions{db: db} }

// Create opens a session of userID at createdAt, stored by the SHA-256 of its token (RG9). It ends 7 days later (RG10).
func (r *Sessions) Create(ctx context.Context, userID uuid.UUID, hash []byte, createdAt time.Time) (*models.Session, error) {
	s := models.Session{ID: uuid.New(), UserID: userID, TokenHash: hash, CreatedAt: createdAt, ExpiresAt: createdAt.Add(models.SessionTTL)}
	if err := conn(ctx, r.db).Create(&s).Error; err != nil {
		return nil, translate(err)
	}
	return &s, nil
}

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

// ByHash finds the link of purpose whose token has this SHA-256, used or not, or gives ErrNotFound.
func (r *AccountTokens) ByHash(ctx context.Context, purpose string, hash []byte) (*models.AccountToken, error) {
	var t models.AccountToken
	if err := conn(ctx, r.db).Where("purpose = ? AND token_hash = ?", purpose, hash).First(&t).Error; err != nil {
		return nil, translate(err)
	}
	return &t, nil
}

// MarkUsed sets used_at on the link id if it is still unused (RG13). It returns false when another request used it
// first: the row lock makes the second UPDATE wait, then find used_at set.
func (r *AccountTokens) MarkUsed(ctx context.Context, id uuid.UUID, now time.Time) (bool, error) {
	res := conn(ctx, r.db).Model(&models.AccountToken{}).Where("id = ? AND used_at IS NULL", id).Update("used_at", now)
	return res.RowsAffected == 1, res.Error
}
