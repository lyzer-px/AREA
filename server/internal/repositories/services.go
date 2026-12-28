package repositories

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Services runs the queries on SERVICES.
type Services struct{ db *gorm.DB }

// NewServices returns the SERVICES repository.
func NewServices(db *gorm.DB) *Services { return &Services{db: db} }

// States gives the state of every service, by ID.
func (r *Services) States(ctx context.Context) (map[string]models.ServiceState, error) {
	var rows []models.ServiceState
	if err := conn(ctx, r.db).Find(&rows).Error; err != nil {
		return nil, err
	}
	states := make(map[string]models.ServiceState, len(rows))
	for _, s := range rows {
		states[s.ID] = s
	}
	return states, nil
}

// InsertMissing adds an enabled row for each ID that has none, and leaves the others as they are.
func (r *Services) InsertMissing(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	rows := make([]models.ServiceState, len(ids))
	for i, id := range ids {
		rows[i] = models.ServiceState{ID: id, Enabled: true}
	}
	return conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Select("id", "enabled").Create(&rows).Error
}
