# ShipLens — Project Context for Claude Code

> Read this file completely before writing any code. It is the single source of
> truth for what this project is, what it is not, and how it must be built.
> If a request conflicts with the Constitution below, stop and say so.

---

## 1. What this is

**ShipLens is a local-first control plane for the engineer who maintains everything.**

A single binary that runs on a maintenance / DevOps engineer's own machine. It
auto-discovers the projects they are responsible for, pulls together events from
Git, CI, Kubernetes and metrics, and merges them into one timeline per project —
so that when something breaks, the answer to *"what changed?"* takes seconds
instead of forty-five minutes of tab-switching.

**One-line pitch:**
> One window showing every project you maintain — what changed, what's broken, and what to do about it.

**The screen that defines the product** (build toward this; if a feature does not
make this screen better, it is out of scope):

```
┌─────────────────────────────────────────────────────────────┐
│  ShipLens                          12 projects · 3 need you │
├─────────────────────────────────────────────────────────────┤
│  🔴  payments-api      prod      deployed 6m ago            │
│      restarts 14 · error rate 0.4% → 8.2%                   │
│      last change: "fix retry logic"  a81c92f  (you, 8m ago) │
│                                              [ Investigate ]│
│  🟡  auth-service      prod      CI failing on main         │
│  🟡  billing-worker    staging   drift from Git             │
│  🟢  frontend          prod      healthy · deployed 2d ago  │
└─────────────────────────────────────────────────────────────┘
```

## 2. Who it is for

**Primary persona — "the maintenance engineer."** One person responsible for
8–20 services. Uses `kubectl`, GitHub, some CI system, and Grafana daily. Will
never be given budget for Datadog. Wants situational awareness, not another SaaS
subscription.

**Explicit anti-personas.** Do not design for these:
- Multi-team enterprise platform buyers (that is Backstage / Cortex / Port)
- On-call responders needing 3 AM paging (a laptop tool cannot page; see §3.7)
- Consumer / end-user anything

## 3. The Constitution — non-negotiable rules

These exist because each one, if violated, quietly destroys the project. Do not
override them without an explicit, written decision recorded in `docs/adr/`.

### 3.1 Local-first, single binary
Ships as one static Go binary with the UI embedded (`embed.FS`) and SQLite for
storage. `shiplens` → opens `http://localhost:7777`. No Docker required, no
daemon, no cloud account, no external database.

### 3.2 No authentication in v1
The user is the person at the keyboard. **No login screen. No Google sign-in. No
sessions. No RBAC. No multi-tenancy.** Google OAuth authenticates *identity*; it
cannot authorize GitHub or Kubernetes, so it buys nothing here.

Bind to `127.0.0.1` only. Refuse to start on `0.0.0.0` unless
`--listen` is passed explicitly **and** a token is configured.

### 3.3 Discovery over configuration
Onboarding is a **scan of the machine**, not a form:

| Source | Read from | User effort |
|---|---|---|
| Kubernetes contexts | `~/.kube/config` | zero |
| Local repos + remotes | filesystem walk + `.git/config` | zero |
| Registry access | `~/.docker/config.json` | zero |
| CI system in use | `.github/workflows/`, `Jenkinsfile`, `.gitlab-ci.yml` | zero |
| GitHub API | OAuth **Device Flow** | one click + code |
| Prometheus | URL, or in-cluster service detection | paste a URL |
| Jenkins / Datadog | API token (no OAuth exists) | manual, unavoidable |

Never ask for a value the machine already knows. Discovery is read-only and must
never mutate a discovered file.

### 3.4 Polling is the primary transport, not a fallback
GitHub cannot POST to `localhost`. Therefore:
- **Poll** GitHub/GitLab/Jenkins with conditional requests (`ETag` /
  `If-None-Match`). Unchanged responses do not count against rate limits.
- **Watch** Kubernetes via `client-go` informers (push, instant, free).
- Back off polling for quiet projects; poll aggressively right after a deploy.
- Budget: ≤ 400 GitHub API calls/hour for 20 repos.

