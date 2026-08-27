//go:build integration

package sqlite_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Mann-webspider/shiplens/internal/store/sqlite"
)

// A bad path must surface as an error the caller can report, not a panic on a
// user's laptop during first run.
func TestOpen_PathIsADirectory_ReturnsErrorNotPanic(t *testing.T) {
	dir := t.TempDir()

	db, err := sqlite.Open(dir)
	if err == nil {
		db.Close()
		t.Fatalf("Open(%q) succeeded on a directory, want an error", dir)
	}
	if !strings.Contains(err.Error(), "PRAGMA") && !strings.Contains(err.Error(), dir) {
		t.Errorf("Open error does not say what failed: %v", err)
	}
}

// Startup runs migrations every time. The second run must do nothing rather
// than fail or re-apply, or the binary would only ever start once.
func TestMigrations_UpRunTwice_IsNoOp(t *testing.T) {
	db := openTestDB(t)

	if err := sqlite.Up(db); err != nil {
		t.Fatalf("first up: %v", err)
	}
	before := schema(t, db)

	if err := sqlite.Up(db); err != nil {
		t.Fatalf("second up: %v", err)
	}
	if after := schema(t, db); after != before {
		t.Errorf("second Up changed the schema\nbefore:\n%s\nafter:\n%s", before, after)
	}

	var applied int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	if applied != 1 {
		t.Errorf("schema_migrations has %d rows after two Ups, want 1", applied)
	}
}

// Rolling back a database that was never migrated is a no-op, not an error.
func TestMigrations_DownWithNothingApplied_IsNoOp(t *testing.T) {
	db := openTestDB(t)

	if err := sqlite.Down(db); err != nil {
		t.Fatalf("down on a fresh database: %v", err)
	}
}

// Absence of data is not an error, and it is not a nil-pointer either. The UI
// asks for events before anything has ever been synced.
func TestRepository_EventsOnEmptyDatabase_ReturnsNoneWithoutError(t *testing.T) {
	db := openTestDB(t)
	if err := sqlite.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	got, err := sqlite.NewRepository(db).Events(context.Background())
	if err != nil {
		t.Fatalf("Events() on an empty database: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Events() on an empty database returned %d events, want 0", len(got))
	}
}
