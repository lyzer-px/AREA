package catalog

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

type fakeService struct {
	id        string
	actions   []ActionSpec
	reactions []ReactionSpec
}

func (f fakeService) ID() string                { return f.id }
func (fakeService) Name() string                { return "Fake" }
func (fakeService) Description() string         { return "A fake service" }
func (fakeService) OAuth() *OAuthSettings       { return nil }
func (f fakeService) Actions() []ActionSpec     { return f.actions }
func (f fakeService) Reactions() []ReactionSpec { return f.reactions }

type fakeStore struct{ ids []string }

func (f *fakeStore) InsertMissing(_ context.Context, ids []string) error {
	f.ids = ids
	return nil
}

func TestNewRegistryRefusesDuplicates(t *testing.T) {
	tests := []struct {
		name     string
		services []Service
		want     string
	}{
		{"service twice", []Service{fakeService{id: "a"}, fakeService{id: "a"}}, `service "a" registered twice`},
		{"action twice", []Service{fakeService{id: "a", actions: []ActionSpec{{ID: "x"}, {ID: "x"}}}}, "action a.x declared twice"},
		{"reaction twice", []Service{fakeService{id: "a", reactions: []ReactionSpec{{ID: "x"}, {ID: "x"}}}}, "reaction a.x declared twice"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewRegistry(tc.services...); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRegistryFinds(t *testing.T) {
	r, err := NewRegistry(
		fakeService{id: "a", actions: []ActionSpec{{ID: "x"}}, reactions: []ReactionSpec{{ID: "x"}}}, // an Action and a REAction may share an ID
		fakeService{id: "b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Service("b"); !ok {
		t.Error("service b not found")
	}
	if _, ok := r.Action("a", "x"); !ok {
		t.Error("action a.x not found")
	}
	if _, ok := r.Reaction("b", "x"); ok {
		t.Error("reaction b.x found")
	}
	store := &fakeStore{}
	if err := r.SyncStates(context.Background(), store); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(store.ids, []string{"a", "b"}) {
		t.Errorf("SyncStates inserted %v, want [a b]", store.ids)
	}
}
