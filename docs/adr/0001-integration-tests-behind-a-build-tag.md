# 0001 — Integration tests behind a build tag, not `-short`

Status: accepted
Date: 2026-08-27

## Context

CLAUDE.md §7.3 specifies that integration tests live in `store/sqlite/*_test.go`
and that `-short` skips them. Phase 0's acceptance criterion is that `make test`
runs in under 5 seconds.

Measured on a Windows dev machine with the store tests guarded by
`testing.Short()`:

| Command | Time |
|---|---|
| `go test -short ./...` | 3.8s – 6.6s, run to run |
| `go test -short` excluding the store | 3.3s |
| `go test -short ./internal/store/...` (every test skips) | 2.7s |

The store package costs ~2.7s even when all of its tests skip. `-short` is a
runtime flag, so the test binary is still compiled and `modernc.org/sqlite` —
a large pure-Go SQLite implementation — is still built and linked. Skipping at
runtime cannot avoid a cost paid at build time.

The result straddled the 5s budget unpredictably, which is worse than being
slow: the loop you run constantly becomes something you hesitate before running.

## Decision

Integration tests carry `//go:build integration` instead of a `testing.Short()`
guard.

- `make test` → `go test -short ./...` never compiles them, and never links the
  SQLite driver.
- `make test-integration` → `go test -tags integration ./internal/store/...`
- `scripts/coverage.sh` builds with `-tags integration`, because those tests are
  what cover the store and a coverage number measured without them is wrong.
- CI keeps them as a separate blocking job, unchanged.

## Consequences

Good:

- `make test` drops to ~3.3s and stops depending on how warm the build cache is.
- No `t.Skip` in the tree. §11 forbids committing skipped tests, and a suite that
  prints a wall of `SKIP` trains you to ignore its output.
- The split is now visible in the file header rather than buried in a runtime
  branch.

Bad:

- A build tag is easier to forget than a `Short()` check. A new integration test
  without the tag joins `make test` and slows it down silently. If that happens
  more than once, add an architecture test asserting that every test file under
  `internal/store/` carries the tag.
- `go test ./...` no longer runs everything, which is surprising. `make cover`
  is the command that runs the whole suite.

## Alternatives rejected

- **Accept the 5s miss.** The budget exists because a slow loop stops being run.
- **Drop the driver from `make test` by moving the store behind an interface
  only.** The driver has to be linked by whatever test exercises real SQLite;
  this moves the cost, it does not remove it.
