package models

import (
	"time"

	"github.com/google/uuid"
)

// The values of SUBSCRIPTIONS.status.
const (
	SubscriptionActive  = "active"
	SubscriptionRevoked = "revoked"
)

// Subscription is a user's connection to a service, a row of SUBSCRIPTIONS (RG14). The tokens are sealed with
// auth.Cipher, bound to the row and the column (RG15): never send one to a client (L6).
type Subscription struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID              uuid.UUID
	ServiceID           string
	ExternalAccountID   string // the account's id at the service (RG17)
	ExternalAccountName string // shown to the user
	Status              string
	AccessToken         []byte // sealed: for Discord, the webhook
	RefreshToken        []byte // sealed, nil when the service gives none
	TokenExpiresAt      *time.Time
	Scopes              string // as the service granted them, space-separated
	WatchID             *string
	WatchExpiresAt      *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}
