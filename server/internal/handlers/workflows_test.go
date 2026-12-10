package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// savedWorkflows records what reaches the use case.
type savedWorkflows struct{ created []graph.Graph }

func (s *savedWorkflows) Create(_ context.Context, userID uuid.UUID, g *graph.Graph) (*usecases.Workflow, error) {
	s.created = append(s.created, *g)
	return &usecases.Workflow{ID: uuid.New(), UserID: userID, Name: g.Name, Definition: *g, Status: models.WorkflowDraft,
		Missing: []graph.Issue{}, Errors: []graph.Issue{}}, nil
}
func (*savedWorkflows) Save(context.Context, uuid.UUID, uuid.UUID, *graph.Graph) (*usecases.Workflow, error) {
	return nil, nil
}
func (*savedWorkflows) Get(context.Context, uuid.UUID, uuid.UUID) (*usecases.Workflow, error) {
	return nil, nil
}
func (*savedWorkflows) List(context.Context, uuid.UUID) ([]usecases.Workflow, error) { return nil, nil }
func (*savedWorkflows) Delete(context.Context, uuid.UUID, uuid.UUID) error           { return nil }

func postWorkflow(t *testing.T, s *savedWorkflows, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler),
		SignIn: &tokenSignIn{}, Workflows: s})
	req := httptest.NewRequest(http.MethodPost, "/workflows", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Case 7: a document the server cannot read is refused, and never reaches the use case.
func TestCreateWorkflowUnreadable(t *testing.T) {
	const ok = `{"version":1,"name":"n","nodes":[{"id":"clock","type":"trigger","service":"timeblock","action":"every",` +
		`"fields":{"value":5,"unit":"minutes"}}],"connections":[]}`
	for name, body := range map[string]string{
		"not JSON":            `{"version":`,
		"type loop":           strings.Replace(ok, `"trigger"`, `"loop"`, 1),
		"version 2":           strings.Replace(ok, `"version":1`, `"version":2`, 1),
		"a number for text":   strings.Replace(ok, `"name":"n"`, `"name":5`, 1),
		"a dot in a node id":  strings.Replace(ok, `"id":"clock"`, `"id":"a.b"`, 1),
		"no name":             strings.Replace(ok, `"name":"n"`, `"name":""`, 1),
		"an unknown property": strings.Replace(ok, `"version":1`, `"version":1,"owner":"x"`, 1),
		"compare_to a number": `{"version":1,"name":"n","nodes":[{"id":"c","type":"condition","match":"all",` +
			`"tests":[{"value":"x","operator":"is","compare_to":5}]}],"connections":[]}`,
	} {
		s := &savedWorkflows{}
		rec := postWorkflow(t, s, body)
		var p struct{ Code string }
		_ = json.Unmarshal(rec.Body.Bytes(), &p)
		want, code := http.StatusUnprocessableEntity, "invalid_input"
		if name == "not JSON" { // as on every route
			want, code = http.StatusBadRequest, "malformed_request"
		}
		if rec.Code != want || p.Code != code {
			t.Errorf("%s: status %d, body %s", name, rec.Code, rec.Body)
		}
		if len(s.created) != 0 {
			t.Errorf("%s: reached the use case", name)
		}
	}

	s := &savedWorkflows{}
	rec := postWorkflow(t, s, ok)
	if rec.Code != http.StatusCreated || len(s.created) != 1 {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	if v := s.created[0].Nodes[0].Fields["value"]; v != int64(5) {
		t.Errorf("value = %#v, want int64 5", v)
	}
	var out struct{ Workflow map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Workflow["status"] != "draft" {
		t.Errorf("body %s", rec.Body)
	}
}
