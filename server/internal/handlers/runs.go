package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Runs is what the run routes need from usecases.Runs.
type Runs interface {
	List(ctx context.Context, userID, workflowID uuid.UUID, page int) ([]models.Run, int, error)
	Get(ctx context.Context, userID, id uuid.UUID) (*usecases.Run, error)
}

type runSummary struct {
	ID          uuid.UUID `json:"id"`
	StartedAt   time.Time `json:"started_at"`
	TriggeredBy string    `json:"triggered_by" example:"Every day"`
	Outcome     string    `json:"outcome" enum:"running,succeeded,partial,failed,stopped"`
}

type runView struct {
	ID           uuid.UUID     `json:"id"`
	WorkflowID   uuid.UUID     `json:"workflow_id"`
	WorkflowName string        `json:"workflow_name" doc:"The workflow's name when it ran (RG26)"`
	TriggeredBy  string        `json:"triggered_by"`
	Outcome      string        `json:"outcome" enum:"running,succeeded,partial,failed,stopped"`
	StopReason   string        `json:"stop_reason,omitempty" doc:"When stopped, such as access_revoked"`
	StartedAt    time.Time     `json:"started_at"`
	FinishedAt   *time.Time    `json:"finished_at,omitempty" doc:"Absent while running"`
	Steps        []runStepView `json:"steps" doc:"Every node, in the order it ended; the nodes that did not run last"`
}

type runStepView struct {
	Node       string     `json:"node"`
	Type       string     `json:"type,omitempty" enum:"condition" doc:"Only for a condition"`
	Service    string     `json:"service,omitempty"`
	Action     string     `json:"action,omitempty" doc:"The trigger's Action"`
	Reaction   string     `json:"reaction,omitempty"`
	Outcome    string     `json:"outcome" enum:"succeeded,failed,not_run"`
	Branch     string     `json:"branch,omitempty" enum:"then,else" doc:"The branch a condition followed"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Error      string     `json:"error,omitempty"`
}

type runListInput struct {
	ID   string `path:"id" format:"uuid"`
	Page int    `query:"page" minimum:"1" default:"1"`
}

type runListOutput struct {
	Body struct {
		Runs     []runSummary `json:"runs"`
		NextPage *int         `json:"next_page" doc:"null on the last page"`
	}
}

type runIDInput struct {
	ID string `path:"id" format:"uuid"`
}

type runOutput struct {
	Body struct {
		Run runView `json:"run"`
	}
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func stepView(s *models.RunStep) runStepView {
	v := runStepView{Node: s.NodeID, Service: text(s.ServiceID), Outcome: s.Outcome, Branch: text(s.Branch),
		StartedAt: s.StartedAt, FinishedAt: s.FinishedAt, Error: text(s.Error)}
	switch s.NodeType {
	case graph.TypeTrigger:
		v.Action = text(s.Operation)
	case graph.TypeReaction:
		v.Reaction = text(s.Operation)
	default:
		v.Type = s.NodeType
	}
	return v
}

// registerRuns adds the run history of a workflow and one run (UC-W8, UC-W9).
func registerRuns(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "list-runs",
		Method:      http.MethodGet,
		Path:        "/workflows/{id}/runs",
		Summary:     "List a workflow's runs",
		Description: "The workflow's runs, most recent first, 20 a page (UC-W8). It works after the workflow is " +
			"deleted (RG26); another user's workflow has no runs.",
		Tags:     []string{"Runs"},
		Security: SignedIn,
	}, func(ctx context.Context, in *runListInput) (*runListOutput, error) {
		id, err := workflowID(in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		runs, next, err := deps.Runs.List(ctx, middleware.User(ctx).ID, id, in.Page)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &runListOutput{}
		out.Body.Runs = make([]runSummary, 0, len(runs))
		for _, r := range runs {
			out.Body.Runs = append(out.Body.Runs, runSummary{ID: r.ID, StartedAt: r.StartedAt, TriggeredBy: r.TriggeredBy, Outcome: r.Outcome})
		}
		if next > 0 {
			out.Body.NextPage = &next
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-run",
		Method:      http.MethodGet,
		Path:        "/runs/{id}",
		Summary:     "Get a run",
		Description: "One run with its steps: each node's outcome, times and error, never the data it published " +
			"(UC-W9, RG27). Another user's run is not found.",
		Tags:     []string{"Runs"},
		Security: SignedIn,
		Errors:   []int{http.StatusNotFound},
	}, func(ctx context.Context, in *runIDInput) (*runOutput, error) {
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, usecases.NotFound())
		}
		r, err := deps.Runs.Get(ctx, middleware.User(ctx).ID, id)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		v := runView{ID: r.ID, WorkflowID: r.WorkflowID, WorkflowName: r.WorkflowName, TriggeredBy: r.TriggeredBy,
			Outcome: r.Outcome, StopReason: text(r.StopReason), StartedAt: r.StartedAt, FinishedAt: r.FinishedAt,
			Steps: make([]runStepView, 0, len(r.Steps))}
		for i := range r.Steps {
			v.Steps = append(v.Steps, stepView(&r.Steps[i]))
		}
		out := &runOutput{}
		out.Body.Run = v
		return out, nil
	})
}