Webhooks are a **v2 / team-mode** feature. Do not build webhook ingestion now.

### 3.5 Evidence, never confidence scores
The correlation engine outputs a **ranked list of suspects with named evidence**.
It never emits `"Root cause: deploy #928, confidence 93%"` — that number cannot be
computed honestly, and two wrong answers destroys user trust permanently.

Correct output shape:
```
Suspicious changes in the 10 min before the error spike:
  1. deploy #928 · payments-api · 2m before · touched DB migration   [strong]
  2. flag `new_checkout` enabled · 4m before                          [medium]
  3. deploy #927 · auth-api · 8m before · config only                [weak]
```
Every strength label must be traceable to a named rule (see the
`correlation-evidence` skill).

### 3.6 Read-only by default; writes are opt-in and audited
Request read-only scopes. Any mutating action (rollback, scale, delete) requires:
per-project opt-in → explicit confirmation dialog → audit log row → visible undo path.
**No auto-rollback in v1.** An auto-rollback on a false positive *causes* the
outage it was meant to prevent.

### 3.7 Assume the laptop was asleep
The machine sleeps, goes offline, and is off at 3 AM. Therefore:
- Every source tracks `last_synced_at`; on startup, **backfill from that
  watermark** and rebuild the timeline.
- The UI shows staleness honestly (`synced 4h ago`), never fakes liveness.
- Positioning is *diagnosis and situational awareness*, not alerting. Users keep
  Alertmanager. Do not promise to catch incidents.

### 3.8 Secrets never touch a plaintext file
OS keychain first (macOS Keychain / Windows Credential Manager / libsecret).
Encrypted-file fallback (AES-GCM, key from `SHIPLENS_MASTER_KEY` or passphrase)
only when no keychain exists (containers, headless Linux). Never log a token, not
even truncated. Redact in error messages.

### 3.9 One canonical event model
Every integration normalizes to `core/event.Event` at the adapter boundary.
Nothing downstream of an adapter may know which vendor a fact came from. Adding
Jenkins must be "write one adapter + fixtures," never a change to the timeline,
correlation, or UI code.

### 3.10 TDD is mandatory
See §7. No production code without a failing test that motivated it. This is the
user's explicit requirement and it is enforced in CI.

## 4. Architecture — ports and adapters

Hexagonal architecture, chosen specifically because it makes TDD cheap: the
domain core is pure, so it needs no mocks, no network, no database, no clock.

```
                 ┌──────────────────────────────┐
   inbound  ───▶ │   internal/core  (PURE)      │ ◀─── outbound
   (api,          │  event · project · timeline │      (adapters:
   scheduler)     │  evidence · health · rules  │       github, k8s,
                 └──────────────┬───────────────┘       prom, sqlite)
                                │
                        internal/ports (interfaces)
```

**Package layout:**

```
cmd/shiplens/                 main; wires everything, the ONLY place with globals
internal/
  core/                       ← ZERO I/O. No net/http, no database/sql, no client-go.
    event/                    canonical Event, Type, Source, deterministic IDs
    project/                  Project aggregate, identity/matching rules
    timeline/                 merge, ordering, out-of-order + clock-skew handling
    evidence/                 correlation rules and ranking
    health/                   health state machine (healthy/degraded/failing)
    discovery/                pure logic: parse kubeconfig bytes → contexts, etc.
  ports/                      interfaces ONLY. Repository, SourceAdapter, Clock,
                              KeyStore, HTTPDoer, Notifier
  adapters/
    github/                   REST client + normalizer + device flow
    kubernetes/               informers → events
    prometheus/               range queries → metric facts
    gitlocal/                 filesystem repo scan
    jenkins/                  (phase 6)
  store/
    sqlite/                   implements ports.Repository
    migrations/               NNNN_name.up.sql / .down.sql
  secrets/                    keychain + encrypted-file KeyStore impls
  api/                        HTTP handlers; thin — no business logic
  scheduler/                  poll loops, backoff, backfill-on-wake
web/                          Next.js UI (built, then embedded)
test/
  fixtures/                   recorded real API payloads (redacted)
  golden/                     expected normalized output (.golden.json)
  e2e/                        kind-cluster end-to-end + fault injection
docs/
  adr/                        architecture decision records
```

