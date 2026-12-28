package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// toggle posts to /workflows/{id}/<action> as jmk and checks the status.
func (s *runServer) toggle(action string, wantStatus int) map[string]any {
	s.t.Helper()
	rec := s.send(http.MethodPost, "/workflows/"+s.workflow.String()+"/"+action, "area_session="+s.session)
	if rec.Code != wantStatus {
		s.t.Fatalf("%s: status %d, body %s", action, rec.Code, rec.Body)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return body
}

// state is the workflow's TRIGGER_STATES row, or nil.
func (s *runServer) state() *models.TriggerState {
	var st []models.TriggerState
	s.db.Where("workflow_id = ?", s.workflow).Find(&st)
	if len(st) == 0 {
		return nil
	}
	return &st[0]
}

func (s *runServer) claims() int64 {
	var n int64
	s.db.Model(&models.ProcessedEvent{}).Where("workflow_id = ?", s.workflow).Count(&n)
	return n
}

// fireDue fires the clocks one second after the workflow's due time.
func (s *runServer) fireDue() {
	s.t.Helper()
	st := s.state()
	if st == nil {
		s.t.Fatal("not armed")
	}
	if err := s.triggers.FireClocks(context.Background(), st.NextCheckAt.Add(time.Second)); err != nil {
		s.t.Fatal(err)
	}
}

func (s *runServer) saveDemo(edit func(string) string, wantStatus string) {
	s.t.Helper()
	rec := s.sendJSON(http.MethodPut, "/workflows/"+s.workflow.String(), edit(demoWorkflow), "area_session="+s.session)
	var out savedWorkflow
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != http.StatusOK || out.Workflow.Status != wantStatus {
		s.t.Fatalf("save: %d, %s", rec.Code, rec.Body)
	}
}

// Cases 1 to 3: enabling a complete workflow arms it at its first due time after now; a draft, an invalid
// workflow, or a service an admin disabled is refused and nothing is armed.
func TestEnableWorkflow(t *testing.T) {
	s := newRunServer(t)
	s.saveDemo(func(d string) string { return strings.Replace(d, `"text": "It is {{ clock.time }}"`, `"text": ""`, 1) }, models.WorkflowDraft)
	p := s.toggle("enable", http.StatusUnprocessableEntity)
	if p["code"] != "workflow_not_complete" || !strings.Contains(fmtJSON(p["errors"]), "nodes[1].fields.text") {
		t.Errorf("draft: %v", p)
	}
	s.saveDemo(func(d string) string { return strings.Replace(d, "clock.time", "clock.titel", 1) }, models.WorkflowInvalid)
	if p := s.toggle("enable", http.StatusUnprocessableEntity); p["code"] != "workflow_not_complete" {
		t.Errorf("invalid: %v", p)
	}
	s.saveDemo(func(d string) string { return d }, models.WorkflowComplete)
	if err := s.db.Exec("UPDATE services SET enabled = false, disabled_reason = 'maintenance' WHERE id = 'discord'").Error; err != nil {
		t.Fatal(err)
	}
	if p := s.toggle("enable", http.StatusUnprocessableEntity); p["code"] != "service_disabled" {
		t.Errorf("discord disabled: %v", p)
	}
	if s.state() != nil {
		t.Fatal("armed after a refusal")
	}

	s.db.Exec("UPDATE services SET enabled = true, disabled_reason = NULL WHERE id = 'discord'")
	before := time.Now()
	if body := s.toggle("enable", http.StatusOK); body["workflow"].(map[string]any)["enabled"] != true {
		t.Errorf("enable: %v", body)
	}
	st := s.state()
	if st == nil || st.Cursor == nil || st.NextCheckAt.Before(before.Add(24*time.Hour-2*time.Second)) || st.NextCheckAt.After(time.Now().Add(24*time.Hour)) {
		t.Fatalf("state = %+v", st)
	}
	s.toggle("enable", http.StatusOK) // already on: unchanged
	if body := s.toggle("disable", http.StatusOK); body["workflow"].(map[string]any)["enabled"] != false || s.state() != nil {
		t.Errorf("disable: %v, state %v", body, s.state())
	}
}

func fmtJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Cases 4 and 5: the due time block starts one run through the engine, with Discord's messages; fired twice for
// the same due time, it runs once; the next due time moves on.
func TestTimeBlockFires(t *testing.T) {
	s := newRunServer(t)
	s.toggle("enable", http.StatusOK)
	due := *s.state().NextCheckAt
	s.fireDue()
	run := s.waitRun()
	if run.Outcome != models.RunSucceeded || !strings.HasPrefix(run.TriggeredBy, "Due at ") || len(s.discord.sent()) == 0 {
		t.Errorf("run %+v, messages %q", run, s.discord.sent())
	}
	if next := *s.state().NextCheckAt; !next.Equal(due.AddDate(0, 0, 1)) {
		t.Errorf("next %s, want %s", next, due.AddDate(0, 0, 1))
	}
	s.db.Model(&models.TriggerState{}).Where("workflow_id = ?", s.workflow).Update("next_check_at", due)
	s.fireDue()
	if s.claims() != 1 || s.count(&models.Run{}) != 1 {
		t.Errorf("fired twice: %d claims, %d runs", s.claims(), s.count(&models.Run{}))
	}
}

// waitRun waits for the workflow's only run to end.
func (s *runServer) waitRun() models.Run {
	s.t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		var runs []models.Run
		s.db.Where("workflow_id = ? AND outcome <> ?", s.workflow, models.RunRunning).Find(&runs)
		if len(runs) == 1 {
			return runs[0]
		}
	}
	s.t.Fatal("no run ended")
	return models.Run{}
}

