package models

import (
	"time"

	"github.com/google/uuid"
)

// GoogleIdentity links a Google account to an AREA account, a row of GOOGLE_IDENTITIES (RG6).
type GoogleIdentity struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID   uuid.UUID // unique: one Google identity per account
	Subject  string    // Google's stable id of the account, unique
	Email    string    // the Google email when linked, for information
	LinkedAt time.Time
}
