//go:build integration

package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mann-webspider/shiplens/internal/store/sqlite"
)

// schema returns every object SQLite itself reports, which is the only
// definition of "the schema" that cannot drift from reality.
func schema(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT type, name, IFNULL(sql, '') FROM sqlite_master
	                       WHERE name NOT LIKE 'sqlite_%' ORDER BY type, name`)
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	defer rows.Close()

	var out strings.Builder
	for rows.Next() {
		var kind, name, ddl string
		if err := rows.Scan(&kind, &name, &ddl); err != nil {
			t.Fatalf("scan schema row: %v", err)
		}
		out.WriteString(kind + " " + name + ": " + ddl + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate schema: %v", err)
	}
	return out.String()
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "shiplens.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// A migration that cannot be rolled back cleanly is a migration that cannot be
// tested, and it ships to real machines with real data. Down must genuinely
// undo Up, not approximately.
func TestMigrations_UpThenDownThenUp_LeavesSchemaIdentical(t *testing.T) {
	db := openTestDB(t)

	if err := sqlite.Up(db); err != nil {
		t.Fatalf("first up: %v", err)
	}
	before := schema(t, db)
	if !strings.Contains(before, "CREATE TABLE events") {
		t.Fatalf("after Up the schema has no events table, got:\n%s", before)
	}

	if err := sqlite.Down(db); err != nil {
		t.Fatalf("down: %v", err)
	}
	if after := schema(t, db); strings.Contains(after, "CREATE TABLE events") {
		t.Fatalf("after Down the events table still exists, got:\n%s", after)
	}

	if err := sqlite.Up(db); err != nil {
		t.Fatalf("second up: %v", err)
	}
	if after := schema(t, db); after != before {
		t.Errorf("schema differs after up/down/up\n--- first up ---\n%s\n--- second up ---\n%s", before, after)
	}
}
