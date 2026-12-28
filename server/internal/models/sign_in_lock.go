package models

import "time"

// SignInLock counts the failed password sign-ins of one account, a row of SIGN_IN_LOCKS (RG40).
type SignInLock struct {
	Identifier      string `gorm:"primaryKey"` // the account's username in lower case, or the login typed when no account has it
	FailedCount     int
	WindowStartedAt time.Time  // the first failure of the current 15 minutes
	LockedUntil     *time.Time // set at the 5th failure of a window
}
