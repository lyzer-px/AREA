package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Triggers runs the queries on TRIGGER_STATES and PROCESSED_EVENTS.
type Triggers struct{ db *gorm.DB }

// NewTriggers returns the TRIGGER_STATES and PROCESSED_EVENTS repository.
func NewTriggers(db *gorm.DB) *Triggers { return &Triggers{db: db} }

// Save inserts s, or replaces the workflow's state.
func (r *Triggers) Save(ctx context.Context, s *models.TriggerState) error {
	return conn(ctx, r.db).Clauses(clause.OnConflict{UpdateAll: true}).Create(s).Error
}

// Delete drops the workflow's state, if any.
func (r *Triggers) Delete(ctx context.Context, workflowID uuid.UUID) error {
	return conn(ctx, r.db).Delete(&models.TriggerState{}, "workflow_id = ?", workflowID).Error
}

// Due lists the states whose next check has passed, oldest first, at most limit.
func (r *Triggers) Due(ctx context.Context, now time.Time, limit int) ([]models.TriggerState, error) {
	var states []models.TriggerState
	err := conn(ctx, r.db).Where("next_check_at <= ?", now).Order("next_check_at, workflow_id").Limit(limit).Find(&states).Error
	return states, err
}

// SetNext stores the workflow's next check.
func (r *Triggers) SetNext(ctx context.Context, workflowID uuid.UUID, next, now time.Time) error {
	return conn(ctx, r.db).Model(&models.TriggerState{}).Where("workflow_id = ?", workflowID).
		Updates(map[string]any{"next_check_at": next, "updated_at": now}).Error
}

// Claim records that the event started the workflow. It says false when it already had (RG25): two claims at the
// same moment cannot both win.
func (r *Triggers) Claim(ctx context.Context, workflowID uuid.UUID, eventID string, now time.Time) (bool, error) {
	res := conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.ProcessedEvent{WorkflowID: workflowID, EventID: eventID, ProcessedAt: now})
	return res.RowsAffected == 1, res.Error
}
