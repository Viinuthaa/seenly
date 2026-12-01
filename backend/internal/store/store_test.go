package store

import (
	"context"
	"database/sql"
	"os"
	"testing"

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
