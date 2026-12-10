package models

import (
	"time"

	"github.com/google/uuid"
)

// The values of RUNS.outcome (UC-X2).
const (
	RunRunning   = "running"
	RunSucceeded = "succeeded"
	RunPartial   = "partial"
	RunFailed    = "failed"
	RunStopped   = "stopped"
)

// StopAccessRevoked is the RUNS.stop_reason of a run stopped by a revoked subscription (UC-X4).
const StopAccessRevoked = "access_revoked"

// The values of RUN_STEPS.outcome.
const (
	StepSucceeded = "succeeded"
	StepFailed    = "failed"
	StepNotRun    = "not_run"
)

// Run is one run of a workflow, a row of RUNS. It is a snapshot: WorkflowID and WorkflowName are copies, so it
// stays readable after the workflow changes or is deleted (RG26). It holds no published value (RG27).
type Run struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID       uuid.UUID
	WorkflowID   uuid.UUID
	WorkflowName string
	TriggeredBy  string
	EventID      *string // nil for a time block
	Outcome      string
	StopReason   *string // set only when stopped
	StartedAt    time.Time
	FinishedAt   *time.Time // nil while running
}

// RunStep is one node's outcome in a run, a row of RUN_STEPS, written once when it ends.
type RunStep struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	RunID      uuid.UUID
	Position   int // from 0, the trigger
	NodeID     string
	NodeType   string
	ServiceID  *string // nil for a condition
	Operation  *string // the Action or REAction id, nil for a condition
	Outcome    string
	Branch     *string // then or else, for a condition
	Error      *string // without secrets, set only when failed
	StartedAt  *time.Time
	FinishedAt *time.Time
}
