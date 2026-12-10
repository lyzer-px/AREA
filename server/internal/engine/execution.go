package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// reactionTimeout is the time each REAction's Run has (3.5). A variable for the tests.
var reactionTimeout = 30 * time.Second

// The step errors the engine writes itself. They name no value and no credential.
const (
	errStopped = "the server stopped"
	errPanic   = "the service failed unexpectedly"
)

// Execution is one run of a workflow: it walks the graph from the trigger and records each step as it ends.
type Execution struct {
	e        *Engine
	workflow *usecases.Workflow
	graph    *graph.Graph
	event    Event
	runID    uuid.UUID
	run      *models.Run
	tokens   map[string]string         // by service
	values   map[string]catalog.Values // by node id; in memory only (RG27)
	recorded map[string]bool           // nodes with a step
	next     int                       // the next step's position
	partial  bool                      // a continue_on_failure step failed
}

func (e *Engine) newExecution(j job) *Execution {
	return &Execution{e: e, workflow: j.workflow, graph: &j.workflow.Definition, event: j.event, runID: j.runID,
		tokens: map[string]string{}, values: map[string]catalog.Values{}, recorded: map[string]bool{}}
}

// Execute runs the workflow and records the run. Cancelling ctx cuts the run, which still records its end: the
// writes use a context that is never cancelled.
func (x *Execution) Execute(ctx context.Context) {
	rec := context.WithoutCancel(ctx)
	x.run = &models.Run{ID: x.runID, UserID: x.workflow.UserID, WorkflowID: x.workflow.ID,
		WorkflowName: x.workflow.Name, TriggeredBy: x.event.TriggeredBy, Outcome: models.RunRunning,
		StartedAt: x.e.now()}
	if x.event.ID != "" {
		x.run.EventID = &x.event.ID
	}
	if err := x.e.runs.Create(rec, x.run); err != nil {
		x.e.log.Error("recording a run failed", "workflow_id", x.workflow.ID, "err", err)
		return
	}
	outcome, stopReason := x.walk(ctx)
	for _, n := range x.graph.Nodes {
		if !x.recorded[n.ID] {
			x.record(rec, &n, models.StepNotRun, nil, "", time.Time{})
		}
	}
	now := x.e.now()
	x.run.Outcome, x.run.FinishedAt = outcome, &now
	if stopReason != "" {
		x.run.StopReason = &stopReason
	}
	if err := x.e.runs.Finish(rec, x.run); err != nil {
		x.e.log.Error("recording a run's end failed", "run_id", x.run.ID, "err", err)
	}
}

// walk follows the connections from the trigger and gives the run's outcome. The steps it does not reach are
// recorded as not_run by Execute.
func (x *Execution) walk(ctx context.Context) (outcome, stopReason string) {
	rec := context.WithoutCancel(ctx)
	trigger := x.graph.Trigger()
	if node, msg, revoked := x.readTokens(ctx); revoked {
		x.record(rec, trigger, models.StepSucceeded, nil, "", x.run.StartedAt)
		return models.RunStopped, models.StopAccessRevoked
	} else if node != nil {
		if node != trigger {
			x.record(rec, trigger, models.StepSucceeded, nil, "", x.run.StartedAt)
		}
		x.record(rec, node, models.StepFailed, nil, msg, x.run.StartedAt)
		return models.RunFailed, ""
	}
	x.values[trigger.ID] = x.event.Values
	x.record(rec, trigger, models.StepSucceeded, nil, "", x.run.StartedAt)

	for node := x.graph.Next(trigger.ID, ""); node != nil; {
		if ctx.Err() != nil {
			return models.RunFailed, ""
		}
		switch node.Type {
		case graph.TypeCondition:
			started := x.e.now()
			branch := x.evaluate(node)
			x.record(rec, node, models.StepSucceeded, &branch, "", started)
			node = x.graph.Next(node.ID, branch)
		default:
			if !x.react(ctx, node) {
				if !node.ContinueOnFailure || ctx.Err() != nil {
					return models.RunFailed, ""
				}
				x.partial = true
			}
			node = x.graph.Next(node.ID, "")
		}
	}
	if x.partial {
		return models.RunPartial, ""
	}
	return models.RunSucceeded, ""
}

