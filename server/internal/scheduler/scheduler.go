// Package scheduler runs the server's background jobs, each on its own ticker, until the server stops (3.5).
package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Job is one tick of a background job. It is given the tick's time.
type Job func(ctx context.Context, now time.Time) error

// Scheduler runs jobs until Stop.
type Scheduler struct {
	log    *slog.Logger
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New returns a scheduler; ctx cancelled stops it as Stop does.
func New(ctx context.Context, log *slog.Logger) *Scheduler {
	s := &Scheduler{log: log}
	s.ctx, s.cancel = context.WithCancel(ctx)
	return s
}

// Every runs job every period. A tick that runs late makes the ticker drop the ticks it missed, so the same job
// never runs twice at once. An error or a panic is logged, and the job runs again at the next tick.
func (s *Scheduler) Every(name string, period time.Duration, job Job) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case now := <-ticker.C:
				if err := safely(s.ctx, job, now); err != nil {
					s.log.Error("job failed", "job", name, "err", err)
				}
			}
		}
	}()
}

// Stop starts no new tick, and waits for the current ones to end.
func (s *Scheduler) Stop() {
	s.cancel()
	s.wg.Wait()
}

func safely(ctx context.Context, job Job, now time.Time) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return job(ctx, now)
}
