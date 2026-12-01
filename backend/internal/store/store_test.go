package store

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/db"
)

func testStore(t *testing.T) (*Store, *sql.DB) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	conn, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.Migrate(ctx, conn, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `truncate users cascade`); err != nil {
		t.Fatal(err)
	}
	return New(conn), conn
}

func TestUpsertUserCreatesOnceAndUpdatesEmail(t *testing.T) {
	s, _ := testStore(t)
	ctx := context.Background()

	first, err := s.UpsertUser(ctx, "sub-1", "old@example.com")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.UpsertUser(ctx, "sub-1", "new@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" || first.ID != second.ID {
		t.Fatalf("user ids differ: %q and %q", first.ID, second.ID)
	}
	if second.Email != "new@example.com" {
		t.Fatalf("email %q was not updated", second.Email)
	}
	other, err := s.UpsertUser(ctx, "sub-2", "other@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if other.ID == first.ID {
		t.Fatal("different google accounts share a user id")
	}
}

func TestCreateEmailIsFoundByTokenHash(t *testing.T) {
	s, _ := testStore(t)
	ctx := context.Background()

	user, err := s.UpsertUser(ctx, "sub-1", "me@example.com")
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.CreateEmail(ctx, user.ID, "hash-abc", "dana@example.com", "Quick question")
	if err != nil {
		t.Fatal(err)
	}
	found, err := s.EmailByTokenHash(ctx, "hash-abc")
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != id || !found.TrackingEnabled {
		t.Fatalf("unexpected email %+v", found)
	}
	if _, err := s.CreateEmail(ctx, user.ID, "hash-abc", "x@example.com", ""); err == nil {
		t.Fatal("duplicate token hash was accepted")
	}
	if _, err := s.EmailByTokenHash(ctx, "missing"); err != ErrNotFound {
		t.Fatalf("missing hash returned %v, want ErrNotFound", err)
	}
}

func TestListEmailsCountsOpensAndIsolatesUsers(t *testing.T) {
	s, _ := testStore(t)
	ctx := context.Background()

	owner, _ := s.UpsertUser(ctx, "sub-1", "owner@example.com")
	other, _ := s.UpsertUser(ctx, "sub-2", "other@example.com")

	opened, err := s.CreateEmail(ctx, owner.ID, "hash-opened", "a@example.com", "Opened")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateEmail(ctx, owner.ID, "hash-unopened", "b@example.com", "Unopened"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateEmail(ctx, other.ID, "hash-other", "c@example.com", "Not yours"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := s.RecordOpen(ctx, Open{EmailID: opened, IPHash: "ip", UserAgent: "ua", SecondsSinceSend: 60, Classification: "human", Confidence: 80}); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.RecordOpen(ctx, Open{EmailID: opened, IPHash: "ip", UserAgent: "curl/8", SecondsSinceSend: 1, Classification: "automatic", Confidence: 95}); err != nil {
		t.Fatal(err)
	}

	list, err := s.ListEmails(ctx, owner.ID, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("listed %d emails, want 2", len(list))
	}
	byID := map[string]EmailSummary{}
	for _, e := range list {
		byID[e.Subject] = e
	}
	if byID["Opened"].OpenCount != 4 || byID["Opened"].HumanOpens != 3 || byID["Opened"].AutomaticOpens != 1 || byID["Opened"].LastHumanOpenAt == nil {
		t.Fatalf("opened email %+v", byID["Opened"])
	}
	if byID["Unopened"].OpenCount != 0 || byID["Unopened"].HumanOpens != 0 || byID["Unopened"].LastHumanOpenAt != nil {
		t.Fatalf("unopened email %+v", byID["Unopened"])
	}

	limited, err := s.ListEmails(ctx, owner.ID, 1)
	if err != nil || len(limited) != 1 {
		t.Fatalf("limit not applied: %d, %v", len(limited), err)
	}
	empty, err := s.ListEmails(ctx, "00000000-0000-0000-0000-000000000000", 50)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("unknown user: %v, %v", empty, err)
	}
}

func TestRecordOpenPersistsClassification(t *testing.T) {
	s, conn := testStore(t)
	ctx := context.Background()

	user, _ := s.UpsertUser(ctx, "sub-1", "me@example.com")
	id, _ := s.CreateEmail(ctx, user.ID, "hash-1", "a@example.com", "Hi")
	err := s.RecordOpen(ctx, Open{EmailID: id, IPHash: "iphash", UserAgent: "curl/8", SecondsSinceSend: 2, Classification: "automatic", Confidence: 95})
	if err != nil {
		t.Fatal(err)
	}

	var class string
	var confidence, seconds int
	err = conn.QueryRowContext(ctx, `select classification, confidence, seconds_since_send from opens where email_id = $1`, id).Scan(&class, &confidence, &seconds)
	if err != nil {
		t.Fatal(err)
	}
	if class != "automatic" || confidence != 95 || seconds != 2 {
		t.Fatalf("stored %q %d %d", class, confidence, seconds)
	}
	found, _ := s.EmailByTokenHash(ctx, "hash-1")
	if found.SentAt.IsZero() {
		t.Fatal("email lookup did not return sent_at")
	}
}

func TestListOpensChecksOwnership(t *testing.T) {
	s, _ := testStore(t)
	ctx := context.Background()

	owner, _ := s.UpsertUser(ctx, "sub-1", "owner@example.com")
	other, _ := s.UpsertUser(ctx, "sub-2", "other@example.com")
	id, _ := s.CreateEmail(ctx, owner.ID, "hash-1", "a@example.com", "Hi")
	s.RecordOpen(ctx, Open{EmailID: id, IPHash: "ip", UserAgent: "ua", SecondsSinceSend: 600, Classification: "human", Confidence: 85})
	s.RecordOpen(ctx, Open{EmailID: id, IPHash: "ip", UserAgent: "curl/8", SecondsSinceSend: 1, Classification: "automatic", Confidence: 95})

	opens, err := s.ListOpens(ctx, owner.ID, id, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(opens) != 2 || opens[0].OpenedAt.Before(opens[1].OpenedAt) {
		t.Fatalf("unexpected opens %+v", opens)
	}
	if _, err := s.ListOpens(ctx, other.ID, id, 50); err != ErrNotFound {
		t.Fatalf("another user got %v, want ErrNotFound", err)
	}
	if _, err := s.ListOpens(ctx, owner.ID, "00000000-0000-0000-0000-000000000000", 50); err != ErrNotFound {
		t.Fatalf("unknown email got %v, want ErrNotFound", err)
	}
}

func TestPurgeBeforeRemovesOnlyOldData(t *testing.T) {
	s, conn := testStore(t)
	ctx := context.Background()

	user, _ := s.UpsertUser(ctx, "sub-1", "me@example.com")
	oldID, _ := s.CreateEmail(ctx, user.ID, "hash-old", "a@example.com", "Old")
	newID, _ := s.CreateEmail(ctx, user.ID, "hash-new", "b@example.com", "New")
	if _, err := conn.ExecContext(ctx, `update emails set sent_at = now() - interval '100 days' where id = $1`, oldID); err != nil {
		t.Fatal(err)
	}
	s.RecordOpen(ctx, Open{EmailID: oldID, IPHash: "ip", UserAgent: "ua", Classification: "human", Confidence: 80})
	s.RecordOpen(ctx, Open{EmailID: newID, IPHash: "ip", UserAgent: "ua", Classification: "human", Confidence: 80})
	if _, err := conn.ExecContext(ctx, `update opens set opened_at = now() - interval '95 days' where email_id = $1`, newID); err != nil {
		t.Fatal(err)
	}
	s.RecordOpen(ctx, Open{EmailID: newID, IPHash: "ip", UserAgent: "ua", Classification: "human", Confidence: 80})

	opens, emails, err := s.PurgeBefore(ctx, time.Now().Add(-90*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if emails != 1 {
		t.Fatalf("deleted %d emails, want 1", emails)
	}
	if opens < 1 {
		t.Fatalf("deleted %d opens, want at least 1", opens)
	}

	list, err := s.ListEmails(ctx, user.ID, 50)
	if err != nil || len(list) != 1 || list[0].Subject != "New" {
		t.Fatalf("remaining emails %+v, %v", list, err)
	}
	if list[0].OpenCount != 1 {
		t.Fatalf("remaining email has %d opens, want 1 recent open", list[0].OpenCount)
	}
}
