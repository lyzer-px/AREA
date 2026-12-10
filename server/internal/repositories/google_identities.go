package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// GoogleIdentities runs the queries on GOOGLE_IDENTITIES.
type GoogleIdentities struct{ db *gorm.DB }

// NewGoogleIdentities returns the GOOGLE_IDENTITIES repository.
func NewGoogleIdentities(db *gorm.DB) *GoogleIdentities { return &GoogleIdentities{db: db} }

// BySubject finds the identity of Google's subject, or gives ErrNotFound.
func (r *GoogleIdentities) BySubject(ctx context.Context, subject string) (*models.GoogleIdentity, error) {
	var g models.GoogleIdentity
	if err := conn(ctx, r.db).Where("subject = ?", subject).First(&g).Error; err != nil {
		return nil, translate(err)
	}
	return &g, nil
}

// Create links subject to userID. A subject already linked, or an account that has a Google identity, gives
// ErrDuplicate (RG6).
func (r *GoogleIdentities) Create(ctx context.Context, userID uuid.UUID, subject, email string, now time.Time) error {
	g := models.GoogleIdentity{ID: uuid.New(), UserID: userID, Subject: subject, Email: email, LinkedAt: now}
	return translate(conn(ctx, r.db).Create(&g).Error)
}
