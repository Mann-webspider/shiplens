---
name: db-migration
description: How to write, test, and ship SQLite schema migrations in ShipLens. Use this skill whenever you add or change a table, column, index, or constraint, or touch anything under internal/store/. Migrations run on real users' machines with real data and cannot be un-shipped, so this procedure is mandatory before any schema change.
---

# Database Migrations

ShipLens ships as a binary that upgrades in place on a user's laptop. A bad
migration corrupts data you cannot reach or fix remotely. Treat every migration
as one-way in production, even though `.down.sql` exists for tests.

## Rules

1. **Numbered and immutable.** `internal/store/migrations/0007_add_evidence_cache.up.sql`
   plus a matching `.down.sql`. Once a migration is on a released tag, **never
   edit it** — write a new one.
2. **Additive by default.** Add columns and tables freely. Dropping or renaming a
   column requires an ADR in `docs/adr/` explaining why the data is not needed.
3. **New columns must be nullable or have a default.** Existing rows have to
   remain valid.
4. **Every migration runs inside a transaction.** SQLite supports transactional
   DDL — use it, so a failure leaves the schema untouched.
5. **No data loss without an explicit backup step.** If a migration is
   destructive, copy the DB to `shiplens.db.bak-<version>` first.
6. **Indexes are part of the migration**, not an afterthought. The `events` table
   grows fast; unindexed queries there will be slow within weeks.

## Test-first procedure

### 1. RED — write the migration test before the SQL

```go
func TestMigration0007_AddsEvidenceCacheTable(t *testing.T) {
    db := newTestDB(t)               // fresh temp SQLite
    migrateTo(t, db, 6)
    seedEvents(t, db, 100)           // realistic pre-migration data

    if err := migrateTo(t, db, 7); err != nil {
        t.Fatalf("migration failed: %v", err)
    }

    assertTableExists(t, db, "evidence_cache")
    assertIndexExists(t, db, "idx_evidence_cache_project_symptom")
    assertRowCount(t, db, "events", 100)   // existing data survived
}
```

### 2. Write the SQL, make it pass

### 3. Add it to the shared migration suite

These run over **every** migration automatically — you get them for free, but
they must stay green:

```go
func TestMigrations_UpFromEmpty_ReachesLatestSchema(t *testing.T)
func TestMigrations_UpThenDownThenUp_LeavesSchemaIdentical(t *testing.T)
func TestMigrations_AppliedTwice_IsNoOp(t *testing.T)
func TestMigrations_NumbersAreContiguousAndUnique(t *testing.T)
func TestMigrations_EveryUpHasMatchingDown(t *testing.T)
func TestMigrations_FailureMidwayRollsBackCleanly(t *testing.T)
```

### 4. Test the upgrade path with real-shaped data

A migration that passes on an empty database and fails on a populated one is the
classic production incident. Always seed first:

```go
func TestMigration0007_WithTenThousandEvents_CompletesUnderFiveSeconds(t *testing.T)
```

If a migration takes more than a few seconds on a realistic dataset, the user
sees a frozen app on startup. Either make it faster or run it in the background
behind a "upgrading your data…" state.

## Schema conventions

- Timestamps: `INTEGER` Unix milliseconds UTC. Never store local time or strings.
- Booleans: `INTEGER` 0/1.
- IDs: `TEXT` (event IDs are deterministic hashes, not autoincrement).
- Always store **both** `occurred_at` and `ingested_at` on events (clock skew is
  a first-class concern — see CLAUDE.md §5).
- Foreign keys declared, and `PRAGMA foreign_keys = ON` at connection time —
  SQLite ignores them otherwise.
- `PRAGMA journal_mode = WAL` for concurrent reads while the poller writes.

## Indexing the events table

Required from the start, because retrofitting on a user's large DB is painful:

```sql
CREATE INDEX idx_events_project_occurred ON events(project_id, occurred_at DESC);
CREATE INDEX idx_events_type_occurred    ON events(type, occurred_at DESC);
CREATE INDEX idx_events_commit           ON events(commit_sha) WHERE commit_sha != '';
```

Before adding a query pattern, check the plan:
```sql
EXPLAIN QUERY PLAN SELECT ... ;
```
A `SCAN events` on the timeline query is a bug. Assert it in a test:

```go
func TestTimelineQuery_UsesIndexNotFullScan(t *testing.T)
```

## Retention and growth

The `events` table is the one that grows without bound. Ship the retention job
alongside the schema, not later:

- Default: 90 days of events, 30 days of raw payloads on disk.
- Raw payloads live under `~/.shiplens/raw/`, not in the DB.
- Nightly job deletes past retention, then `PRAGMA incremental_vacuum`.

```go
func TestRetention_DeletesEventsOlderThanWindow(t *testing.T)
func TestRetention_NeverDeletesAuditLogRows(t *testing.T)  // audit log is permanent
```

## The audit log is append-only

Rollbacks and other mutating actions write audit rows. These must never be
updated or deleted — enforce it with triggers and test it:

```sql
CREATE TRIGGER audit_no_update BEFORE UPDATE ON audit_log
BEGIN SELECT RAISE(ABORT, 'audit_log is append-only'); END;
```

```go
func TestAudit_UpdateRejected(t *testing.T)
func TestAudit_DeleteRejected(t *testing.T)
func TestRetention_SkipsAuditLog(t *testing.T)
```

## Checklist

- [ ] Numbered, with matching `.up.sql` and `.down.sql`
- [ ] Migration test written **before** the SQL
- [ ] Tested against a seeded, realistic dataset — not just an empty DB
- [ ] New columns nullable or defaulted
- [ ] Indexes included; query plan verified
- [ ] Runs in a transaction; failure rolls back cleanly
- [ ] Shared migration suite still green
- [ ] Never edits a migration that exists on a released tag
