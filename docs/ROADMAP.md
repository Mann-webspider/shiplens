# ShipLens Roadmap

Every phase has: **goal → tickets (test-first) → acceptance criteria → demo**.
A phase is done only when acceptance criteria pass in CI *and* you have used the
result yourself for a day. See the `phase-gate` skill.

Rough calendar assumes one person, ~15 h/week, 14 weeks.

---

## Phase 0 — Skeleton & test infrastructure (Week 1–2)

**Goal:** make the TDD loop fast and the Constitution mechanically enforced,
before any feature exists.

### Tickets
1. Go module, `Makefile`, `golangci-lint` config, `gofumpt`.
2. `internal/core/event` — `Event`, `Type`, `Source`, `Status`.
   - *First test:* `TestNewID_SameSourceAndSourceID_ProducesSameID`
   - *Then:* `TestNewID_DifferentSource_ProducesDifferentID`
3. `ports.Clock` + `clocktest.Fake`.
   - `TestFakeClock_Advance_MovesNow`
4. SQLite store + migration runner.
   - `TestMigrations_UpThenDownThenUp_LeavesSchemaIdentical`
   - `TestRepository_SaveEventTwice_StoresOne` (idempotency via deterministic ID)
5. Architecture tests (CLAUDE.md §7.6) — all four.
6. CI workflow: lint, unit, integration, arch, build. Coverage gates wired.
7. `test/e2e/inject/` harness skeleton + `kind` cluster bootstrap script.
8. `shiplens demo --seed` generating synthetic projects/events.

### Acceptance
- [ ] `make test` runs in **under 5 seconds**
- [ ] CI green on a PR, all gates enforced
- [ ] `TestCore_HasNoIOImports` genuinely fails when you add `net/http` to core
      (prove it, then revert)
- [ ] `kind create` + inject a CrashLoop pod works from one command
- [ ] Coverage gate demonstrably fails a PR when a function is untested

**Demo:** a green CI run and a deliberately-broken PR that CI rejects.

---

## Phase 1 — Discovery & Kubernetes (Week 3–5)

**Goal:** first run scans the machine, finds real projects, shows live health.
This is the "magic moment" — get it right.

### Tickets
1. `core/discovery` — **pure** parsers (bytes in, structs out):
   - `TestParseKubeconfig_MultipleContexts_ReturnsAllWithCurrentMarked`
   - `TestParseKubeconfig_Malformed_ReturnsErrorNotPanic`
   - `TestDetectCISystem_GithubWorkflowsDir_ReturnsGitHubActions`
   - `TestDetectCISystem_JenkinsfileAndWorkflows_ReturnsBoth`
2. `adapters/gitlocal` — walk configured roots, read `.git/config`, extract
   remotes. Skip `node_modules`, `vendor`, `.terraform`; respect depth limit.
   - `TestScan_RepoWithMultipleRemotes_PrefersOrigin`
   - `TestScan_DeeplyNestedNodeModules_IsSkipped`
3. `core/project` — identity + matching. **This is the subtle part:** deciding
   that repo `x`, k8s Deployment `x-api` in ns `prod`, and image `ghcr.io/o/x`
   are one Project.
   - `TestMatch_DeploymentLabelAppEqualsRepoName_Matches`
   - `TestMatch_ImageRepoMatchesGitRemote_Matches`
   - `TestMatch_AmbiguousCandidates_ReturnsUnresolvedForUserChoice`
4. `adapters/kubernetes` — informers on Deployment / ReplicaSet / Pod / Event →
   canonical events. Test with `fake.NewSimpleClientset` first, `envtest` after.
   - `TestNormalize_PodCrashLoopBackOff_EmitsPodCrashed`
   - `TestNormalize_ContainerOOMKilled_EmitsPodOOMKilled`
   - `TestNormalize_RolloutStuckPastProgressDeadline_EmitsRolloutStalled`
   - `TestInformer_ResyncDoesNotDuplicateEvents`
5. `core/health` — state machine: healthy / degraded / failing / unknown.
   - `TestHealth_ThreeRestartsInFiveMinutes_BecomesDegraded`
   - `TestHealth_EventsArrivingOutOfOrder_ConvergesToSameState`
