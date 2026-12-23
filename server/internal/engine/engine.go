// Package engine runs workflows (UC-X2): a queue of submitted events, a fixed number of places to run them, and the
// Execution that walks one workflow's graph and records the run (3.5).
package engine

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Workers is how many runs go at once on the whole server (UC-X2, concurrent runs), without those that only wait. Fixed,
// not configured (3.8).
const Workers = 20

// stopTimeout is how long Stop lets the running runs finish before it cancels them (3.5). A variable for the tests.
var stopTimeout = 30 * time.Second

// Event is one occurrence of a trigger, as the engine needs it. It is built by triggers, never stored (RG27).
type Event struct {
	ID          string // the event's id at the service; empty for a time block
	TriggeredBy string // a short description, such as "Issue #12 opened"
	Values      catalog.Values
}

// Tokens reads the user's credential at a service: usecases.Connections.
type Tokens interface {
	Token(ctx context.Context, userID uuid.UUID, serviceID string) (string, error)
}

// RunRepository is RUNS and RUN_STEPS, written one statement at a time.
type RunRepository interface {
	Create(ctx context.Context, run *models.Run) error
	AddStep(ctx context.Context, s *models.RunStep) error
	Finish(ctx context.Context, run *models.Run) error
	FailRunning(ctx context.Context, now time.Time) (int64, error)
}

type job struct {
	runID    uuid.UUID // made at submit, so the caller can name the run before it starts
	workflow *usecases.Workflow
	event    Event
}

// Engine queues the submitted events and runs them, at most Workers at once, in the order they came.
type Engine struct {
	registry *catalog.Registry
	tokens   Tokens
	runs     RunRepository
	log      *slog.Logger
	now      func() time.Time

	mu       sync.Mutex
	queue    []job             // unbounded, so Submit never blocks
	inFlight map[uuid.UUID]int // by workflow: its jobs queued or running
	stopped  bool
	wake     chan struct{} // a job was queued
	places   chan struct{} // holds one value for each run going on, Workers at most
	quit     chan struct{} // closed by Stop
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// New returns an engine. Start it before submitting.
func New(registry *catalog.Registry, tokens Tokens, runs RunRepository, log *slog.Logger) *Engine {
	return &Engine{registry: registry, tokens: tokens, runs: runs, log: log, now: time.Now,
		inFlight: map[uuid.UUID]int{}, wake: make(chan struct{}, 1), quit: make(chan struct{})}
}

// Start ends as failed the runs a crash cut off, then runs the jobs, `workers` at once. Cancelling ctx cuts the running
// runs.
func (e *Engine) Start(ctx context.Context, workers int) error {
	n, err := e.runs.FailRunning(ctx, e.now())
	if err != nil {
		return err
	}
	if n > 0 {
		e.log.Warn("runs cut off by the last stop marked failed", "runs", n)
	}
	ctx, e.cancel = context.WithCancel(ctx)
	e.places = make(chan struct{}, workers)
	e.wg.Go(func() { e.dispatch(ctx) })
	return nil
}

// Submit queues a run of w for ev and returns at once, with the id the run will have. A stopped engine drops it.
func (e *Engine) Submit(w *usecases.Workflow, ev Event) uuid.UUID {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.push(w, ev)
}

// SubmitIdle queues a run of w for ev only when no run of w is queued or running (UC-W11, 3a). False when it did
// not, or when the engine is stopped.
func (e *Engine) SubmitIdle(w *usecases.Workflow, ev Event) (uuid.UUID, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.stopped || e.inFlight[w.ID] > 0 {
		return uuid.Nil, false
	}
	return e.push(w, ev), true
}

// push queues a job. The caller holds mu.
func (e *Engine) push(w *usecases.Workflow, ev Event) uuid.UUID {
	if e.stopped {
		return uuid.Nil
	}
	j := job{runID: uuid.New(), workflow: w, event: ev}
	e.queue = append(e.queue, j)
	e.inFlight[w.ID]++
	select {
	case e.wake <- struct{}{}:
	default: // a wake-up is already pending
	}
	return j.runID
}

// done counts a job of the workflow out of the ones in flight.
func (e *Engine) done(workflowID uuid.UUID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.inFlight[workflowID]--; e.inFlight[workflowID] <= 0 {
		delete(e.inFlight, workflowID)
	}
}

// Stop starts no new run. The running ones get stopTimeout to finish, then are cancelled and end as failed. The
// jobs still queued are dropped (3.5, open point 1).
func (e *Engine) Stop() {
	e.mu.Lock()
	if e.stopped {
		e.mu.Unlock()
		return
	}
	e.stopped = true
	if dropped := len(e.queue); dropped > 0 {
		e.log.Warn("queued runs dropped at stop", "runs", dropped)
	}
	for _, j := range e.queue {
		if e.inFlight[j.workflow.ID]--; e.inFlight[j.workflow.ID] <= 0 {
			delete(e.inFlight, j.workflow.ID)
		}
	}
	e.queue = nil
	close(e.quit)
	e.mu.Unlock()

	done := make(chan struct{})
	go func() { e.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(stopTimeout):
		e.cancel()
		<-done
	}
	if e.cancel != nil {
		e.cancel()
	}
}

// pending says whether a job waits for a place.
func (e *Engine) pending() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.queue) > 0
}

// pop takes the oldest job.
func (e *Engine) pop() (job, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.stopped || len(e.queue) == 0 {
		return job{}, false
	}
	j := e.queue[0]
	e.queue[0] = job{}
	e.queue = e.queue[1:]
	return j, true
}

// dispatch starts each job once a place is free. A job stays in the queue until then, so Stop can drop it.
func (e *Engine) dispatch(ctx context.Context) {
	for {
		select {
		case <-e.quit:
			return
		case <-ctx.Done():
			return
		case <-e.wake:
		}
		for e.pending() {
			select {
			case <-e.quit:
				return
			case <-ctx.Done():
				return
			case e.places <- struct{}{}:
			}
			j, ok := e.pop()
			if !ok { // stopped meanwhile
				<-e.places
				return
			}
			e.wg.Go(func() {
				e.newExecution(j).Execute(ctx)
				e.done(j.workflow.ID)
				<-e.places
			})
		}
	}
}