**Dependency rule (enforced by test, see §7.6):** `internal/core` may import only
the standard library and other `core` packages. If a change requires `core` to
import an adapter, the design is wrong — invert it with a port.

## 5. The canonical event model

```go
package event

// ID is deterministic: sha256(source + ":" + sourceID)[:16].
// This IS the idempotency key. Re-ingesting the same source fact is a no-op.
type ID string

type Event struct {
    ID          ID
    Source      Source        // github | kubernetes | prometheus | git | jenkins
    SourceID    string        // vendor's own id — required, used for the hash
    Type        Type          // see below
    ProjectID   project.ID
    Environment string        // prod | staging | dev | ""

    OccurredAt  time.Time     // source-reported. UNRELIABLE across systems.
    IngestedAt  time.Time     // ours, monotonic-ish, always trustworthy

    Actor       string        // who caused it
    CommitSHA   string
    Version     string        // image tag / release
    Status      Status        // success | failure | in_progress | unknown
    DurationMS  int64

    Attributes  map[string]string  // vendor extras, never read by core logic
    RawRef      string             // path to stored raw payload for replay
}
```

**Event types (closed set — extend deliberately):**
```
commit.pushed      pr.opened        pr.merged
ci.started         ci.succeeded     ci.failed
deploy.started     deploy.succeeded deploy.failed      deploy.rolled_back
pod.crashed        pod.oom_killed   pod.restarted
rollout.progressing rollout.stalled
config.drifted
metric.anomaly
```

**Clock skew is a first-class concern.** GitHub, Jenkins, the cluster and
Prometheus disagree on the time. Rules:
- Store both `OccurredAt` and `IngestedAt`; never discard either.
- Never assume sub-second cross-source accuracy.
- Timeline ordering uses `OccurredAt` but tolerates ±30s ambiguity — events
  within the window are marked concurrent, not falsely ordered.
- `deploy.succeeded` arriving before `deploy.started` must not corrupt state.
  The project state machine accepts events in **any order**.

## 6. Storage

- **SQLite** (`modernc.org/sqlite`, pure Go — keeps the binary static and
  cross-compilable). WAL mode on.
- Migrations are numbered, forward-only in practice, with `.down.sql` for tests.
- `events` table partitioned by month via table-per-month or a `bucket` column +
  retention job. Raw payloads land on disk under `~/.shiplens/raw/`, not in the DB.
- Retention default: 90 days of events, 30 days of raw payloads. Configurable.
- The `ports.Repository` interface is the only way core touches storage.

## 7. TDD protocol — how Claude Code must work here

This project is built test-first. Not "tests eventually," not "tests after."
The loop below is the working unit; do not batch it.

### 7.1 The loop

```
1. RED     Write ONE failing test that names the behaviour you want.
           Run it. SEE IT FAIL. Confirm it fails for the RIGHT reason
           (assertion failure, not a compile error or typo).
2. GREEN   Write the minimum code to pass. Ugly is fine here.
           Run the test. See it pass. Run the package suite.
3. REFACTOR Clean up with tests green. Re-run. Commit.
```

**Rules:**
- Never write production code that no failing test demanded.
- One test at a time. Do not write six tests then implement.
- If a test passes the moment you write it, it is testing nothing — delete or fix it.
- Every bug fix begins with a **failing regression test** that reproduces it.
- Do not modify a test to make failing code pass. Fix the code, or state
  explicitly that the test's expectation was wrong and why.

### 7.2 Test naming — tests are the spec
`Test<Unit>_<Condition>_<ExpectedOutcome>`

```go
func TestRankEvidence_DeployInsideWindow_RanksAboveOlderDeploy(t *testing.T)
func TestTimeline_DeploySucceededBeforeStarted_DoesNotCorruptState(t *testing.T)
func TestNormalize_WorkflowRunWithNullConclusion_MapsToInProgress(t *testing.T)
func TestDeviceFlow_SlowDownResponse_IncreasesPollInterval(t *testing.T)
```
Reading the test names in a package should read as that package's requirements.