6. Onboarding UI: the scan screen, import all / choose.
7. Read-only enforcement test: `TestDiscovery_NeverWritesToScannedPaths`.

### Acceptance
- [ ] Fresh run on your real machine finds ≥ 80% of your actual projects
- [ ] Zero manual configuration to reach a populated project list
- [ ] Injected CrashLoop appears in the UI within 10 seconds
- [ ] Nothing under `~/.kube` or any repo is modified (verified by test + `stat`)

**Demo:** delete `~/.shiplens/`, run the binary, watch it discover everything,
then `kubectl` a broken pod and watch it turn red live.

---

## Phase 2 — GitHub (Week 6–8)

**Goal:** commits, PRs and Actions runs attached to the right projects, without
webhooks and without pasting tokens.

### Tickets
1. **OAuth Device Flow.**
   - `TestDeviceFlow_AuthorizationPending_KeepsPolling`
   - `TestDeviceFlow_SlowDown_IncreasesInterval`
   - `TestDeviceFlow_ExpiredToken_ReturnsActionableError`
   - `TestDeviceFlow_TokenNeverAppearsInLogs`
2. `secrets` KeyStore: keychain impl + AES-GCM file impl behind one port.
   - `TestFileKeyStore_WrongPassphrase_FailsWithoutLeakingCiphertext`
   - `TestKeyStore_RoundTrip` (run against both impls via a shared suite)
3. Conditional-request polling with ETag cache.
   - `TestPoll_UnchangedResource_Sends IfNoneMatch_AndSkipsParsing`
   - `TestPoll_304Response_DoesNotConsumeRateBudget`
   - `TestPoll_RateLimitRemainingLow_BacksOff`
   - `TestPoll_SecondaryRateLimit_RespectsRetryAfter`
4. Normalizers → canonical events, golden-file tested against real captured
   payloads (`workflow_run`, `check_run`, `deployment_status`, `push`, `pull_request`).
   - `TestNormalize_WorkflowRunNullConclusion_MapsToInProgress`
   - `TestNormalize_RerunWorkflow_ReusesSameEventID`
5. Backfill on wake from watermark.
   - `TestBackfill_GapOfThreeDays_FetchesAllMissedRuns`
   - `TestBackfill_InterruptedMidway_ResumesFromWatermark`
6. Bring-your-own OAuth app fallback (for corporate GitHub Enterprise).

### Acceptance
- [ ] Connect GitHub in one click + one code paste, no token typed
- [ ] 20 repos polled for an hour stays under 400 API calls (measured, logged)
- [ ] Kill the process mid-backfill; restart; no duplicate or missing events
- [ ] All adapter tests pass with **network disabled**

**Demo:** connect GitHub, push a commit, watch the CI run appear and progress.

---

## Phase 3 — The unified timeline (Week 9)

**Goal:** one ordered story per project, robust to skew and disorder.

### Tickets
1. `core/timeline` merge + ordering.
   - `TestMerge_EventsWithin30s_MarkedConcurrentNotOrdered`
   - `TestMerge_SucceededBeforeStarted_ProducesValidTimeline`
   - `TestMerge_DuplicateEventID_AppearsOnce`
   - `TestMerge_SourceClockAheadByFiveMinutes_DoesNotReorderPastDeploy`
2. Deploy grouping: commit → CI run → image → rollout → outcome as one unit.
   - `TestGroup_CommitToRollout_LinksViaImageTag`
   - `TestGroup_ImageTagMissing_FallsBackToTemporalProximity`
3. Timeline UI with expandable event detail + raw payload viewer.

### Acceptance
- [ ] Replaying stored raw payloads reproduces an identical timeline (determinism)
- [ ] A real deploy of yours renders as one coherent group, not scattered rows

**Demo:** point at a real deploy; the whole commit→cluster story in one column.

---

## Phase 4 — Evidence engine & the overview screen (Week 10–11)

**Goal:** the screen from CLAUDE.md §1, plus ranked suspects for any failure.

### Tickets
1. `core/evidence` rules — each rule is a pure function, each gets tests. See the
   `correlation-evidence` skill for the required shape.
   - `TestRule_DeployWithinWindow_StrongWhenUnderTwoMinutes`
   - `TestRule_DeployTouchedMigration_UpgradesStrength`
   - `TestRule_ConfigOnlyChange_RanksWeak`
   - `TestRule_NoChangeInWindow_ReturnsEmptyNotSpeculation`
