package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Runs runs the queries on RUNS and RUN_STEPS, a run and its steps. Every read names the user: another user's run
// is not found.
type Runs struct{ db *gorm.DB }

// NewRuns returns the RUNS and RUN_STEPS repository.
func NewRuns(db *gorm.DB) *Runs { return &Runs{db: db} }

// Create inserts r, running.
func (r *Runs) Create(ctx context.Context, run *models.Run) error {
	return translate(conn(ctx, r.db).Create(run).Error)
}

// AddStep inserts s, once it has ended.
func (r *Runs) AddStep(ctx context.Context, s *models.RunStep) error {
	return translate(conn(ctx, r.db).Create(s).Error)
}

// Finish stores the outcome, stop reason and end of run.
func (r *Runs) Finish(ctx context.Context, run *models.Run) error {
	return conn(ctx, r.db).Model(run).Select("outcome", "stop_reason", "finished_at").Updates(run).Error
}

// FailRunning ends every run still running as failed, at now: a stop or a crash cut them off (3.5).
func (r *Runs) FailRunning(ctx context.Context, now time.Time) (int64, error) {
	res := conn(ctx, r.db).Model(&models.Run{}).Where("outcome = ?", models.RunRunning).
		Updates(map[string]any{"outcome": models.RunFailed, "finished_at": now})
	return res.RowsAffected, res.Error
}

// ByWorkflow lists the user's runs of the workflow, most recent first, from offset, at most limit.
func (r *Runs) ByWorkflow(ctx context.Context, userID, workflowID uuid.UUID, limit, offset int) ([]models.Run, error) {
	var runs []models.Run
	err := conn(ctx, r.db).Where("user_id = ? AND workflow_id = ?", userID, workflowID).
		Order("started_at DESC, id DESC").Limit(limit).Offset(offset).Find(&runs).Error
	return runs, err
}

// ByID finds the user's run id and its steps in order, or gives ErrNotFound.
func (r *Runs) ByID(ctx context.Context, userID, id uuid.UUID) (*models.Run, []models.RunStep, error) {
	var run models.Run
	if err := conn(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&run).Error; err != nil {
		return nil, nil, translate(err)
	}
	var steps []models.RunStep
	if err := conn(ctx, r.db).Where("run_id = ?", id).Order("position").Find(&steps).Error; err != nil {
		return nil, nil, err
	}
	return &run, steps, nil
}
