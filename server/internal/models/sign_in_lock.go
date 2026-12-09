package models

import "time"

// SignInLock counts the failed password sign-ins of one username, a row of SIGN_IN_LOCKS (RG40).
type SignInLock struct {
	Identifier      string `gorm:"primaryKey"` // the username in lower case, whether an account has it or not
	FailedCount     int
	WindowStartedAt time.Time  // the first failure of the current 15 minutes
	LockedUntil     *time.Time // set at the 5th failure of a window
}