2. Ranking + stable tie-breaking.
   - `TestRank_EqualStrength_OrdersByRecencyDeterministically`
3. **Explicit anti-test:** `TestEvidence_OutputNeverContainsConfidencePercentage`
4. "Needs attention" scoring across projects (what surfaces to the top).
   - `TestAttention_HealthyProjectDeployedLongAgo_RanksLast`
   - `TestAttention_FailingProdOutranksFailingStaging`
5. The overview screen + Investigate drill-down.

### Acceptance
- [ ] For 10 injected failures, the true cause is in the top 2 suspects **≥ 8 times**
- [ ] Never asserts a cause when the evidence window is empty
- [ ] Overview screen renders 20 projects in under 200 ms

**Demo:** inject a bad deploy; open ShipLens; the cause is sitting at the top
with its evidence listed.

---

## Phase 5 — Actions, audit, metrics (Week 12)

**Goal:** close the loop — see it, then fix it — safely.

### Tickets
1. `adapters/prometheus` range queries → error rate / p95 / restart facts.
   - `TestQuery_NoDataForWindow_ReturnsUnknownNotZero` ← important: absence of
     data is not "0% errors"
   - `TestQuery_CounterReset_HandledByRate`
2. Manual rollback, two strategies:
   - GitOps project → open/commit a `git revert` (respects Git as source of truth)
   - Non-GitOps → `kubectl rollout undo`
   - `TestRollback_RequiresExplicitConfirmationToken`
   - `TestRollback_ProjectNotOptedIn_Refuses`
   - `TestRollback_WritesAuditRowBeforeExecuting`
   - `TestRollback_TargetChangedSinceRead_Aborts` (optimistic concurrency)
3. Append-only audit log + UI.
   - `TestAudit_LogIsAppendOnly_UpdateAndDeleteRejected`
4. Staleness indicators everywhere data is shown.

### Acceptance
- [ ] Rollback impossible without opt-in + confirmation, proven by test
- [ ] Every mutating action produces an audit row, proven by a table-driven test
      over all action handlers
- [ ] Prometheus down → UI degrades gracefully, never shows fake zeros

**Demo:** bad deploy → red → Investigate → evidence → Rollback → green, with the
audit trail shown afterward.

---

## Phase 6 — Evaluation & release (Week 13–14)

**Goal:** the results chapter and a real v0.1.0 release.

### Tickets
1. Run the harness: **20–30 injected failures**, each measured twice — once with
   ShipLens, once with only `kubectl` + GitHub tabs (time yourself honestly, or
   better, get 2–3 classmates to do it blind).
2. Results table:

   | Metric | Baseline (kubectl + tabs) | ShipLens |
   |---|---|---|
   | Median time to identify cause | | |
   | Failures where cause was found | | |
   | Time to first useful signal | | |
   | Tool switches per investigation | | |
   | False leads followed | | |

3. Cross-compile release: darwin/arm64, darwin/amd64, linux/amd64, linux/arm64.
4. Homebrew tap + `curl | sh` installer + Docker image with `~/.kube` mount docs.
5. README with the overview screenshot **above the fold**.

### Acceptance
- [ ] Fresh machine → installed and showing real data in under 2 minutes
- [ ] Results table shows a measurable improvement with an honest methodology
      section (including where it *didn't* help)
- [ ] `docs/adr/` explains every Constitution deviation

**Demo:** the full killer flow plus the numbers.

---

## v2 backlog (do not start early)

Team mode (`--mode=team`: Postgres, webhooks, multi-user, Helm chart, KEDA
queue-depth autoscaling, leader-elected scheduler) · Jenkins · GitLab · Sentry ·
Argo CD drift attribution · DORA metrics · pre-deploy risk gate as a PR check ·
AI summaries over the event graph with citations · auto-rollback behind a policy
engine with kill switch and rate limit.

Each of these is roughly one adapter + fixtures once Phase 3 exists. That is the
payoff of the canonical event model — and the reason not to build them now.
