package integration

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// runServer is the connections server with jmk's Discord connected, the demo workflow saved, and the engine started.
type runServer struct {
	*connServer
	user     *models.User
	workflow uuid.UUID
}

func newRunServer(t *testing.T) *runServer {
	t.Helper()
	s := newConnServer(t, true)
	s.connect()
	saved := s.save(http.MethodPost, "/workflows", s.session, http.StatusCreated)
	if saved.Workflow.Status != models.WorkflowComplete {
		t.Fatalf("demo workflow is %s: %v", saved.Workflow.Status, saved.Workflow.Missing)
	}
	user, err := repositories.NewUsers(s.db).ByUsername(context.Background(), "jmk")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.engine.Start(context.Background(), engine.Workers); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.engine.Stop)
	return &runServer{connServer: s, user: user, workflow: uuid.MustParse(saved.Workflow.ID)}
}

// run submits the demo workflow, as it is stored now, for a Saturday or not, and waits for its end.
func (s *runServer) run(weekday string) models.Run {
	s.t.Helper()
	w, err := s.workflows.Get(context.Background(), s.user.ID, s.workflow)
	if err != nil {
		s.t.Fatal(err)
	}
	before := s.count(&models.Run{})
	s.engine.Submit(w, engine.Event{TriggeredBy: "Every day", Values: map[string]any{
		"time": "2026-12-12T09:00:00+01:00", "date": "2026-12-12", "weekday": weekday}})
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		var runs []models.Run
		s.db.Where("workflow_id = ? AND outcome <> ?", s.workflow, models.RunRunning).Order("started_at").Find(&runs)
		if int64(len(runs)) > before {
			return runs[len(runs)-1]
		}
	}
	s.t.Fatal("the run did not end")
	return models.Run{}
}

func (s *runServer) getJSON(target, session string, wantStatus int) map[string]any {
	s.t.Helper()
	rec := s.send(http.MethodGet, target, "area_session="+session)
	if rec.Code != wantStatus {
		s.t.Fatalf("GET %s: status %d, body %s", target, rec.Code, rec.Body)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return body
}

// The demo workflow runs end to end: two messages on a Saturday, every step recorded, as GET /runs/{id} shows.
func TestRunDemoWorkflow(t *testing.T) {
	s := newRunServer(t)
	run := s.run("saturday")
	if run.Outcome != models.RunSucceeded || run.WorkflowName != "Saturday ping" || run.EventID != nil {
		t.Fatalf("run = %+v", run)
	}
	if got := s.discord.sent(); len(got) != 2 || got[0] != "It is 2026-12-12T09:00:00+01:00" || got[1] != "Weekend!" {
		t.Errorf("messages = %q", got)
	}
	body := s.getJSON("/runs/"+run.ID.String(), s.session, http.StatusOK)
	steps := body["run"].(map[string]any)["steps"].([]any)
	var nodes []string
	for _, st := range steps {
		m := st.(map[string]any)
		nodes = append(nodes, m["node"].(string)+":"+m["outcome"].(string))
	}
	if strings.Join(nodes, " ") != "clock:succeeded ping:succeeded sat:succeeded weekend:succeeded" {
		t.Errorf("steps = %v", nodes)
	}
	if steps[2].(map[string]any)["branch"] != "then" {
		t.Errorf("condition = %v", steps[2])
	}

	monday := s.run("monday")
	_, byNode := s.steps(monday.ID)
	if monday.Outcome != models.RunSucceeded || byNode["weekend"].Outcome != models.StepNotRun || len(s.discord.sent()) != 3 {
		t.Errorf("monday: %s, weekend %s, %d messages", monday.Outcome, byNode["weekend"].Outcome, len(s.discord.sent()))
	}
	s.checkNoSecret(s.send(http.MethodGet, "/runs/"+run.ID.String(), "area_session="+s.session))
}

// sent is the texts posted so far.
func (f *fakeDiscord) sent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.messages...)
}

func (s *runServer) steps(runID uuid.UUID) ([]models.RunStep, map[string]models.RunStep) {
	var steps []models.RunStep
	s.db.Where("run_id = ?", runID).Order("position").Find(&steps)
	byNode := map[string]models.RunStep{}
	for _, st := range steps {
		byNode[st.NodeID] = st
	}
	return steps, byNode
}

// Case 11: renaming or deleting the workflow leaves its runs readable, with the old name (RG26). No published
// value and no token is stored (RG27).
func TestRunRecordsOutliveWorkflow(t *testing.T) {
	s := newRunServer(t)
	run := s.run("saturday")
	target := "/workflows/" + s.workflow.String()
	renamed := strings.Replace(demoWorkflow, `"Saturday ping"`, `"Renamed"`, 1)
	if rec := s.sendJSON(http.MethodPut, target, renamed, "area_session="+s.session); rec.Code != http.StatusOK {
		t.Fatalf("rename: %d", rec.Code)
	}
	if rec := s.send(http.MethodDelete, target, "area_session="+s.session); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d", rec.Code)
	}
	body := s.getJSON("/runs/"+run.ID.String(), s.session, http.StatusOK)
	if name := body["run"].(map[string]any)["workflow_name"]; name != "Saturday ping" {
		t.Errorf("workflow_name = %v", name)
	}
	if runs := s.getJSON(target+"/runs", s.session, http.StatusOK)["runs"].([]any); len(runs) != 1 {
		t.Errorf("history after delete: %v", runs)
	}

	var rows []string
	s.db.Raw(`SELECT row_to_json(r)::text FROM runs r UNION ALL SELECT row_to_json(s)::text FROM run_steps s`).Scan(&rows)
	all := strings.Join(rows, "\n")
	for _, secret := range []string{"2026-12-12", "saturday", "message-1", "It is", hookID, hookToken, accessToken} {
		if strings.Contains(all, secret) {
			t.Errorf("the run records hold %q", secret)
		}
	}
}

