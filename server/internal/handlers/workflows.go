package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Workflows is what the workflow routes need from usecases.Workflows.
type Workflows interface {
	Create(ctx context.Context, userID uuid.UUID, g *graph.Graph) (*usecases.Workflow, error)
	Save(ctx context.Context, userID, id uuid.UUID, g *graph.Graph) (*usecases.Workflow, error)
	Get(ctx context.Context, userID, id uuid.UUID) (*usecases.Workflow, error)
	List(ctx context.Context, userID uuid.UUID) ([]usecases.Workflow, error)
	Enable(ctx context.Context, userID, id uuid.UUID) (*usecases.Workflow, error)
	Disable(ctx context.Context, userID, id uuid.UUID) (*usecases.Workflow, error)
	Run(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

// WorkflowView is a saved workflow and its status. Exported: Huma leaves unexported embedded structs out of the schema.
type WorkflowView struct {
	ID        uuid.UUID     `json:"id"`
	Name      string        `json:"name"`
	Status    string        `json:"status" enum:"complete,draft,invalid" doc:"Set by the server at every save (RG20)"`
	Enabled   bool          `json:"enabled"`
	Missing   []graph.Issue `json:"missing" doc:"What makes it a draft: empty required fields, services not connected"`
	Errors    []graph.Issue `json:"errors" doc:"What makes it invalid: broken rules, unknown keys, bad key paths"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type workflowDetail struct {
	WorkflowView
	Definition graph.Graph `json:"definition" doc:"The document, as saved"`
}

type workflowSummary struct {
	ID      uuid.UUID     `json:"id"`
	Name    string        `json:"name"`
	Trigger string        `json:"trigger" doc:"service.action of the trigger, such as timeblock.every; empty when there is none"`
	Status  string        `json:"status" enum:"complete,draft,invalid"`
	Enabled bool          `json:"enabled"`
	Missing []graph.Issue `json:"missing" doc:"What makes it a draft, so a client can say why it cannot be switched on"`
	Notices []notice      `json:"notices" doc:"The workflow's open notices, such as a service to reconnect"`
}

type notice struct {
	Kind    string `json:"kind" example:"reconnect"`
	Service string `json:"service,omitempty"`
}

type workflowInput struct {
	Body graph.Graph
}

type workflowIDInput struct {
	ID string `path:"id" format:"uuid"`
}

type saveWorkflowInput struct {
	ID   string `path:"id" format:"uuid"`
	Body graph.Graph
}

type workflowOutput struct {
	Body struct {
		Workflow WorkflowView `json:"workflow"`
	}
}

type workflowDetailOutput struct {
	Body struct {
		Workflow workflowDetail `json:"workflow"`
	}
}

type runStartedOutput struct {
	Body struct {
		RunID uuid.UUID `json:"run_id" doc:"The run's id, for GET /runs/{id}; it may still be queued"`
	}
}

type workflowListOutput struct {
	Body struct {
		Workflows []workflowSummary `json:"workflows"`
	}
}

// workflowID reads the path's id. The schema checks its format first; anything else is not a workflow.
func workflowID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return id, usecases.NotFound()
	}
	return id, nil
}

func viewOf(w *usecases.Workflow) WorkflowView {
	return WorkflowView{ID: w.ID, Name: w.Name, Status: w.Status, Enabled: w.Enabled, Missing: w.Missing,
		Errors: w.Errors, UpdatedAt: w.UpdatedAt}
}

// registerWorkflows adds creating, reading, listing, saving and deleting a workflow (UC-W1, W3 to W5, W7).
func registerWorkflows(api huma.API, deps Deps) {
	saved := func(ctx context.Context, w *usecases.Workflow, err error) (*workflowOutput, error) {
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &workflowOutput{}
		out.Body.Workflow = viewOf(w)
		return out, nil
	}
	const checked = "Every problem is reported at once; only a document the server cannot read is refused " +
		"(422 `invalid_input`), anything else is stored with its status: `invalid` when something is wrong, " +
		"otherwise `draft` when something is missing, otherwise `complete` (UC-W3)."

	huma.Register(api, huma.Operation{
		OperationID:   "create-workflow",
		Method:        http.MethodPost,
		Path:          "/workflows",
		Summary:       "Create a workflow",
		Description:   "Stores the document of UC-W1 as a new workflow, disabled. " + checked,
		Tags:          []string{"Workflows"},
		Security:      SignedIn,
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *workflowInput) (*workflowOutput, error) {
		w, err := deps.Workflows.Create(ctx, middleware.User(ctx).ID, &in.Body)
		return saved(ctx, w, err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-workflows",
		Method:      http.MethodGet,
		Path:        "/workflows",
		Summary:     "List the workflows",
		Description: "The user's workflows, oldest first (UC-W5).",
		Tags:        []string{"Workflows"},
		Security:    SignedIn,
	}, func(ctx context.Context, _ *struct{}) (*workflowListOutput, error) {
		ws, err := deps.Workflows.List(ctx, middleware.User(ctx).ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &workflowListOutput{}
		out.Body.Workflows = make([]workflowSummary, 0, len(ws))
		for _, w := range ws {
			s := workflowSummary{ID: w.ID, Name: w.Name, Status: w.Status, Enabled: w.Enabled, Missing: w.Missing, Notices: []notice{}}
			if t := w.Definition.Trigger(); t != nil {
				s.Trigger = t.Service + "." + t.Action
			}
			out.Body.Workflows = append(out.Body.Workflows, s)
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-workflow",
		Method:      http.MethodGet,
		Path:        "/workflows/{id}",
		Summary:     "Get a workflow",
		Description: "One of the user's workflows, with its document (UC-W4). Another user's is not found.",
		Tags:        []string{"Workflows"},
		Security:    SignedIn,
		Errors:      []int{http.StatusNotFound},
	}, func(ctx context.Context, in *workflowIDInput) (*workflowDetailOutput, error) {
		id, err := workflowID(in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		w, err := deps.Workflows.Get(ctx, middleware.User(ctx).ID, id)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &workflowDetailOutput{}
		out.Body.Workflow = workflowDetail{WorkflowView: viewOf(w), Definition: w.Definition}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "save-workflow",
		Method:      http.MethodPut,
		Path:        "/workflows/{id}",
		Summary:     "Save a workflow",
		Description: "Replaces the whole document. A workflow that is no longer complete is switched off (RG21). " + checked,
		Tags:        []string{"Workflows"},
		Security:    SignedIn,
		Errors:      []int{http.StatusNotFound},
	}, func(ctx context.Context, in *saveWorkflowInput) (*workflowOutput, error) {
		id, err := workflowID(in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		w, err := deps.Workflows.Save(ctx, middleware.User(ctx).ID, id, &in.Body)
		return saved(ctx, w, err)
	})

	for _, op := range []struct {
		id, path, summary, description string
		do                             func(context.Context, uuid.UUID, uuid.UUID) (*usecases.Workflow, error)
	}{
		{"enable-workflow", "/workflows/{id}/enable", "Enable a workflow",
			"Switches the workflow on: its trigger watches from now (UC-W6). Refused unless it is `complete` " +
				"(422 `workflow_not_complete`, the missing items and errors in `errors`) and its services are usable " +
				"(422 `service_disabled`, `service_revoked`). An enabled workflow is answered unchanged.",
			func(ctx context.Context, u, id uuid.UUID) (*usecases.Workflow, error) {
				return deps.Workflows.Enable(ctx, u, id)
			}},
		{"disable-workflow", "/workflows/{id}/disable", "Disable a workflow",
			"Switches the workflow off: its trigger stops watching; a run in progress finishes (UC-W6). " +
				"A disabled workflow is answered unchanged.",
			func(ctx context.Context, u, id uuid.UUID) (*usecases.Workflow, error) {
				return deps.Workflows.Disable(ctx, u, id)
			}},
	} {
		huma.Register(api, huma.Operation{
			OperationID: op.id,
			Method:      http.MethodPost,
			Path:        op.path,
			Summary:     op.summary,
			Description: op.description,
			Tags:        []string{"Workflows"},
			Security:    SignedIn,
			Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
		}, func(ctx context.Context, in *workflowIDInput) (*workflowOutput, error) {
			id, err := workflowID(in.ID)
			if err != nil {
				return nil, middleware.ToHTTPError(ctx, err)
			}
			w, err := op.do(ctx, middleware.User(ctx).ID, id)
			return saved(ctx, w, err)
		})
	}

	huma.Register(api, huma.Operation{
		OperationID: "run-workflow",
		Method:      http.MethodPost,
		Path:        "/workflows/{id}/run",
		Summary:     "Run a workflow now",
		Description: "Starts a run of the workflow by hand, on or off, with what its trigger publishes at this moment " +
			"(UC-W11). It answers at once, with the run's id. Refused unless it is `complete` (422 `workflow_not_complete`) " +
			"and its services are usable (422 `service_disabled`, `service_revoked`), and while a run of it is queued " +
			"or running (409 `run_in_progress`).",
		Tags:          []string{"Workflows"},
		Security:      SignedIn,
		DefaultStatus: http.StatusAccepted,
		Errors:        []int{http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *workflowIDInput) (*runStartedOutput, error) {
		id, err := workflowID(in.ID)
		if err == nil {
			id, err = deps.Workflows.Run(ctx, middleware.User(ctx).ID, id)
		}
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &runStartedOutput{}
		out.Body.RunID = id
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-workflow",
		Method:        http.MethodDelete,
		Path:          "/workflows/{id}",
		Summary:       "Delete a workflow",
		Description:   "Deletes one of the user's workflows (UC-W7). Its run records stay (RG26).",
		Tags:          []string{"Workflows"},
		Security:      SignedIn,
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, func(ctx context.Context, in *workflowIDInput) (*struct{}, error) {
		id, err := workflowID(in.ID)
		if err == nil {
			err = deps.Workflows.Delete(ctx, middleware.User(ctx).ID, id)
		}
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return nil, nil
	})
}
