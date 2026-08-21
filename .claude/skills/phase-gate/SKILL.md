---
name: phase-gate
description: The scope guard and phase-completion checklist for ShipLens. Use this skill whenever a new feature idea comes up, whenever you are asked to add an integration or capability not in the current phase, whenever you are about to declare a phase finished, or whenever the work starts feeling broad rather than deep. Scope creep is the single most likely cause of this project failing — run every new idea through this skill before building it.
---

# Phase Gate & Scope Guard

Two jobs: stop the project from sprawling, and define what "done" means.

## Part 1 — The scope guard

Run every new idea through this before writing a line of code.

### The one question

> **Does this make the "3 need you" overview screen more useful for one engineer
> maintaining 12 services?**

If no → append to `docs/BACKLOG.md` with a one-line rationale and move on. Do not
start it. Do not "just quickly add it."

### Automatic rejections (see CLAUDE.md §10)

Refuse these regardless of how they are framed, and point at the Constitution:

- Login / Google sign-in / sessions / users table
- Multi-tenancy, organizations, teams, RBAC, billing
- Webhook ingestion (needs a public URL — v2 team mode)
- Datadog (paid subscription required — use Prometheus)
- PagerDuty / paging (a laptop cannot page — use Alertmanager)
- Confidence percentages on root cause
- Automatic rollback
- AI summaries before Phase 6
- Postgres / Redis / S3 / message brokers / Lambda
- A second Git provider before the first is genuinely solid

If the user insists on one of these, do not silently comply and do not silently
refuse: explain the specific cost (what it breaks, what it delays), and if they
still want it, record an ADR in `docs/adr/` before building.

### The "one more integration" trap

Adding integration #4 always feels productive and is almost always the wrong
move. Three integrations that work perfectly beat ten that half-work — every
integration is permanent maintenance, and users judge you on the worst one.

Before adding any new source, all of these must be true:
- [ ] Existing adapters have zero known bugs
- [ ] You have personally used the tool for a week
- [ ] Someone actually asked for the new source
- [ ] It requires no changes outside `internal/adapters/<name>/`

### Depth alternatives

When tempted to add breadth, do one of these instead — they are almost always
worth more:

- Make discovery find 5% more projects correctly
- Make one evidence rule sharper against the failure corpus
- Cut cold-start time
- Improve one error message so it says what to actually do
- Delete a feature nobody uses

## Part 2 — Phase completion

A phase is done when **all three** hold. Not two.

### 1. Acceptance criteria pass in CI
Every checkbox in that phase's `docs/ROADMAP.md` section, verified by an
automated test where possible — not by manual inspection.

### 2. You have used it yourself for a full day
Run the binary against your own real projects during normal work. This catches
what tests never will: slow screens, wrong defaults, confusing labels, a
discovery scan that misses your main repo, staleness that reads as liveness.

Write down every friction point. Fix the top three before moving on.

### 3. The demo works from a cold start

```bash
rm -rf ~/.shiplens/
./shiplens
```

Then perform that phase's demo end-to-end without touching config, without a
workaround, and without explaining anything away. If you catch yourself saying
"you just have to ignore that bit" — the phase is not done.

## Exit checklist

- [ ] All ROADMAP acceptance criteria green in CI
- [ ] `make test`, `make lint`, `make cover` all pass
- [ ] Coverage gates met without being lowered (core 90%, overall 80%)
- [ ] No `t.Skip`, no commented-out tests, no TODO that blocks correctness
- [ ] Cold-start demo performed successfully
- [ ] Used personally for a day; top three friction points fixed
- [ ] Non-obvious decisions recorded in `docs/adr/`
- [ ] `docs/BACKLOG.md` updated with everything deferred
- [ ] Tagged `v0.<phase>.0`

## Part 3 — When you are behind schedule

Cut in this order. Never improvise the priority under pressure:

1. **Cut breadth first** — fewer integrations, fewer evidence rules, fewer screens.
2. **Cut polish second** — plainer UI, fewer states, less animation.
3. **Never cut the evaluation** (Phase 6). The measured results are what turn
   this from "a tool I built" into "a system I built and validated," and it is
   the part reviewers and interviewers actually probe.
4. **Never cut the tests.** Cutting tests does not save time on a project this
   size — it converts a week of steady progress into three weeks of debugging.

If you must ship less, ship **one workflow that works perfectly**:

> deploy → failure → correlate → evidence → rollback

That single loop, done well, is a complete and genuinely impressive project.
Everything else is optional.
