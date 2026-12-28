package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

// A job that errors or panics runs again; a slow job never overlaps itself; Stop waits for the tick in progress.
func TestEvery(t *testing.T) {
	s := New(context.Background(), slog.New(slog.DiscardHandler))
	var failing, running, overlap, slow atomic.Int32
	s.Every("fails", time.Millisecond, func(context.Context, time.Time) error {
		if failing.Add(1)%2 == 0 {
			panic("boom")
		}
		return errors.New("no")
	})
	s.Every("slow", time.Millisecond, func(context.Context, time.Time) error {
		if running.Add(1) > 1 {
			overlap.Add(1)
		}
		time.Sleep(5 * time.Millisecond)
		slow.Add(1)
		running.Add(-1)
		return nil
	})
	time.Sleep(50 * time.Millisecond)
	s.Stop()
	if failing.Load() < 3 {
		t.Errorf("the failing job ran %d times", failing.Load())
	}
	if overlap.Load() != 0 || running.Load() != 0 || slow.Load() == 0 {
		t.Errorf("overlaps %d, running at stop %d, ran %d", overlap.Load(), running.Load(), slow.Load())
	}
	n := slow.Load()
	time.Sleep(10 * time.Millisecond)
	if slow.Load() != n {
		t.Error("a job ran after Stop")
	}
}
