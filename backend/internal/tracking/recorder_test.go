package tracking

import (
	"context"
	"sync"
	"testing"

	"github.com/Viinuthaa/seenly/backend/internal/store"
)

type fakeStore struct {
	mu      sync.Mutex
	emails  map[string]store.Email
	records []store.Open
}

func (f *fakeStore) EmailByTokenHash(_ context.Context, hash string) (store.Email, error) {
	e, ok := f.emails[hash]
	if !ok {
		return store.Email{}, store.ErrNotFound
	}
	return e, nil
}

func (f *fakeStore) RecordOpen(_ context.Context, o store.Open) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.records = append(f.records, o)
	return nil
}

func TestRecorderStoresOpensForKnownTokens(t *testing.T) {
	fs := &fakeStore{emails: map[string]store.Email{
		"known":    {ID: "email-1", TrackingEnabled: true},
		"disabled": {ID: "email-2", TrackingEnabled: false},
	}}
	r := NewRecorder(fs, 2, 16)
	r.Submit(Job{TokenHash: "known", IPHash: "ip", UserAgent: "ua"})
	r.Submit(Job{TokenHash: "missing", IPHash: "ip", UserAgent: "ua"})
	r.Submit(Job{TokenHash: "disabled", IPHash: "ip", UserAgent: "ua"})
	r.Close()

	if len(fs.records) != 1 {
		t.Fatalf("recorded %d opens, want 1", len(fs.records))
	}
	if fs.records[0].EmailID != "email-1" || fs.records[0].IPHash != "ip" {
		t.Fatalf("unexpected record %+v", fs.records[0])
	}
}

func TestRecorderDropsWhenQueueIsFull(t *testing.T) {
	block := make(chan struct{})
	fs := &blockingStore{block: block, started: make(chan struct{})}
	r := NewRecorder(fs, 1, 1)
	r.Submit(Job{TokenHash: "a"})
	<-fs.started
	r.Submit(Job{TokenHash: "b"})
	if r.Submit(Job{TokenHash: "c"}) {
		t.Fatal("submit accepted a job on a full queue")
	}
	if r.Dropped() != 1 {
		t.Fatalf("dropped %d, want 1", r.Dropped())
	}
	close(block)
	r.Close()
}

type blockingStore struct {
	block   chan struct{}
	started chan struct{}
	once    sync.Once
}

func (b *blockingStore) EmailByTokenHash(_ context.Context, _ string) (store.Email, error) {
	b.once.Do(func() { close(b.started) })
	<-b.block
	return store.Email{}, store.ErrNotFound
}

func (b *blockingStore) RecordOpen(_ context.Context, _ store.Open) error {
	return nil
}
