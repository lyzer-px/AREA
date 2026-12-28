package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// Subscriptions runs the queries on SUBSCRIPTIONS.
type Subscriptions struct{ db *gorm.DB }

// NewSubscriptions returns the SUBSCRIPTIONS repository.
func NewSubscriptions(db *gorm.DB) *Subscriptions { return &Subscriptions{db: db} }

// Create inserts s. A second subscription of the user to the service gives ErrDuplicate (RG14).
func (r *Subscriptions) Create(ctx context.Context, s *models.Subscription) error {
	return translate(conn(ctx, r.db).Create(s).Error)
}

// ByUserAndService finds the user's subscription to the service, or gives ErrNotFound.
func (r *Subscriptions) ByUserAndService(ctx context.Context, userID uuid.UUID, serviceID string) (*models.Subscription, error) {
	var s models.Subscription
	if err := conn(ctx, r.db).Where("user_id = ? AND service_id = ?", userID, serviceID).First(&s).Error; err != nil {
		return nil, translate(err)
	}
	return &s, nil
}

// ByUser lists the user's subscriptions, by service.
func (r *Subscriptions) ByUser(ctx context.Context, userID uuid.UUID) (map[string]models.Subscription, error) {
	var rows []models.Subscription
	if err := conn(ctx, r.db).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	subs := make(map[string]models.Subscription, len(rows))
	for _, s := range rows {
		subs[s.ServiceID] = s
	}
	return subs, nil
}

// Delete removes the subscription id.
func (r *Subscriptions) Delete(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Delete(&models.Subscription{}, "id = ?", id).Error
}
