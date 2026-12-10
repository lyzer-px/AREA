package repositories

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Workflows runs the queries on WORKFLOWS. Every query names the user: another user's workflow is not found (RG19).
type Workflows struct{ db *gorm.DB }

// NewWorkflows returns the WORKFLOWS repository.
func NewWorkflows(db *gorm.DB) *Workflows { return &Workflows{db: db} }

// Create inserts w.
func (r *Workflows) Create(ctx context.Context, w *models.Workflow) error {
	return translate(conn(ctx, r.db).Create(w).Error)
}

// Update stores every column of w a save changes, or gives ErrNotFound.
func (r *Workflows) Update(ctx context.Context, w *models.Workflow) error {
	res := conn(ctx, r.db).Model(w).Where("user_id = ?", w.UserID).
		Select("name", "definition", "status", "enabled", "missing", "errors", "updated_at").Updates(w)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ByID finds the user's workflow id, or gives ErrNotFound.
func (r *Workflows) ByID(ctx context.Context, userID, id uuid.UUID) (*models.Workflow, error) {
	var w models.Workflow
	if err := conn(ctx, r.db).Where("id = ? AND user_id = ?", id, userID).First(&w).Error; err != nil {
		return nil, translate(err)
	}
	return &w, nil
}

// Find finds the workflow id, whoever owns it, or gives ErrNotFound. For triggers only: a request always names
// the user (ByID).
func (r *Workflows) Find(ctx context.Context, id uuid.UUID) (*models.Workflow, error) {
	var w models.Workflow
	if err := conn(ctx, r.db).Where("id = ?", id).First(&w).Error; err != nil {
		return nil, translate(err)
	}
	return &w, nil
}

// SetEnabled switches the user's workflow id on or off, or gives ErrNotFound.
func (r *Workflows) SetEnabled(ctx context.Context, userID, id uuid.UUID, enabled bool, now time.Time) error {
	res := conn(ctx, r.db).Model(&models.Workflow{}).Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]any{"enabled": enabled, "updated_at": now})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ByUser lists the user's workflows, oldest first.
func (r *Workflows) ByUser(ctx context.Context, userID uuid.UUID) ([]models.Workflow, error) {
	var ws []models.Workflow
	err := conn(ctx, r.db).Where("user_id = ?", userID).Order("created_at, id").Find(&ws).Error
	return ws, err
}

// UsingService lists the user's workflows with a node of the service.
func (r *Workflows) UsingService(ctx context.Context, userID uuid.UUID, serviceID string) ([]models.Workflow, error) {
	match, err := json.Marshal([]map[string]string{{"service": serviceID}})
	if err != nil {
		return nil, err
	}
	var ws []models.Workflow
	err = conn(ctx, r.db).Where("user_id = ? AND definition->'nodes' @> ?::jsonb", userID, string(match)).
		Order("created_at, id").Find(&ws).Error
	return ws, err
}

// Delete removes the user's workflow id, or gives ErrNotFound.
func (r *Workflows) Delete(ctx context.Context, userID, id uuid.UUID) error {
	res := conn(ctx, r.db).Delete(&models.Workflow{}, "id = ? AND user_id = ?", id, userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
