package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// The values of WORKFLOWS.status (RG20).
const (
	WorkflowComplete = "complete"
	WorkflowDraft    = "draft"
	WorkflowInvalid  = "invalid"
)

// Workflow is one user's workflow, a row of WORKFLOWS (RG19). The JSON columns are kept as stored: the use cases
// read them as a graph.Graph and lists of graph.Issue (L3). Definition holds no credential.
type Workflow struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID
	Name       string
	Definition json.RawMessage `gorm:"type:jsonb"`
	Status     string          // set by the server at every save (RG20)
	Enabled    bool            // only when complete (RG21)
	Missing    json.RawMessage `gorm:"type:jsonb"` // [] when nothing is missing
	Errors     json.RawMessage `gorm:"type:jsonb"` // [] when there is no error
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
