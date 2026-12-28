package models

import (
	"time"

	"github.com/google/uuid"
)

// TriggerState is what an enabled workflow's trigger remembers between two events, a row of TRIGGER_STATES. It
// exists only while the workflow is enabled, and is dropped when its trigger changes (RG24).
type TriggerState struct {
	WorkflowID     uuid.UUID  `gorm:"type:uuid;primaryKey"`
	Cursor         *string    // for a time block, the anchor its due times count from, in RFC 3339
	NextCheckAt    *time.Time // for a time block, the next due time
	ExternalHookID *string
	UpdatedAt      time.Time
}

// ProcessedEvent is an event already handed to a workflow, a row of PROCESSED_EVENTS (RG25).
type ProcessedEvent struct {
	WorkflowID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventID     string    `gorm:"primaryKey"`
	ProcessedAt time.Time
}
