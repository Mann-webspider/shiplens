// Package sqlite implements ports.Repository on top of SQLite, and owns the
// migration runner that keeps a user's database at the schema this build
// expects.
package sqlite

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/Mann-webspider/shiplens/internal/store/migrations"
	// Pure-Go SQLite driver, registered as "sqlite". Pure Go is what keeps the
	// binary static and cross-compilable to darwin/arm64 without a C toolchain.
	_ "modernc.org/sqlite"
)

// Open opens the database at path with the pragmas ShipLens relies on.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	return db, nil
}

type migration struct {
	version  int
	name     string
	up, down string
}

// load reads the embedded migrations in version order. A missing .down.sql is
// an error: an irreversible migration cannot be tested.
func load() ([]migration, error) {
	names, err := fs.Glob(migrations.FS, "*.up.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)

	out := make([]migration, 0, len(names))
	for _, name := range names {
		prefix, _, ok := strings.Cut(name, "_")
		if !ok {
			return nil, fmt.Errorf("migration %s: name must start with NNNN_", name)
		}
		version, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("migration %s: %w", name, err)
		}
		up, err := migrations.FS.ReadFile(name)
		if err != nil {
			return nil, err
		}
		downName := strings.TrimSuffix(name, ".up.sql") + ".down.sql"
		down, err := migrations.FS.ReadFile(downName)
		if err != nil {
			return nil, fmt.Errorf("migration %s has no %s: every migration must be reversible: %w", name, downName, err)
		}
		out = append(out, migration{version: version, name: name, up: string(up), down: string(down)})
	}
	return out, nil
}

// statements splits a migration file into individual statements.
//
// ponytail: naive split on ';'. Fine while migrations are DDL. If one ever
// needs a trigger body or a string literal containing a semicolon, replace this
// with a real tokeniser rather than escaping around it.
func statements(sqlText string) []string {
	var out []string
	for _, s := range strings.Split(sqlText, ";") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func ensureVersionTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY)`)
	return err
}

func appliedVersions(db *sql.DB) (map[int]bool, error) {
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	applied := map[int]bool{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

// apply runs one migration's statements and records the version change in the
// same transaction, so a half-applied migration cannot be left behind.
func apply(db *sql.DB, sqlText, versionSQL string, version int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// Rolling back an already-committed transaction returns ErrTxDone, which is
	// the expected outcome on the success path.
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range statements(sqlText) {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}
	if _, err := tx.Exec(versionSQL, version); err != nil {
		return err
	}
	return tx.Commit()
}

// Up applies every migration that has not been applied yet.
func Up(db *sql.DB) error {
	ms, err := load()
	if err != nil {
		return err
	}
	if err := ensureVersionTable(db); err != nil {
		return err
	}
	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}
	for _, m := range ms {
		if applied[m.version] {
			continue
		}
		if err := apply(db, m.up, `INSERT INTO schema_migrations (version) VALUES (?)`, m.version); err != nil {
			return fmt.Errorf("migration %s: %w", m.name, err)
		}
	}
	return nil
}

// Down rolls back every applied migration, newest first.
func Down(db *sql.DB) error {
	ms, err := load()
	if err != nil {
		return err
	}
	if err := ensureVersionTable(db); err != nil {
		return err
	}
	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}
	for i := len(ms) - 1; i >= 0; i-- {
		m := ms[i]
		if !applied[m.version] {
			continue
		}
		if err := apply(db, m.down, `DELETE FROM schema_migrations WHERE version = ?`, m.version); err != nil {
			return fmt.Errorf("rollback %s: %w", m.name, err)
		}
	}
	return nil
}
