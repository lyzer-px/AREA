// Package models maps the tables of the MLD, one struct per table. The migrations are the reference.
package models

import (
	"time"

	"github.com/google/uuid"
)

// The values of USERS.role, USERS.state and USERS.language (CHECK constraints of the migration).
const (
	RoleUser  = "user"
	RoleAdmin = "admin"

	StateActive   = "active"
	StateDisabled = "disabled"
	StateBanned   = "banned"

	LanguageEN = "en"
	LanguageFR = "fr"
)

// User is one account, a row of USERS. Never sent to a client (L6).
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Username     string    // shown as typed, unique in lower case (RG1)
	Email        string    // stored trimmed, unique in lower case (RG2)
	PasswordHash *string   // Argon2id PHC string; nil for a Google-only account
	Role         string
	State        string
	ConfirmedAt  *time.Time // nil until the email is confirmed (RG4)
	Language     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
