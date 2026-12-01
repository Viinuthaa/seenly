package retention

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakePurger struct {
	mu      sync.Mutex
	cutoffs []time.Time
	err     error
}

func (f *fakePurger) PurgeBefore(_ context.Context, cutoff time.Time) (int64, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cutoffs = append(f.cutoffs, cutoff)
	return 3, 1, f.err
}

func (f *fakePurger) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.cutoffs)
}

func TestRunPurgesImmediatelyAndOnEveryTick(t *testing.T) {
	fp := &fakePurger{}
	fixed := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	job := New(fp, 90, 10*time.Millisecond)
	job.now = func() time.Time { return fixed }

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		job.Run(ctx)
		close(done)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for fp.count() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("only %d purges ran", fp.count())
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancellation")
	}

	want := fixed.Add(-90 * 24 * time.Hour)
	for _, c := range fp.cutoffs {
		if !c.Equal(want) {
			t.Fatalf("cutoff %v, want %v", c, want)
		}
	}
}

func TestRunKeepsGoingAfterPurgeFailure(t *testing.T) {
	fp := &fakePurger{err: errors.New("database down")}
	job := New(fp, 30, 10*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go job.Run(ctx)

	deadline := time.Now().Add(2 * time.Second)
	for fp.count() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("job stopped after a failure, %d purges ran", fp.count())
		}
		time.Sleep(5 * time.Millisecond)
	}
}