// Case 13: another user's run is 404 and their history is empty; the history is most recent first.
func TestRunHistory(t *testing.T) {
	s := newRunServer(t)
	first, second := s.run("monday"), s.run("saturday")
	runs := s.getJSON("/workflows/"+s.workflow.String()+"/runs", s.session, http.StatusOK)
	list := runs["runs"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["id"] != second.ID.String() || list[1].(map[string]any)["id"] != first.ID.String() ||
		runs["next_page"] != nil {
		t.Errorf("history = %v", runs)
	}
	other := s.signInOther()
	s.getJSON("/runs/"+first.ID.String(), other, http.StatusNotFound)
	if list := s.getJSON("/workflows/"+s.workflow.String()+"/runs", other, http.StatusOK)["runs"].([]any); len(list) != 0 {
		t.Errorf("another user's history: %v", list)
	}
}

// At start, runs a crash cut off end as failed. The table's checks hold.
func TestRunsAtStart(t *testing.T) {
	s := newConnServer(t, true)
	user, _ := repositories.NewUsers(s.db).ByUsername(context.Background(), "jmk")
	repo := repositories.NewRuns(s.db)
	cut := &models.Run{ID: uuid.New(), UserID: user.ID, WorkflowID: uuid.New(), WorkflowName: "w", TriggeredBy: "x",
		Outcome: models.RunRunning, StartedAt: time.Now()}
	if err := repo.Create(context.Background(), cut); err != nil {
		t.Fatal(err)
	}
	e := engine.New(s.registry, s.connections, repo, slog.New(slog.DiscardHandler))
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	e.Stop()
	var got models.Run
	s.db.First(&got, "id = ?", cut.ID)
	if got.Outcome != models.RunFailed || got.FinishedAt == nil {
		t.Errorf("cut run = %+v", got)
	}

	now := time.Now()
	bad := []any{
		&models.Run{ID: uuid.New(), UserID: user.ID, WorkflowID: uuid.New(), WorkflowName: "w", TriggeredBy: "x",
			Outcome: models.RunRunning, StartedAt: now, FinishedAt: &now},
		&models.Run{ID: uuid.New(), UserID: user.ID, WorkflowID: uuid.New(), WorkflowName: "w", TriggeredBy: "x",
			Outcome: "lost", StartedAt: now, FinishedAt: &now},
		&models.RunStep{ID: uuid.New(), RunID: cut.ID, Position: 0, NodeID: "n", NodeType: "loop", Outcome: "not_run"},
	}
	for _, row := range bad {
		if err := s.db.Create(row).Error; err == nil {
			t.Errorf("stored %+v", row)
		}
	}
	step := models.RunStep{ID: uuid.New(), RunID: cut.ID, Position: 0, NodeID: "n", NodeType: "trigger", Outcome: "not_run"}
	if err := repo.AddStep(context.Background(), &step); err != nil {
		t.Fatal(err)
	}
	step.ID = uuid.New()
	if err := repo.AddStep(context.Background(), &step); err == nil {
		t.Error("two steps at one position")
	}
}

// UC-W11: the demo workflow, switched off, runs by hand: 202 with the run's id, then the run is found and ended.
func TestRunByHand(t *testing.T) {
	s := newRunServer(t)
	rec := s.send(http.MethodPost, "/workflows/"+s.workflow.String()+"/run", "area_session="+s.session)
	var started struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &started); rec.Code != http.StatusAccepted || err != nil || started.RunID == "" {
		t.Fatalf("POST run: status %d, body %s", rec.Code, rec.Body)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		body := s.getJSON("/runs/"+started.RunID, s.session, http.StatusOK)
		run, _ := body["run"].(map[string]any)
		if run["outcome"] != models.RunRunning {
			if run["triggered_by"] != "Run by hand" || run["outcome"] != models.RunSucceeded {
				t.Errorf("run %v", run)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the run did not end")
		}
	}
	if n := s.count(&models.ProcessedEvent{}); n != 0 {
		t.Errorf("%d processed events: a run by hand claims none", n)
	}

	// Another user's workflow is not found.
	if rec := s.send(http.MethodPost, "/workflows/"+s.workflow.String()+"/run", "area_session="+s.signInOther()); rec.Code != http.StatusNotFound {
		t.Errorf("another user: status %d", rec.Code)
	}
}
