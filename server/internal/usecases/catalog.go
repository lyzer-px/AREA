package usecases

import (
	"context"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
)

// ServiceStates reads SERVICES.
type ServiceStates interface {
	States(ctx context.Context) (map[string]models.ServiceState, error)
}

// UserSubscriptions lists a user's SUBSCRIPTIONS.
type UserSubscriptions interface {
	ByUser(ctx context.Context, userID uuid.UUID) (map[string]models.Subscription, error)
}

// Catalog answers the catalogue (UC-S1): the services of the registry, each with whether it is enabled and the
// user's connection to it.
type Catalog struct {
	registry *catalog.Registry
	states   ServiceStates
	subs     UserSubscriptions
}

// NewCatalog returns the catalogue use case.
func NewCatalog(registry *catalog.Registry, states ServiceStates, subs UserSubscriptions) *Catalog {
	return &Catalog{registry: registry, states: states, subs: subs}
}

// The connection of a user to a service, as the catalogue shows it.
const (
	ConnectionNone    = "none"
	ConnectionActive  = models.SubscriptionActive
	ConnectionRevoked = models.SubscriptionRevoked
)

// ServiceView is a service as the catalogue shows it to one user.
type ServiceView struct {
	catalog.Service
	Enabled     bool
	Connection  string // ConnectionNone, ConnectionActive or ConnectionRevoked
	AccountName string // the account at the service, empty when not connected
}

// List gives every service, in the registry's order.
func (c *Catalog) List(ctx context.Context, userID uuid.UUID) ([]ServiceView, error) {
	states, subs, err := c.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	views := make([]ServiceView, 0, len(c.registry.Services()))
	for _, s := range c.registry.Services() {
		views = append(views, view(s, states, subs))
	}
	return views, nil
}

// Get gives one service, or NotFound.
func (c *Catalog) Get(ctx context.Context, userID uuid.UUID, id string) (*ServiceView, error) {
	s, ok := c.registry.Service(id)
	if !ok {
		return nil, NotFound()
	}
	states, subs, err := c.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	v := view(s, states, subs)
	return &v, nil
}

func (c *Catalog) load(ctx context.Context, userID uuid.UUID) (map[string]models.ServiceState, map[string]models.Subscription, error) {
	states, err := c.states.States(ctx)
	if err != nil {
		return nil, nil, err
	}
	subs, err := c.subs.ByUser(ctx, userID)
	return states, subs, err
}

// view is enabled when no admin disabled the service and, for a service with an account, its client ID and
// secret are set. A service with no row yet counts as disabled: SyncStates adds the rows before the server serves.
func view(s catalog.Service, states map[string]models.ServiceState, subs map[string]models.Subscription) ServiceView {
	state, ok := states[s.ID()]
	enabled := ok && state.Enabled
	if o := s.OAuth(); o != nil && !o.Configured() {
		enabled = false
	}
	v := ServiceView{Service: s, Enabled: enabled, Connection: ConnectionNone}
	if sub, ok := subs[s.ID()]; ok {
		v.Connection, v.AccountName = sub.Status, sub.ExternalAccountName
	}
	return v
}
