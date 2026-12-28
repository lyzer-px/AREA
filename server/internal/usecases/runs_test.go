package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// fakeRunReader holds n runs of one workflow, most recent first.
type fakeRunReader struct{ runs []models.Run }

func (f fakeRunReader) ByWorkflow(_ context.Context, _, _ uuid.UUID, limit, offset int) ([]models.Run, error) {
	if offset >= len(f.runs) {
		return nil, nil
	}
	return f.runs[offset:min(offset+limit, len(f.runs))], nil
}

func (fakeRunReader) ByID(context.Context, uuid.UUID, uuid.UUID) (*models.Run, []models.RunStep, error) {
	return nil, nil, repositories.ErrNotFound
}

func TestRunsList(t *testing.T) {
	u := NewRuns(fakeRunReader{runs: make([]models.Run, 45)})
	for _, c := range []struct{ page, n, next int }{{1, 20, 2}, {2, 20, 3}, {3, 5, 0}, {4, 0, 0}} {
		runs, next, err := u.List(context.Background(), uuid.New(), uuid.New(), c.page)
		if err != nil || len(runs) != c.n || next != c.next {
			t.Errorf("page %d: %d runs, next %d, %v", c.page, len(runs), next, err)
		}
	}
	u = NewRuns(fakeRunReader{runs: make([]models.Run, 20)})
	if _, next, _ := u.List(context.Background(), uuid.New(), uuid.New(), 1); next != 0 {
		t.Errorf("exactly 20 runs: next %d", next)
	}
	var ue *Error
	if _, _, err := u.List(context.Background(), uuid.New(), uuid.New(), 0); !errors.As(err, &ue) || ue.Kind != KindInvalid {
		t.Errorf("page 0: %v", err)
	}
}

func TestRunsGetNotFound(t *testing.T) {
	var ue *Error
	if _, err := NewRuns(fakeRunReader{}).Get(context.Background(), uuid.New(), uuid.New()); !errors.As(err, &ue) || ue.Kind != KindNotFound {
		t.Errorf("err = %v", err)
	}
}