### 7.3 The five test layers

| Layer | Scope | Tooling | Speed | Coverage floor |
|---|---|---|---|---|
| **Unit** | `internal/core/**` — pure functions | `go test`, table-driven | <1s total | **90%** |
| **Contract** | adapters vs recorded fixtures → golden files | `httptest` + `testdata/` | <5s | **80%** |
| **Integration** | repository vs real SQLite, migrations up/down | temp file DB | <30s | 75% |
| **Cluster** | k8s adapter vs `envtest` or fake clientset | `envtest` | <60s | 70% |
| **E2E** | kind cluster, fault injection, full loop | `kind` + harness | minutes | n/a |

Overall gate: **80%**. Core gate: **90%**. CI fails below either.

### 7.4 Determinism rules (these prevent 90% of flaky tests)
- **Never call `time.Now()` outside `main`.** Inject `ports.Clock`. Tests use a
  fake clock they control.
- **Never call `rand` or generate UUIDs in core.** IDs are deterministic hashes.
- **No `time.Sleep` in tests.** Use the fake clock, channels, or `synctest`.
- **No live network in unit/contract tests.** CI runs with network disabled for
  those jobs; a test that needs the internet will fail loudly.
- Table-driven tests everywhere; each case gets a `name` and `t.Run`.
- Use `t.TempDir()`, never a hardcoded path.
- Run `-race` on every CI run. Informers and poll loops are concurrent — races
  are real here, not theoretical.

### 7.5 Mocking policy — don't mock what you don't own
Never mock `*github.Client` or `kubernetes.Interface` directly. Instead:
- Wrap the vendor behind a **port** you own; fake the port in core tests.
- Test the adapter itself against **recorded real payloads** in `test/fixtures/`,
  asserting against **golden files**. Regenerate with `go test ./... -update`.
- Fixtures must be real captured responses (redacted), never hand-written JSON —
  hand-written fixtures encode your assumptions, not the vendor's behaviour.

### 7.6 Architecture tests
Write these once, early; they enforce the Constitution mechanically:
```go
func TestCore_HasNoIOImports(t *testing.T)         // core imports ⊆ stdlib+core
func TestPorts_ContainOnlyInterfaces(t *testing.T)
func TestNoTimeNowOutsideMain(t *testing.T)        // AST scan
func TestNoSecretsInLogs(t *testing.T)             // AST scan for token vars in log calls
```

### 7.7 The fault-injection harness — build it in Phase 1, not Phase 5
`test/e2e/inject/` must be able to produce, on demand, against a kind cluster:
- a CrashLoopBackOff deploy (bad env var)
- an OOMKill (memory hog + low limit)
- a latency regression
- a 500-error regression
- silent config drift (`kubectl patch` outside Git)
- a stalled rollout (unschedulable pod)

You will run this hundreds of times. It is simultaneously your dev fixture
source, your E2E suite, your evaluation methodology, and your demo. **Not having
realistic data to develop against is the #1 reason this kind of project dies.**

Also build `shiplens demo --seed` — a synthetic org with realistic history, so
the UI is never developed against an empty database.

### 7.8 Commands
```
make test            # unit + contract  (fast; run constantly)
make test-integration
make test-cluster    # needs envtest binaries
make test-e2e        # needs kind
make lint            # golangci-lint + gofumpt
make cover           # coverage report + gate enforcement
make run             # go run with demo seed
make build           # embed web, build binary
```

## 8. CI/CD

`.github/workflows/ci.yml` — every job must be green before merge:

