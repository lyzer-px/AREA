package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// storedRuns holds one run; any other id is another user's.
type storedRuns struct {
	run   usecases.Run
	pages []int
}

func (s *storedRuns) List(_ context.Context, _, _ uuid.UUID, page int) ([]models.Run, int, error) {
	s.pages = append(s.pages, page)
	if page == 1 {
		return []models.Run{s.run.Run}, 2, nil
	}
	return []models.Run{}, 0, nil
}

func (s *storedRuns) Get(_ context.Context, _, id uuid.UUID) (*usecases.Run, error) {
	if id != s.run.ID {
		return nil, usecases.NotFound()
	}
	return &s.run, nil
}

func getRuns(t *testing.T, s *storedRuns, target string) *httptest.ResponseRecorder {
	t.Helper()
	h := NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler),
		SignIn: &tokenSignIn{}, Runs: s})
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("Authorization", "Bearer user-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func str(s string) *string { return &s }

func testRun() *storedRuns {
	at := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	id := uuid.New()
	return &storedRuns{run: usecases.Run{
		Run: models.Run{ID: id, WorkflowID: uuid.New(), WorkflowName: "Demo", TriggeredBy: "Every day",
			Outcome: models.RunFailed, StartedAt: at, FinishedAt: &at},
		Steps: []models.RunStep{
			{RunID: id, NodeID: "clock", NodeType: "trigger", ServiceID: str("timeblock"), Operation: str("every"),
				Outcome: "succeeded", StartedAt: &at, FinishedAt: &at},
			{RunID: id, Position: 1, NodeID: "c", NodeType: "condition", Outcome: "succeeded", Branch: str("then"),
				StartedAt: &at, FinishedAt: &at},
			{RunID: id, Position: 2, NodeID: "notify", NodeType: "reaction", ServiceID: str("discord"),
				Operation: str("send_message"), Outcome: "failed", Error: str("discord: refused"), StartedAt: &at, FinishedAt: &at},
			{RunID: id, Position: 3, NodeID: "again", NodeType: "reaction", ServiceID: str("discord"),
				Operation: str("send_message"), Outcome: "not_run"},
		},
	}}
}

// Case 13, the routes: one run with its steps as UC-W9 shows them; another user's is 404.
func TestGetRun(t *testing.T) {
	s := testRun()
	rec := getRuns(t, s, "/runs/"+s.run.ID.String())
	var body struct {
		Run struct {
			WorkflowName string `json:"workflow_name"`
			Steps        []map[string]any
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	want := []map[string]any{
		{"node": "clock", "service": "timeblock", "action": "every", "outcome": "succeeded"},
		{"node": "c", "type": "condition", "outcome": "succeeded", "branch": "then"},
		{"node": "notify", "service": "discord", "reaction": "send_message", "outcome": "failed", "error": "discord: refused"},
		{"node": "again", "service": "discord", "reaction": "send_message", "outcome": "not_run"},
	}
	for i, w := range want {
		got := body.Run.Steps[i]
		for k, v := range w {
			if got[k] != v {
				t.Errorf("step %d: %s = %v, want %v", i, k, got[k], v)
			}
		}
		if _, timed := got["started_at"]; timed == (w["outcome"] == "not_run") {
			t.Errorf("step %d: started_at %v", i, got["started_at"])
		}
		if len(got) != len(w)+2*btoi(w["outcome"] != "not_run") {
			t.Errorf("step %d has other keys: %v", i, got)
		}
	}

	if rec := getRuns(t, s, "/runs/not-a-uuid"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("not a uuid: %d", rec.Code)
	}
	if rec := getRuns(t, s, "/runs/"+uuid.NewString()); rec.Code != http.StatusNotFound {
		t.Errorf("another user's run: %d", rec.Code)
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// The history is paged: next_page, then null on the last page; page 0 is refused.
func TestListRuns(t *testing.T) {
	s := testRun()
	base := "/workflows/" + s.run.WorkflowID.String() + "/runs"
	for _, c := range []struct {
		query string
		next  any
	}{{"", 2.0}, {"?page=2", nil}} {
		rec := getRuns(t, s, base+c.query)
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusOK || err != nil {
			t.Fatalf("%q: status %d", c.query, rec.Code)
		}
		if body["next_page"] != c.next || body["runs"] == nil {
			t.Errorf("%q: %v", c.query, body)
		}
	}
	if rec := getRuns(t, s, base+"?page=0"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("page 0: %d", rec.Code)
	}
	if len(s.pages) != 2 || s.pages[0] != 1 {
		t.Errorf("pages asked: %v", s.pages)
	}
}