// Case 8: saving an enabled workflow with a new interval arms it again; with an empty required field it becomes a
// draft, disabled and disarmed.
func TestSaveEnabledWorkflow(t *testing.T) {
	s := newRunServer(t)
	s.toggle("enable", http.StatusOK)
	first := *s.state().NextCheckAt
	s.saveDemo(func(d string) string { return strings.Replace(d, `"value": 1`, `"value": 5`, 1) }, models.WorkflowComplete)
	if next := *s.state().NextCheckAt; next.Sub(first) < 4*24*time.Hour-time.Minute {
		t.Errorf("not armed again: %s, then %s", first, next)
	}
	s.saveDemo(func(d string) string { return strings.Replace(d, `"text": "Weekend!"`, `"text": ""`, 1) }, models.WorkflowDraft)
	var w models.Workflow
	s.db.First(&w, "id = ?", s.workflow)
	if w.Enabled || s.state() != nil {
		t.Errorf("draft: enabled %v, state %v", w.Enabled, s.state())
	}
}

// Cases 9 to 11: an account disabled after enabling starts no run (RG22); disconnecting Discord disables and
// disarms; deleting the workflow drops its state and its processed events.
func TestTriggersStop(t *testing.T) {
	s := newRunServer(t)
	s.toggle("enable", http.StatusOK)
	s.db.Exec("UPDATE users SET state = 'disabled' WHERE id = ?", s.user.ID)
	s.fireDue()
	if s.claims() != 0 || s.state() == nil {
		t.Errorf("account disabled: %d claims, state %v", s.claims(), s.state())
	}
	s.db.Exec("UPDATE users SET state = 'active' WHERE id = ?", s.user.ID)

	s.fireDue()
	if s.claims() != 1 {
		t.Fatalf("%d claims", s.claims())
	}
	s.waitRun()
	if rec := s.send(http.MethodDelete, "/services/discord/connection", "area_session="+s.session); rec.Code != http.StatusOK {
		t.Fatalf("disconnect: %d", rec.Code)
	}
	if s.state() != nil {
		t.Error("still armed after disconnecting")
	}
	if rec := s.send(http.MethodDelete, "/workflows/"+s.workflow.String(), "area_session="+s.session); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d", rec.Code)
	}
	if s.claims() != 0 || s.state() != nil {
		t.Errorf("after delete: %d claims, state %v", s.claims(), s.state())
	}
}
