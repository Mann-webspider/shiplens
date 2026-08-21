---
name: event-adapter
description: The procedure for adding or changing any integration that produces events — GitHub, Kubernetes, Prometheus, Jenkins, GitLab, Sentry, Argo CD, or any new source. Use this skill whenever you are wiring up a new tool, writing a normalizer, capturing API fixtures, or touching anything under internal/adapters/. Adding an integration must never require changes to timeline, evidence, or UI code — this skill explains how to keep that true.
---

# Adding an Event Adapter

An adapter translates one vendor's reality into ShipLens's canonical
`core/event.Event`. Nothing downstream may know which vendor a fact came from.

## Structure

```
internal/adapters/<name>/
  client.go        transport: auth, pagination, ETag/conditional requests, backoff
  normalize.go     PURE: vendor payload → []event.Event.  No I/O here.
  normalize_test.go golden tests
  poll.go          scheduling, watermark handling, backfill
  testdata/
    fixtures/      real captured responses, REDACTED
    golden/        expected normalized output (.golden.json)
```

**`normalize.go` must be pure.** Bytes/struct in, `[]event.Event` out. No HTTP,
no clock, no database. This is what makes the adapter testable without a network.

## Procedure

### Step 1 — capture real fixtures first

Never hand-write a fixture. Hand-written JSON encodes *your assumptions*, not the
vendor's actual behaviour, and vendors are consistently weirder than you expect
(nulls where you expect strings, `conclusion: null` on in-progress runs,
timestamps in three different formats).

```bash
# example: capture a GitHub Actions run
gh api /repos/OWNER/REPO/actions/runs?per_page=3 > \
  internal/adapters/github/testdata/fixtures/workflow_runs.json
```

Then **redact**: tokens, emails, internal hostnames, org names, private repo
names. Add a fixture-scan test so a leaked secret fails CI:

```go
func TestFixtures_ContainNoSecrets(t *testing.T)  // scans for ghp_, ghs_, AKIA, "Bearer ", @-emails
```

Capture the awkward cases deliberately:
- an in-progress run (null conclusion)
- a cancelled run, a timed-out run, a re-run
- a paginated response and its `Link` header
- a 304 Not Modified
- a rate-limit response with `Retry-After`
- an empty result set

### Step 2 — write the failing golden test

```go
func TestNormalize_WorkflowRuns(t *testing.T) {
    for _, name := range []string{
        "workflow_run_success", "workflow_run_in_progress",
        "workflow_run_cancelled", "workflow_run_rerun",
    } {
        t.Run(name, func(t *testing.T) {
            in := readFixture(t, name+".json")
            got, err := Normalize(in)
            if err != nil { t.Fatal(err) }
            assertGolden(t, name+".golden.json", got)
        })
    }
}
```

`assertGolden` writes the file when `-update` is passed, compares otherwise:

```bash
go test ./internal/adapters/github -run TestNormalize -update
```

**Always read the generated golden file before committing it.** `-update` will
happily bless wrong output. The golden file is your assertion; review it like code.

### Step 3 — make it pass, then handle the edges

Required behaviours for every adapter — each needs its own test:

| Behaviour | Test name pattern |
|---|---|
| Deterministic IDs | `TestNormalize_SamePayloadTwice_ProducesSameEventIDs` |
| Idempotent re-ingest | `TestNormalize_ReRunOfSameJob_ReusesEventID` |
| Unknown enum values | `TestNormalize_UnknownStatusString_MapsToUnknownNotError` |
| Missing optional fields | `TestNormalize_NullConclusion_MapsToInProgress` |
| Timestamps | `TestNormalize_TimestampsParsedAsUTC` |
| Malformed input | `TestNormalize_TruncatedJSON_ReturnsErrorNotPanic` |
| No secret leakage | `TestNormalize_TokenNeverAppearsInEventAttributes` |

**Forward compatibility rule:** an unrecognised status, event type, or field must
degrade to `unknown` and keep the event, never drop it and never error. Vendors
add enum values without warning.

### Step 4 — transport layer (`client.go`)

For **polling** sources (GitHub, GitLab, Jenkins), these are mandatory:

- **Conditional requests.** Store `ETag` per endpoint; send `If-None-Match`;
  treat `304` as "no change" without parsing. On GitHub, 304s do not consume
  rate budget — this is what keeps you under the limit.
- **Rate-limit awareness.** Read `X-RateLimit-Remaining`; back off below 20%.
  Honour `Retry-After` on secondary limits.
- **Adaptive interval.** Poll a project every 30s for 5 minutes after a deploy,
  then decay to 5 minutes when quiet.
- **Watermark + backfill.** Persist `last_synced_at` per (project, source).
  On startup fetch everything since the watermark. Resume correctly if killed
  mid-backfill.
- **Bounded pagination.** Cap pages per cycle so one busy repo cannot starve the
  others.

Tests use `httptest.Server` replaying fixtures — never the real API:

```go
func TestPoll_UnchangedResource_SendsIfNoneMatchAndSkipsParsing(t *testing.T)
func TestPoll_RateLimitBelowThreshold_IncreasesInterval(t *testing.T)
func TestBackfill_InterruptedMidway_ResumesFromWatermark(t *testing.T)
```

For **watch** sources (Kubernetes), test with `fake.NewSimpleClientset` for logic
and `envtest` for real API-server behaviour. Assert that informer resyncs do not
produce duplicate events.

### Step 5 — wire it up

Register the adapter in `cmd/shiplens`. **If this step required you to change
`core/timeline`, `core/evidence`, or the UI, the abstraction leaked** — the
canonical event model is not carrying enough, or the adapter is emitting
vendor-shaped data. Fix the adapter, not the downstream code.

## Auth by source — what is actually possible

| Source | Mechanism | Notes |
|---|---|---|
| Kubernetes | existing kubeconfig | zero setup — never prompt |
| Local Git | filesystem | zero setup |
| GitHub | **OAuth Device Flow** | no client secret needed; correct for a local binary |
| GitLab | Device Flow or PKCE | |
| Prometheus | URL (+ optional basic auth) | detect in-cluster service if possible |
| Sentry | auth token | self-hosted is free |
| Jenkins | API token | **no OAuth exists** — manual is unavoidable, say so in the UI |
| Datadog | API + App key | paid; not supported — Prometheus instead |

Never embed a client secret in the binary; it is public the moment you ship it.
Offer "bring your own OAuth app" for enterprise/self-hosted instances.

## Checklist before merging an adapter

- [ ] `normalize.go` has zero I/O imports
- [ ] Fixtures are real captures, redacted, secret-scan test passing
- [ ] Golden files reviewed by eye, not just regenerated
- [ ] Unknown/missing/malformed inputs covered
- [ ] Deterministic, idempotent event IDs
- [ ] ETag / rate-limit / backoff tested (polling sources)
- [ ] Watermark and interrupted-backfill tested
- [ ] Zero changes to timeline, evidence, or UI code
- [ ] All tests pass with networking disabled
