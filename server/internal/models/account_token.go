package models

import (
	"time"

	"github.com/google/uuid"
)

// The values of ACCOUNT_TOKENS.purpose.
const (
	PurposeConfirmEmail  = "confirm_email"
	PurposeResetPassword = "reset_password"
)

// AccountToken is a single-use email link, a row of ACCOUNT_TOKENS. Only the token's SHA-256 is stored (RG9).
type AccountToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid"`
	Purpose   string
	TokenHash []byte
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time // set when used, or when a newer link replaces it (RG13)
}
