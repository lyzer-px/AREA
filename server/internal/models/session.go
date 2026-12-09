package models

import (
	"time"

	"github.com/google/uuid"
)

// SessionTTL is how long a session lasts from sign-in, never extended (RG10, ADR 0018). The table checks it.
const SessionTTL = 7 * 24 * time.Hour

// Session is one signed-in device, a row of SESSIONS. Only the token's SHA-256 is stored (RG9).
type Session struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid"`
	TokenHash []byte
	CreatedAt time.Time
	ExpiresAt time.Time
}
