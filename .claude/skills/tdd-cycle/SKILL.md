---
name: tdd-cycle
description: The mandatory red-green-refactor loop for this repository. Use this skill EVERY time you are about to write, change, or fix any production code in ShipLens — including small changes, "obvious" fixes, and bug fixes. If you are about to type code into a non-_test.go file and you cannot name the failing test that demanded it, stop and load this skill first.
---

# TDD Cycle

This repository is built test-first. This skill is the working unit. Do not batch
it, do not skip stages, do not reorder them.

## The loop

### 1. RED — write one failing test

- Write **exactly one** test for **one** behaviour.
- Name it as a specification: `Test<Unit>_<Condition>_<ExpectedOutcome>`.
- Run it: `go test ./path/to/pkg -run TestName -v`
- **Read the failure output.** Confirm it fails for the *right* reason — an
  assertion mismatch, not a compile error, typo, or missing import.
- If it fails to compile, that is acceptable *only* as the first step of a new
  package; add the minimal type/signature stub and get to a real assertion
  failure before moving on.

**Stop conditions:**
- Test passes immediately → it asserts nothing real. Fix or delete it.
- You wrote three tests before implementing → delete two, do them after.

### 2. GREEN — minimum code to pass

- Write the smallest change that makes this one test pass. Hardcoding a return
  value is legitimate here if only one case exists — the next test will force
  generalisation.
- Run the single test. Then run the package: `go test ./path/to/pkg`
- Do not add features, error handling, or logging that no test requires yet.

### 3. REFACTOR — clean with tests green

- Rename, extract, simplify. Re-run the package after each change.
- Run `make test` before committing.
- Commit: one behaviour, message states the behaviour
  (`timeline: treat events within 30s as concurrent`).

## Non-negotiables

| Rule | Why |
|---|---|
| Never write production code no failing test demanded | It is untested by construction |
| Never edit a test to make failing code pass | Unless the expectation was genuinely wrong — then say so explicitly in the commit message |
| Every bug fix starts with a failing regression test | Otherwise it will regress |
| Never commit `t.Skip` or commented-out tests | Fix or delete |
| Never lower a coverage gate to get CI green | Write the test |

## Determinism rules

- **No `time.Now()` outside `cmd/`.** Inject `ports.Clock`; tests use
  `clocktest.Fake` and advance it explicitly.
- **No `time.Sleep` in tests.** Use the fake clock, channels, or `synctest`.
- **No live network** in unit or contract tests — CI runs those jobs with
  networking disabled.
- **No randomness in core.** Event IDs are deterministic hashes.
- Use `t.TempDir()`; never a hardcoded path.
- Concurrency changes must pass `go test -race`.

## Table-driven test shape (default)

```go
func TestHealth_RestartBursts(t *testing.T) {
    tests := []struct {
        name     string
        restarts []time.Duration // offsets from t0
        want     health.State
    }{
        {"single restart stays healthy", []time.Duration{0}, health.Healthy},
        {"three in five minutes degrades", []time.Duration{0, 2 * time.Minute, 4 * time.Minute}, health.Degraded},
        {"three spread over an hour stays healthy", []time.Duration{0, 30 * time.Minute, 55 * time.Minute}, health.Healthy},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            clk := clocktest.New(t0)
            h := health.New(clk)
            for _, d := range tt.restarts {
                clk.Set(t0.Add(d))
                h.Observe(event.PodRestarted)
            }
            if got := h.State(); got != tt.want {
                t.Errorf("State() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

## Which layer does this test belong to?

| If the code… | Test layer | Location |
|---|---|---|
| is pure logic, no I/O | **unit** | next to the code in `internal/core/**` |
| translates a vendor payload | **contract** (golden files) | `adapters/<name>/*_test.go` + `test/fixtures/` |
| touches SQLite | **integration** | `store/sqlite/*_test.go`, `-short` skips it |
| talks to the Kubernetes API | **cluster** | `envtest` or `fake.NewSimpleClientset` |
| spans the whole system | **e2e** | `test/e2e/` |

If a piece of logic is hard to unit test, that is a **design signal**: it has I/O
mixed into it. Extract the pure part into `core` and put the I/O behind a port.

## Mocking policy

Never mock a type you do not own (`*github.Client`, `kubernetes.Interface`).
Instead: define a narrow port you own, fake the port in core tests, and test the
adapter against **recorded real payloads**. See the `event-adapter` skill.

## Before you say a task is done

- [ ] Every new behaviour has a test that failed before the code existed
- [ ] `make test` green
- [ ] `make lint` green
- [ ] `go test -race ./...` green if concurrency was touched
- [ ] Coverage gates still met (`make cover`)
- [ ] No skipped tests, no debug prints, no leaked secrets in fixtures
