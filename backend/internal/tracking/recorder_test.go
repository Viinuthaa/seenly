package tracking

import (
	"context"
	"sync"
	"testing"
	"time"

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

func TestRecorderClassifiesOpensFromElapsedTime(t *testing.T) {
	sent := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	fs := &fakeStore{emails: map[string]store.Email{
		"mail": {ID: "email-1", TrackingEnabled: true, SentAt: sent},
	}}
	clock := sent.Add(5 * time.Minute)
	r := newRecorder(fs, 1, 8, func() time.Time { return clock })

	const gmailProxy = "Mozilla/5.0 (Windows NT 5.1; rv:11.0) Gecko Firefox/11.0 (via ggpht.com GoogleImageProxy)"
	r.Submit(Job{TokenHash: "mail", IPHash: "ip", UserAgent: gmailProxy})
	r.Submit(Job{TokenHash: "mail", IPHash: "ip", UserAgent: "curl/8.4.0"})
	r.Close()

	if len(fs.records) != 2 {
		t.Fatalf("recorded %d opens, want 2", len(fs.records))
	}
	byAgent := map[string]store.Open{}
	for _, o := range fs.records {
		byAgent[o.UserAgent] = o
	}
	human := byAgent[gmailProxy]
	if human.Classification != "human" || human.SecondsSinceSend != 300 || human.Confidence < 80 {
		t.Fatalf("human open %+v", human)
	}
	bot := byAgent["curl/8.4.0"]
	if bot.Classification != "automatic" || bot.Confidence < 90 {
		t.Fatalf("automatic open %+v", bot)
	}
}

func TestRecorderTreatsClockSkewAsInstantOpen(t *testing.T) {
	sent := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	fs := &fakeStore{emails: map[string]store.Email{
		"mail": {ID: "email-1", TrackingEnabled: true, SentAt: sent},
	}}
	r := newRecorder(fs, 1, 8, func() time.Time { return sent.Add(-time.Minute) })
	r.Submit(Job{TokenHash: "mail", IPHash: "ip", UserAgent: "Mozilla/5.0 Chrome/119"})
	r.Close()

	if len(fs.records) != 1 || fs.records[0].SecondsSinceSend != 0 || fs.records[0].Classification != "automatic" {
		t.Fatalf("unexpected records %+v", fs.records)
	}
}

func TestTakeDropsReportsOnlyNewDrops(t *testing.T) {
	r := newRecorder(&fakeStore{}, 1, 1, time.Now)
	defer r.Close()

	var reported int64
	if got := r.takeDrops(&reported); got != 0 {
		t.Fatalf("fresh recorder reported %d drops", got)
	}
	r.dropped.Add(5)
	if got := r.takeDrops(&reported); got != 5 {
		t.Fatalf("reported %d drops, want 5", got)
	}
	if got := r.takeDrops(&reported); got != 0 {
		t.Fatalf("same drops reported twice: %d", got)
	}
	r.dropped.Add(2)
	if got := r.takeDrops(&reported); got != 2 {
		t.Fatalf("reported %d drops, want 2", got)
	}
}
