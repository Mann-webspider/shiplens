# Backlog

Things deliberately not built. Each line says why, so a future reader does not
re-litigate a decision that was already made.

The scope-guard question for anything added here: *does this make the "3 need
you" screen more useful for one engineer with 12 services?*

## Deferred from Phase 0

- **Mutex on `clocktest.Fake`** — not goroutine-safe today. Needed when Phase 1's
  informers and poll loops drive the clock from more than one goroutine. Marked
  in-code with a `ponytail:` comment.
- **Real SQL tokeniser in the migration runner** — statements are split naively
  on `;`, which is fine for DDL. Needed the first time a migration contains a
  trigger body or a string literal with a semicolon.
- **Architecture test asserting the `integration` build tag** — a new integration
  test without the tag silently rejoins `make test` and slows the loop. Worth
  adding if that happens more than once. See `docs/adr/0001`.
- **Remaining `event.Type` and `event.Status` constants** — only the values a
  test exercises exist. The rest arrive with the adapters that emit them.
- **Contract, cluster and web CI jobs** — omitted until they have something to
  test. A job that passes on zero tests hides a breakage later.
- **Month partitioning / retention job for `events`** — CLAUDE.md §6 allows
  table-per-month or a `bucket` column. Single indexed table until retention
  actually hurts; 90 days of one engineer's 12 services is small.
- **Taint tracking in `TestNoSecretsInLogs`** — matches identifier names, so it
  catches `log.Printf("%s", token)` but not `string(tok[:8])`. A type-checker
  pass would be needed for the rest.
- **Shadowing resolution in `TestNoTimeNowOutsideMain`** — a local variable named
  `time` would fool it. Not worth a full type-check pass yet.

## Deferred to v2 (CLAUDE.md §10 — do not start early)

Team mode (Postgres, webhooks, multi-user, Helm) · Jenkins · GitLab · Sentry ·
Argo CD drift attribution · DORA metrics · pre-deploy risk gate · AI summaries
over the event graph with citations · auto-rollback behind a policy engine.

## Rejected outright

Login / SSO / sessions · multi-tenancy / RBAC / billing · webhook ingestion ·
Datadog · PagerDuty · confidence percentages on root cause · automatic rollback ·
Postgres / Redis / S3 / brokers · any consumer-facing feature.

Each is rejected for a specific reason in CLAUDE.md §10, not on taste. If one is
ever genuinely needed, it needs an ADR first.
