package tracking

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/store"
)

type OpenStore interface {
	EmailByTokenHash(ctx context.Context, hash string) (store.Email, error)
	RecordOpen(ctx context.Context, o store.Open) error
}

type Job struct {
	TokenHash string
	IPHash    string
	UserAgent string
}

type Recorder struct {
	store   OpenStore
	jobs    chan Job
	wg      sync.WaitGroup
	dropped atomic.Int64
}

func NewRecorder(s OpenStore, workers, buffer int) *Recorder {
	r := &Recorder{store: s, jobs: make(chan Job, buffer)}
	for i := 0; i < workers; i++ {
		r.wg.Add(1)
		go r.work()
	}
	return r
}

func (r *Recorder) Submit(j Job) bool {
	select {
	case r.jobs <- j:
		return true
	default:
		r.dropped.Add(1)
		return false
	}
}

func (r *Recorder) Dropped() int64 {
	return r.dropped.Load()
}

func (r *Recorder) Close() {
	close(r.jobs)
	r.wg.Wait()
}

func (r *Recorder) work() {
	defer r.wg.Done()
	for j := range r.jobs {
		r.handle(j)
	}
}

func (r *Recorder) handle(j Job) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	email, err := r.store.EmailByTokenHash(ctx, j.TokenHash)
	if errors.Is(err, store.ErrNotFound) {
		return
	}
	if err != nil {
		slog.Error("lookup email", "err", err)
		return
	}
	if !email.TrackingEnabled {
		return
	}
	err = r.store.RecordOpen(ctx, store.Open{EmailID: email.ID, IPHash: j.IPHash, UserAgent: j.UserAgent})
	if err != nil {
		slog.Error("record open", "err", err)
	}
}