| Job | Runs | Blocking |
|---|---|---|
| `lint` | golangci-lint, gofumpt, `go vet` | yes |
| `unit` | `go test -race -short ./...` + coverage gate | yes |
| `contract` | adapter golden tests, **network disabled** | yes |
| `integration` | SQLite migrations up→down→up, repository suite | yes |
| `arch` | Constitution enforcement tests (§7.6) | yes |
| `web` | vitest + `tsc --noEmit` + Playwright smoke | yes |
| `cluster` | envtest k8s adapter suite | yes |
| `e2e` | kind + fault injection (nightly + `run-e2e` label) | no on PR |
| `build` | goreleaser snapshot, linux/darwin × amd64/arm64 | yes |

Release: tag `vX.Y.Z` → goreleaser → GitHub Release with checksums + Homebrew tap
+ multi-arch Docker image.

**Non-negotiable:** cross-compile for `darwin/arm64`. Half the audience is on
Apple Silicon. Verified in the build job.

## 9. Build phases

Full detail with acceptance criteria in **`docs/ROADMAP.md`**. Summary:

| Phase | Delivers | Demo at the end |
|---|---|---|
| 0 | Skeleton, CI, SQLite, event model, arch tests, fault harness | `make test` green in CI |
| 1 | Discovery + Kubernetes watch | Detects your clusters and repos; live pod health |
| 2 | GitHub via device flow + polling | Commits, PRs, Actions runs attached to projects |
| 3 | Unified timeline | One ordered story per project across sources |
| 4 | Evidence engine + overview screen | "3 need you" screen; ranked suspects for a failure |
| 5 | Actions + audit log + Prometheus | Manual rollback with confirmation; error-rate signal |
| 6 | Evaluation + polish | 20 injected failures; MTTD/MTTR table vs baseline |

**Phase gate rule:** do not start phase N+1 until phase N's acceptance criteria
pass in CI *and* you have personally used the result for a day. See the
`phase-gate` skill.

## 10. Anti-goals — do not build these

Refuse politely and point here if asked to add any of these before v2:

- ❌ Login, sessions, Google/SSO sign-in, users table
- ❌ Multi-tenancy, organizations, teams, RBAC, billing
- ❌ Webhook ingestion (needs a public URL; v2 team mode only)
- ❌ Datadog integration (requires a paid subscription; Prometheus instead)
- ❌ PagerDuty / paging (a laptop cannot page; Alertmanager instead)
- ❌ Confidence percentages on root cause (§3.5)
- ❌ Automatic rollback (§3.6)
- ❌ AI summaries (v2, and only over data already in the event graph, with
  citations to the underlying events — never generating uncited claims)
- ❌ Postgres, Redis, S3, message brokers, Lambda, EventBridge
- ❌ A second Git provider before the first one is genuinely solid
- ❌ Any consumer-facing feature

**Scope-guard question for every new idea:** *does this make the "3 need you"
screen more useful for one engineer with 12 services?* If no → `docs/BACKLOG.md`.

## 11. Working agreements for Claude Code

- **Small commits.** One behaviour per commit, message states the behaviour.
- **Ask before inventing.** If a requirement is ambiguous, ask rather than
  guessing and building the wrong thing for two hours.
- **Record decisions.** Anything non-obvious → `docs/adr/NNNN-title.md`
  (context / decision / consequences). Especially Constitution deviations.
- **Never commit a skipped or commented-out test.** Fix it or delete it with a
  note in the commit message.
- **Never weaken a coverage gate to get CI green.**
- **Redact aggressively.** Before committing a fixture, strip tokens, emails,
  internal hostnames, and org names.
- **Prefer deleting code.** The finished product is small. Breadth kills this
  project; depth is what makes it good.

## 12. Glossary

- **Project** — one deployable unit ShipLens tracks (usually repo + service +
  environment). The user's mental unit of ownership.
- **Source** — an integration producing events (github, kubernetes, …).
- **Adapter** — code translating one Source's payloads into canonical Events.
- **Timeline** — ordered merge of all events for a project.
- **Evidence** — a named rule linking a symptom to a suspect change, with a
  strength label (strong / medium / weak) and human-readable reason.
- **Drift** — live cluster state differing from what Git declares.
- **Backfill** — catching up from `last_synced_at` after the machine was asleep.
- **Watermark** — per-source `last_synced_at` cursor.
