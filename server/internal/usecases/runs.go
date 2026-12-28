package usecases

import (
	"context"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// RunsPerPage is the size of a page of run history (3.6, Conventions).
const RunsPerPage = 20

// RunReader reads RUNS and RUN_STEPS. Each query names the user: another user's run is not found.
type RunReader interface {
	ByWorkflow(ctx context.Context, userID, workflowID uuid.UUID, limit, offset int) ([]models.Run, error)
	ByID(ctx context.Context, userID, id uuid.UUID) (*models.Run, []models.RunStep, error)
}

// Run is a run record with its steps, in order.
type Run struct {
	models.Run
	Steps []models.RunStep
}

// Runs reads the user's run records (UC-W8, UC-W9). The engine writes them.
type Runs struct{ repo RunReader }

// NewRuns returns the run use cases.
func NewRuns(repo RunReader) *Runs { return &Runs{repo: repo} }

// List gives page (from 1) of the user's runs of the workflow, most recent first, and the next page, 0 on the
// last. It works after the workflow is deleted (RG26); another user's workflow has no runs.
func (u *Runs) List(ctx context.Context, userID, workflowID uuid.UUID, page int) ([]models.Run, int, error) {
	if page < 1 {
		return nil, 0, Invalid("invalid_input")
	}
	runs, err := u.repo.ByWorkflow(ctx, userID, workflowID, RunsPerPage+1, (page-1)*RunsPerPage)
	if err != nil {
		return nil, 0, err
	}
	if len(runs) > RunsPerPage {
		return runs[:RunsPerPage], page + 1, nil
	}
	return runs, 0, nil
}

// Get finds the user's run id with its steps.
func (u *Runs) Get(ctx context.Context, userID, id uuid.UUID) (*Run, error) {
	run, steps, err := u.repo.ByID(ctx, userID, id)
	if err != nil {
		return nil, notFound(err)
	}
	return &Run{Run: *run, Steps: steps}, nil
}
