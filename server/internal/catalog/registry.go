package catalog

import (
	"context"
	"fmt"
)

// Registry is the list of services, built once in cmd/serve.go. It is read-only once the server serves.
type Registry struct {
	services []Service
	byID     map[string]Service
}

// NewRegistry registers the services, in the order the catalogue lists them. A repeated service ID, or a
// repeated Action or REAction ID within a service, is an error: the server must not start.
func NewRegistry(services ...Service) (*Registry, error) {
	r := &Registry{byID: map[string]Service{}}
	for _, s := range services {
		if _, ok := r.byID[s.ID()]; ok {
			return nil, fmt.Errorf("catalog: service %q registered twice", s.ID())
		}
		ids := map[string]bool{}
		for _, a := range s.Actions() {
			if ids["a:"+a.ID] {
				return nil, fmt.Errorf("catalog: action %s.%s declared twice", s.ID(), a.ID)
			}
			ids["a:"+a.ID] = true
		}
		for _, re := range s.Reactions() {
			if ids["r:"+re.ID] {
				return nil, fmt.Errorf("catalog: reaction %s.%s declared twice", s.ID(), re.ID)
			}
			ids["r:"+re.ID] = true
		}
		r.services = append(r.services, s)
		r.byID[s.ID()] = s
	}
	return r, nil
}

// Services lists the services in registration order.
func (r *Registry) Services() []Service { return r.services }

// Service finds a service by its ID.
func (r *Registry) Service(id string) (Service, bool) {
	s, ok := r.byID[id]
	return s, ok
}

// Action finds an Action by its service and ID.
func (r *Registry) Action(service, id string) (ActionSpec, bool) {
	if s, ok := r.byID[service]; ok {
		for _, a := range s.Actions() {
			if a.ID == id {
				return a, true
			}
		}
	}
	return ActionSpec{}, false
}

// Reaction finds a REAction by its service and ID.
func (r *Registry) Reaction(service, id string) (ReactionSpec, bool) {
	if s, ok := r.byID[service]; ok {
		for _, re := range s.Reactions() {
			if re.ID == id {
				return re, true
			}
		}
	}
	return ReactionSpec{}, false
}

// StateStore adds the missing SERVICES rows.
type StateStore interface {
	InsertMissing(ctx context.Context, ids []string) error
}

// SyncStates adds an enabled SERVICES row for each service that has none. It never changes an existing row,
// so a service an admin disabled stays disabled (UC-M3).
func (r *Registry) SyncStates(ctx context.Context, store StateStore) error {
	ids := make([]string, len(r.services))
	for i, s := range r.services {
		ids[i] = s.ID()
	}
	return store.InsertMissing(ctx, ids)
}
