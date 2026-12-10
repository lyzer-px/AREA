// Package engine runs workflows (UC-X2): a queue of submitted events, a fixed number of workers, and the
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

// Workers is how many runs go at once on the whole server (UC-X2, concurrent runs). Fixed, not configured (3.8).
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

	mu      sync.Mutex
	queue   []job // unbounded, so Submit never blocks
	stopped bool
	wake    chan struct{} // a job was queued
	quit    chan struct{} // closed by Stop
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// New returns an engine. Start it before submitting.
func New(registry *catalog.Registry, tokens Tokens, runs RunRepository, log *slog.Logger) *Engine {
	return &Engine{registry: registry, tokens: tokens, runs: runs, log: log, now: time.Now,
		wake: make(chan struct{}, 1), quit: make(chan struct{})}
}

// Start ends as failed the runs a crash cut off, then starts the workers. Cancelling ctx cuts the running runs.
func (e *Engine) Start(ctx context.Context, workers int) error {
	n, err := e.runs.FailRunning(ctx, e.now())
	if err != nil {
		return err
	}
	if n > 0 {
		e.log.Warn("runs cut off by the last stop marked failed", "runs", n)
	}
	ctx, e.cancel = context.WithCancel(ctx)
	for range workers {
		e.wg.Add(1)
		go e.work(ctx)
	}
	return nil
}

// Submit queues a run of w for ev and returns at once.
func (e *Engine) Submit(w *usecases.Workflow, ev Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.stopped {
		return
	}
	e.queue = append(e.queue, job{workflow: w, event: ev})
	e.signal()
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

// signal wakes one idle worker. The caller holds mu.
func (e *Engine) signal() {
	select {
	case e.wake <- struct{}{}:
	default: // a wake-up is already pending
	}
}

// pop takes the oldest job, and wakes another worker when more are waiting.
func (e *Engine) pop() (job, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.stopped || len(e.queue) == 0 {
		return job{}, false
	}
	j := e.queue[0]
	e.queue[0] = job{}
	e.queue = e.queue[1:]
	if len(e.queue) > 0 {
		e.signal()
	}
	return j, true
}

func (e *Engine) work(ctx context.Context) {
	defer e.wg.Done()
	for {
		if j, ok := e.pop(); ok {
			e.newExecution(j).Execute(ctx)
			continue
		}
		select {
		case <-e.quit:
			return
		case <-ctx.Done():
			return
		case <-e.wake:
		}
	}
}