// readTokens reads the credential of each service the workflow uses, before any reaction. On a revoked
// subscription it says so; on another error it gives the first node of that service and the step's error.
func (x *Execution) readTokens(ctx context.Context) (node *graph.Node, msg string, revoked bool) {
	for i := range x.graph.Nodes {
		n := &x.graph.Nodes[i]
		if n.Service == "" {
			continue
		}
		if _, done := x.tokens[n.Service]; done {
			continue
		}
		tok, err := x.e.tokens.Token(ctx, x.workflow.UserID, n.Service)
		var ue *usecases.Error
		switch {
		case err == nil:
			x.tokens[n.Service] = tok
		case errors.As(err, &ue) && ue.Code == "service_revoked":
			return nil, "", true
		case errors.As(err, &ue) && ue.Kind == usecases.KindNotFound:
			return n, x.serviceName(n.Service) + " is not connected", false
		default:
			x.e.log.Error("reading a service's access failed", "run_id", x.run.ID, "service", n.Service, "err", err)
			return n, "the access to " + x.serviceName(n.Service) + " could not be read", false
		}
	}
	return nil, "", false
}

func (x *Execution) serviceName(id string) string {
	if s, ok := x.e.registry.Service(id); ok {
		return s.Name()
	}
	return id
}

// react resolves the node's fields and runs its REAction. It records the step and says whether it succeeded.
func (x *Execution) react(ctx context.Context, n *graph.Node) bool {
	rec := context.WithoutCancel(ctx)
	started := x.e.now()
	spec, ok := x.e.registry.Reaction(n.Service, n.Reaction)
	if !ok {
		x.record(rec, n, models.StepFailed, nil, "this REAction is no longer offered", started)
		return false
	}
	in, err := x.resolveFields(n, spec.Fields)
	var out catalog.Values
	if err == nil {
		out, err = x.call(ctx, n, spec.Run, in)
	}
	if err != nil {
		x.record(rec, n, models.StepFailed, nil, x.stepError(ctx, err, n.Service), started)
		return false
	}
	x.values[n.ID] = out
	x.record(rec, n, models.StepSucceeded, nil, "", started)
	return true
}

// call runs a REAction with its deadline. A panic fails the step and leaves the worker running.
func (x *Execution) call(ctx context.Context, n *graph.Node, run catalog.ReactionFunc, in catalog.Values) (out catalog.Values, err error) {
	ctx, cancel := context.WithTimeout(ctx, reactionTimeout)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			// The panic's value is not logged: it may hold the fields or the credential.
			x.e.log.Error("a REAction panicked", "run_id", x.run.ID, "node", n.ID, "service", n.Service, "reaction", n.Reaction)
			out, err = nil, errors.New(errPanic)
		}
	}()
	return run(ctx, x.tokens[n.Service], in)
}

// stepError is the error a failed step shows: never the credential.
func (x *Execution) stepError(ctx context.Context, err error, service string) string {
	switch {
	case ctx.Err() != nil:
		return errStopped
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Sprintf("%s did not answer within %s", x.serviceName(service), reactionTimeout)
	}
	msg := err.Error()
	if tok := x.tokens[service]; tok != "" {
		msg = strings.ReplaceAll(msg, tok, "[hidden]")
	}
	return msg
}

// record writes n's step, at the next position.
func (x *Execution) record(ctx context.Context, n *graph.Node, outcome string, branch *string, msg string, started time.Time) {
	s := &models.RunStep{ID: uuid.New(), RunID: x.run.ID, Position: x.next, NodeID: n.ID, NodeType: n.Type,
		Outcome: outcome, Branch: branch}
	x.next++
	x.recorded[n.ID] = true
	if n.Type != graph.TypeCondition {
		s.ServiceID, s.Operation = &n.Service, &n.Reaction
		if n.Type == graph.TypeTrigger {
			s.Operation = &n.Action
		}
	}
	if msg != "" {
		s.Error = &msg
	}
	if outcome != models.StepNotRun {
		end := x.e.now()
		s.StartedAt, s.FinishedAt = &started, &end
	}
	if err := x.e.runs.AddStep(ctx, s); err != nil {
		x.e.log.Error("recording a step failed", "run_id", x.run.ID, "node", n.ID, "err", err)
	}
}
