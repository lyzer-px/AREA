package usecases

import (
	"context"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
)

// ServiceStates reads SERVICES.
type ServiceStates interface {
	States(ctx context.Context) (map[string]models.ServiceState, error)
}

// Catalog answers the catalogue (UC-S1): the services of the registry, each with whether it is enabled.
type Catalog struct {
	registry *catalog.Registry
	states   ServiceStates
}

// NewCatalog returns the catalogue use case.
func NewCatalog(registry *catalog.Registry, states ServiceStates) *Catalog {
	return &Catalog{registry: registry, states: states}
}

// ServiceView is a service as the catalogue shows it.
type ServiceView struct {
	catalog.Service
	Enabled bool
}

// List gives every service, in the registry's order.
func (c *Catalog) List(ctx context.Context) ([]ServiceView, error) {
	states, err := c.states.States(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]ServiceView, 0, len(c.registry.Services()))
	for _, s := range c.registry.Services() {
		views = append(views, view(s, states))
	}
	return views, nil
}

// Get gives one service, or NotFound.
func (c *Catalog) Get(ctx context.Context, id string) (*ServiceView, error) {
	s, ok := c.registry.Service(id)
	if !ok {
		return nil, NotFound()
	}
	states, err := c.states.States(ctx)
	if err != nil {
		return nil, err
	}
	v := view(s, states)
	return &v, nil
}

// view is enabled when no admin disabled the service and, for a service with an account, its client ID and
// secret are set. A service with no row yet counts as disabled: SyncStates adds the rows before the server serves.
func view(s catalog.Service, states map[string]models.ServiceState) ServiceView {
	state, ok := states[s.ID()]
	enabled := ok && state.Enabled
	if o := s.OAuth(); o != nil && !o.Configured() {
		enabled = false
	}
	return ServiceView{Service: s, Enabled: enabled}
}
