package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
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

// Execution is one run of a workflow: it walks the graph from the trigger, its branches side by side, and records
// each step as it ends.
type Execution struct {
	e        *Engine
	workflow *usecases.Workflow
	graph    *graph.Graph
	event    Event
	runID    uuid.UUID
	run      *models.Run

	mu       sync.Mutex                // guards the fields below, which the branches share
	values   map[string]catalog.Values // by node id; in memory only (RG27)
	recorded map[string]bool           // nodes with a step
	next     int                       // the next step's position
	partial  bool                      // a continue_on_failure step failed
	failed   bool                      // a branch stopped before its end

	place   sync.Mutex // guards the fields below
	active  int        // branches at work
	waiting int        // branches in a REAction that waits
	away    bool       // the run gave its place to another one
}

func (e *Engine) newExecution(j job) *Execution {
	return &Execution{e: e, workflow: j.workflow, graph: &j.workflow.Definition, event: j.event, runID: j.runID,
		values: map[string]catalog.Values{}, recorded: map[string]bool{}, active: 1}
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

	x.follow(ctx, x.graph.Next(trigger.ID, ""))
	switch {
	case x.failed:
		return models.RunFailed, ""
	case x.partial:
		return models.RunPartial, ""
	}
	return models.RunSucceeded, ""
}

// follow runs nodes and all that comes after them, and returns once every branch ended. A chain stays in one
// goroutine; where it splits, each branch gets its own. A failure stops its branch only.
func (x *Execution) follow(ctx context.Context, nodes []*graph.Node) {
	for len(nodes) == 1 {
		nodes = x.step(ctx, nodes[0])
	}
	x.count(len(nodes)-1, 0) // the branch ends, or splits
	var wg sync.WaitGroup
	for _, n := range nodes {
		wg.Go(func() { x.follow(ctx, x.step(ctx, n)) })
	}
	wg.Wait()
}

// step runs one node and gives the nodes that come next: none at the end of the branch, or when it stops there.
func (x *Execution) step(ctx context.Context, n *graph.Node) []*graph.Node {
	if ctx.Err() != nil {
		x.mark(&x.failed)
		return nil
	}
	if n.Type == graph.TypeCondition {
		started := x.e.now()
		branch := x.evaluate(n)
		x.record(context.WithoutCancel(ctx), n, models.StepSucceeded, &branch, "", started)
		return x.graph.Next(n.ID, branch)
	}
	if !x.react(ctx, n) {
		if !n.ContinueOnFailure || ctx.Err() != nil {
			x.mark(&x.failed)
			return nil
		}
		x.mark(&x.partial)
	}
	return x.graph.Next(n.ID, "")
}

func (x *Execution) mark(flag *bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	*flag = true
}

// count changes how many branches are at work and how many wait. While all that are left wait, the run gives its place
// among the ones going on to another run; the first to wake up takes one back, and the others wait for it here.
func (x *Execution) count(active, waiting int) {
	x.place.Lock()
	defer x.place.Unlock()
	x.active += active
	x.waiting += waiting
	away := x.active == 0 && x.waiting > 0
	switch {
	case away && !x.away:
		<-x.e.places
	case !away && x.away:
		x.e.places <- struct{}{}
	}
	x.away = away
}

// wait lets d pass.
// shortcut: in memory, so a stop of the server fails the runs that wait. Store them to survive one, which first needs
// their published values stored (RG27).
func (x *Execution) wait(ctx context.Context, d time.Duration) error {
	x.count(-1, 1)
	defer x.count(1, -1)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// readTokens checks the access to each service the workflow uses, before any reaction. On a revoked subscription it
// says so; on another error it gives the first node of that service and the step's error.
func (x *Execution) readTokens(ctx context.Context) (node *graph.Node, msg string, revoked bool) {
	seen := map[string]bool{"": true} // a condition has no service
	for i := range x.graph.Nodes {
		n := &x.graph.Nodes[i]
		if seen[n.Service] {
			continue
		}
		seen[n.Service] = true
		if _, msg, revoked := x.token(ctx, n.Service); msg != "" {
			return n, msg, revoked
		}
	}
	return nil, "", false
}

// token reads the user's credential at a service. When it cannot, msg is the error the step shows.
func (x *Execution) token(ctx context.Context, service string) (tok, msg string, revoked bool) {
	tok, err := x.e.tokens.Token(ctx, x.workflow.UserID, service)
	var ue *usecases.Error
	switch {
	case err == nil:
		return tok, "", false
	case errors.As(err, &ue) && ue.Code == "service_revoked":
		return "", "the access to " + x.serviceName(service) + " was revoked", true
	case errors.As(err, &ue) && ue.Kind == usecases.KindNotFound:
		return "", x.serviceName(service) + " is not connected", false
	}
	x.e.log.Error("reading a service's access failed", "run_id", x.run.ID, "service", service, "err", err)
	return "", "the access to " + x.serviceName(service) + " could not be read", false
}

func (x *Execution) serviceName(id string) string {
	if s, ok := x.e.registry.Service(id); ok {
		return s.Name()
	}
	return id
}

// react resolves the node's fields and runs its REAction, or waits. It records the step and says whether it succeeded.
// The credential is read again for each call: the user may have disconnected the service during a wait.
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
	var tok string
	switch {
	case err != nil:
	case spec.Wait != nil:
		var d time.Duration
		if d, err = spec.Wait(in); err == nil {
			err = x.wait(ctx, d)
		}
	default:
		var msg string
		if tok, msg, _ = x.token(ctx, n.Service); msg != "" {
			err = errors.New(msg)
			break
		}
		out, err = x.call(ctx, n, spec.Run, tok, in)
	}
	if err != nil {
		x.record(rec, n, models.StepFailed, nil, x.stepError(ctx, err, n.Service, tok), started)
		return false
	}
	x.mu.Lock()
	x.values[n.ID] = out
	x.mu.Unlock()
	x.record(rec, n, models.StepSucceeded, nil, "", started)
	return true
}

// call runs a REAction with its deadline. A panic fails the step and leaves the worker running.
func (x *Execution) call(ctx context.Context, n *graph.Node, run catalog.ReactionFunc, tok string, in catalog.Values) (out catalog.Values, err error) {
	ctx, cancel := context.WithTimeout(ctx, reactionTimeout)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			// The panic's value is not logged: it may hold the fields or the credential.
			x.e.log.Error("a REAction panicked", "run_id", x.run.ID, "node", n.ID, "service", n.Service, "reaction", n.Reaction)
			out, err = nil, errors.New(errPanic)
		}
	}()
	return run(ctx, tok, in)
}

// stepError is the error a failed step shows: never the credential, tok.
func (x *Execution) stepError(ctx context.Context, err error, service, tok string) string {
	switch {
	case ctx.Err() != nil:
		return errStopped
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Sprintf("%s did not answer within %s", x.serviceName(service), reactionTimeout)
	}
	msg := err.Error()
	if tok != "" {
		msg = strings.ReplaceAll(msg, tok, "[hidden]")
	}
	return msg
}

// record writes n's step, at the next position. One at a time, so the positions follow the order of the ends.
func (x *Execution) record(ctx context.Context, n *graph.Node, outcome string, branch *string, msg string, started time.Time) {
	x.mu.Lock()
	defer x.mu.Unlock()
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
