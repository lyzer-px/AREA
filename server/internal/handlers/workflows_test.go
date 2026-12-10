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

// savedWorkflows records what reaches the use case. Enable and Disable answer toggled, or err.
type savedWorkflows struct {
	created []graph.Graph
	listed  []usecases.Workflow
	runID   uuid.UUID
	err     error
}

func (s *savedWorkflows) Enable(_ context.Context, userID, id uuid.UUID) (*usecases.Workflow, error) {
	return s.toggled(userID, id, true)
}
func (s *savedWorkflows) Disable(_ context.Context, userID, id uuid.UUID) (*usecases.Workflow, error) {
	return s.toggled(userID, id, false)
}
func (s *savedWorkflows) toggled(userID, id uuid.UUID, enabled bool) (*usecases.Workflow, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &usecases.Workflow{ID: id, UserID: userID, Name: "w", Status: models.WorkflowComplete, Enabled: enabled,
		Missing: []graph.Issue{}, Errors: []graph.Issue{}}, nil
}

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
func (s *savedWorkflows) List(context.Context, uuid.UUID) ([]usecases.Workflow, error) {
	return s.listed, nil
}
func (*savedWorkflows) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s *savedWorkflows) Run(context.Context, uuid.UUID, uuid.UUID) (uuid.UUID, error) {
	if s.err != nil {
		return uuid.Nil, s.err
	}
	return s.runID, nil
}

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

func sendWorkflow(t *testing.T, s *savedWorkflows, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	h := NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler),
		SignIn: &tokenSignIn{}, Workflows: s})
	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("Authorization", "Bearer user-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Enable and disable answer the workflow; a refusal keeps its code and fields; another user's is 404.
func TestEnableDisable(t *testing.T) {
	id := uuid.NewString()
	for _, c := range []struct {
		path    string
		enabled bool
	}{{"/enable", true}, {"/disable", false}} {
		rec := sendWorkflow(t, &savedWorkflows{}, http.MethodPost, "/workflows/"+id+c.path)
		var body struct{ Workflow struct{ Enabled bool } }
		if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusOK || err != nil || body.Workflow.Enabled != c.enabled {
			t.Errorf("%s: status %d, body %s", c.path, rec.Code, rec.Body)
		}
	}
	refused := usecases.Invalid("workflow_not_complete", usecases.FieldError{Location: "nodes[1].fields.text", Message: "required"})
	rec := sendWorkflow(t, &savedWorkflows{err: refused}, http.MethodPost, "/workflows/"+id+"/enable")
	var p struct {
		Code   string
		Errors []struct{ Location, Message string }
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != http.StatusUnprocessableEntity || p.Code != "workflow_not_complete" || len(p.Errors) != 1 ||
		p.Errors[0].Location != "nodes[1].fields.text" {
		t.Errorf("not complete: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := sendWorkflow(t, &savedWorkflows{err: usecases.NotFound()}, http.MethodPost, "/workflows/"+id+"/disable"); rec.Code != http.StatusNotFound {
		t.Errorf("another user's: %d", rec.Code)
	}
}

// The list says what a draft misses, so a client can say why it cannot be switched on (AREA-312).
func TestListWorkflowsMissing(t *testing.T) {
	s := &savedWorkflows{listed: []usecases.Workflow{{ID: uuid.New(), Name: "w", Status: models.WorkflowDraft,
		Missing: []graph.Issue{{Service: "discord", Reason: "not connected"}}, Errors: []graph.Issue{}}}}
	rec := sendWorkflow(t, s, http.MethodGet, "/workflows")
	var body struct {
		Workflows []struct{ Missing []graph.Issue }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusOK || err != nil || len(body.Workflows) != 1 ||
		len(body.Workflows[0].Missing) != 1 || body.Workflows[0].Missing[0].Service != "discord" {
		t.Errorf("status %d, body %s", rec.Code, rec.Body)
	}
}

// UC-W11: a run by hand answers 202 with the run's id; its refusals keep their status and code.
func TestRunWorkflow(t *testing.T) {
	runID := uuid.New()
	rec := sendWorkflow(t, &savedWorkflows{runID: runID}, http.MethodPost, "/workflows/"+uuid.NewString()+"/run")
	var body struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusAccepted || err != nil || body.RunID != runID.String() {
		t.Errorf("status %d, body %s", rec.Code, rec.Body)
	}
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{usecases.Conflict("run_in_progress"), http.StatusConflict, "run_in_progress"},
		{usecases.Invalid("workflow_not_complete"), http.StatusUnprocessableEntity, "workflow_not_complete"},
		{usecases.NotFound(), http.StatusNotFound, "not_found"},
	} {
		rec := sendWorkflow(t, &savedWorkflows{err: c.err}, http.MethodPost, "/workflows/"+uuid.NewString()+"/run")
		var p struct{ Code string }
		if _ = json.Unmarshal(rec.Body.Bytes(), &p); rec.Code != c.status || p.Code != c.code {
			t.Errorf("%s: status %d, body %s", c.code, rec.Code, rec.Body)
		}
	}
}
