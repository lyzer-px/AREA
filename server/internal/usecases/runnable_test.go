package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
)

type fakeUser struct{ state string }

func (f fakeUser) ByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	return &models.User{ID: id, State: f.state}, nil
}

type fakeFinder struct{ w *models.Workflow }

func (f fakeFinder) Find(context.Context, uuid.UUID) (*models.Workflow, error) { return f.w, nil }

// Case 9 and UC-W6 2b: a workflow may run only when enabled, complete, its services enabled and connected with
// an active subscription, and its owner's account active (RG22).
func TestRunnable(t *testing.T) {
	reg, err := catalog.NewRegistry(timeblock.New(), discord.New("id", "secret", discord.BaseURL))
	if err != nil {
		t.Fatal(err)
	}
	g := graph.Graph{Version: 1, Name: "w", Nodes: []graph.Node{
		{ID: "clock", Type: graph.TypeTrigger, Service: "timeblock", Action: "every"},
		{ID: "ping", Type: graph.TypeReaction, Service: "discord", Reaction: "send_message"},
	}}
	def, _ := json.Marshal(g)
	on := fakeStates{"timeblock": {ID: "timeblock", Enabled: true}, "discord": {ID: "discord", Enabled: true}}
	active := fakeSubs{"discord": {ServiceID: "discord", Status: models.SubscriptionActive}}
	for _, c := range []struct {
		name     string
		states   fakeStates
		subs     fakeSubs
		user     string
		enabled  bool
		status   string
		wantCode string // Usable's refusal
		want     bool   // Workflow's answer
	}{
		{"runs", on, active, models.StateActive, true, models.WorkflowComplete, "", true},
		{"discord disabled by an admin", fakeStates{"timeblock": on["timeblock"], "discord": {ID: "discord"}}, active, models.StateActive, true, models.WorkflowComplete, "service_disabled", false},
		{"subscription revoked", on, fakeSubs{"discord": {Status: models.SubscriptionRevoked}}, models.StateActive, true, models.WorkflowComplete, "service_revoked", false},
		{"not connected", on, fakeSubs{}, models.StateActive, true, models.WorkflowComplete, "workflow_not_complete", false},
		{"account disabled", on, active, models.StateDisabled, true, models.WorkflowComplete, "", false},
		{"workflow disabled", on, active, models.StateActive, false, models.WorkflowComplete, "", false},
		{"workflow a draft", on, active, models.StateActive, true, models.WorkflowDraft, "", false},
	} {
		m := &models.Workflow{ID: uuid.New(), UserID: uuid.New(), Definition: def, Status: c.status, Enabled: c.enabled,
			Missing: json.RawMessage("[]"), Errors: json.RawMessage("[]")}
		r := NewRunnable(reg, c.states, c.subs, fakeUser{c.user}, fakeFinder{m})
		var refused *Error
		if err := r.Usable(context.Background(), m.UserID, &g); c.wantCode == "" && err != nil ||
			c.wantCode != "" && (!errors.As(err, &refused) || refused.Code != c.wantCode || refused.Fields[0].Location != "services.discord") {
			t.Errorf("%s: Usable = %v", c.name, err)
		}
		if w, ok, err := r.Workflow(context.Background(), m.ID); err != nil || ok != c.want || w == nil {
			t.Errorf("%s: Workflow = %v, %v", c.name, ok, err)
		}
	}
}
