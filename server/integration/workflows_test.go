package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/lyzer-px/AREA/server/internal/models"
)

// demoWorkflow is the MVP workflow, as a client sends it.
const demoWorkflow = `{
  "version": 1,
  "name": "Saturday ping",
  "nodes": [
    {"id": "clock", "type": "trigger", "service": "timeblock", "action": "every",
     "fields": {"value": 1, "unit": "days", "time_zone": "Europe/Paris"}},
    {"id": "ping", "type": "reaction", "service": "discord", "reaction": "send_message",
     "fields": {"text": "It is {{ clock.time }}"}},
    {"id": "sat", "type": "condition", "match": "all",
     "tests": [{"value": "{{ clock.weekday }}", "operator": "is", "compare_to": "saturday"}]},
    {"id": "weekend", "type": "reaction", "service": "discord", "reaction": "send_message",
     "fields": {"text": "Weekend!"}}
  ],
  "connections": [
    {"from": "clock", "to": "ping"},
    {"from": "ping", "to": "sat"},
    {"from": "sat", "output": "then", "to": "weekend"}
  ]
}`

type savedWorkflowFields struct {
	ID      string
	Status  string
	Enabled bool
	Missing []map[string]string
	Errors  []map[string]string
}

type savedWorkflow struct{ Workflow savedWorkflowFields }

// save sends the demo workflow with method to target, as the user of session, and reads the answer.
func (s *connServer) save(method, target, session string, wantStatus int) savedWorkflow {
	s.t.Helper()
	rec := s.sendJSON(method, target, demoWorkflow, "area_session="+session)
	if rec.Code != wantStatus {
		s.t.Fatalf("%s %s: status %d, body %s", method, target, rec.Code, rec.Body)
	}
	var out savedWorkflow
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func TestWorkflows(t *testing.T) {
	s := newConnServer(t, true)

	// Case 1: a draft missing Discord, then complete once Discord is connected.
	w := s.save(http.MethodPost, "/workflows", s.session, http.StatusCreated).Workflow
	if w.Status != "draft" || len(w.Missing) != 1 || w.Missing[0]["service"] != "discord" || w.Enabled {
		t.Fatalf("created %+v", w)
	}
	var drafts struct{ Workflows []savedWorkflowFields }
	if rec := s.send(http.MethodGet, "/workflows", "area_session="+s.session); json.Unmarshal(rec.Body.Bytes(), &drafts) != nil ||
		len(drafts.Workflows) != 1 || len(drafts.Workflows[0].Missing) != 1 || drafts.Workflows[0].Missing[0]["service"] != "discord" {
		t.Fatalf("list of drafts: %s", rec.Body)
	}
	s.connect()
	if w = s.save(http.MethodPut, "/workflows/"+w.ID, s.session, http.StatusOK).Workflow; w.Status != "complete" || len(w.Missing) != 0 {
		t.Fatalf("saved %+v", w)
	}
	rec := s.send(http.MethodGet, "/workflows/"+w.ID, "area_session="+s.session)
	var got struct {
		Workflow struct {
			Status     string
			Definition struct{ Nodes []map[string]any }
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Workflow.Status != "complete" ||
		len(got.Workflow.Definition.Nodes) != 4 {
		t.Fatalf("GET: status %d, body %s", rec.Code, rec.Body)
	}

	// Case 9: another user sees none of it.
	other := s.signInOther()
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		rec := s.sendJSON(method, "/workflows/"+w.ID, demoWorkflow, "area_session="+other)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s by another user: status %d", method, rec.Code)
		}
		s.checkCode(rec, "not_found")
	}
	s.save(http.MethodPost, "/workflows", other, http.StatusCreated)
	rec = s.send(http.MethodGet, "/workflows", "area_session="+s.session)
	var list struct{ Workflows []map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Workflows) != 1 ||
		list.Workflows[0]["id"] != w.ID || list.Workflows[0]["trigger"] != "timeblock.every" {
		t.Fatalf("list: %s", rec.Body)
	}

	// Deleted, then gone.
	if rec := s.send(http.MethodDelete, "/workflows/"+w.ID, "area_session="+s.session); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE: status %d", rec.Code)
	}
	if rec := s.send(http.MethodGet, "/workflows/"+w.ID, "area_session="+s.session); rec.Code != http.StatusNotFound {
		t.Errorf("GET after DELETE: status %d", rec.Code)
	}
}

// Case 10: disconnecting Discord switches off the user's workflows that use it, now drafts; another user's stay.
func TestDisconnectDisablesWorkflows(t *testing.T) {
	s := newConnServer(t, true)
	s.connect()
	mine := s.save(http.MethodPost, "/workflows", s.session, http.StatusCreated).Workflow
	if mine.Status != "complete" {
		t.Fatalf("created %+v", mine)
	}
	// Enabling is AREA-309: switched on here directly.
	if err := s.db.Model(&models.Workflow{}).Where("id = ?", mine.ID).Update("enabled", true).Error; err != nil {
		t.Fatal(err)
	}
	other := s.signInOther()
	theirs := s.save(http.MethodPost, "/workflows", other, http.StatusCreated).Workflow
	var before models.Workflow
	s.db.First(&before, "id = ?", theirs.ID)

	rec := s.send(http.MethodDelete, "/services/discord/connection", "area_session="+s.session)
	var out struct {
		DisabledWorkflows []map[string]string `json:"disabled_workflows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out.DisabledWorkflows) != 1 ||
		out.DisabledWorkflows[0]["id"] != mine.ID || out.DisabledWorkflows[0]["name"] != "Saturday ping" {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	var after models.Workflow
	s.db.First(&after, "id = ?", mine.ID)
	var missing []map[string]string
	_ = json.Unmarshal(after.Missing, &missing)
	if after.Enabled || after.Status != models.WorkflowDraft || len(missing) != 1 || missing[0]["service"] != "discord" {
		t.Errorf("mine after: %+v", after)
	}
	var theirsAfter models.Workflow
	s.db.First(&theirsAfter, "id = ?", theirs.ID)
	if !theirsAfter.UpdatedAt.Equal(before.UpdatedAt) || theirsAfter.Status != before.Status {
		t.Errorf("theirs changed: %+v", theirsAfter)
	}
}
