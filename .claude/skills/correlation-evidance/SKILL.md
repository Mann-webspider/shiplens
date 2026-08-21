---
name: correlation-evidence
description: How to write, test, and rank correlation rules that link a production symptom to a suspect change. Use this skill whenever you touch internal/core/evidence, add a rule about what makes a change suspicious, work on root-cause or "what changed?" features, or are tempted to output a confidence percentage. This is the most trust-sensitive code in ShipLens — read it before writing any correlation logic.
---

# Correlation Evidence Rules

The evidence engine answers: *"a symptom appeared at time T — what changed
recently that could explain it?"*

It outputs a **ranked list of suspects, each justified by named evidence**. It
never claims certainty.

## The prime directive

**No confidence percentages. Ever.**

```
✗ WRONG   Root cause: deployment #928 (confidence 91%)
✓ RIGHT   Suspicious changes in the 10 min before the error spike:
            1. deploy #928 · payments-api · 2m before · touched a DB migration  [strong]
            2. flag `new_checkout` enabled · 4m before                           [medium]
            3. deploy #927 · auth-api · 8m before · config only                  [weak]
```

Why this is a hard rule: that percentage cannot be computed honestly from the
available data. It manufactures authority the system has not earned, and two
wrong verdicts make an engineer distrust the tool permanently. Ranked evidence is
both more honest *and* more useful — the engineer has context the tool lacks, and
a ranked list lets them apply it.

This is enforced by test:
```go
func TestEvidence_OutputNeverContainsConfidencePercentage(t *testing.T)
```
Do not delete or weaken that test.

## Rule anatomy

Every rule is a **pure function** with this signature:

```go
// A Rule inspects one candidate change against a symptom and returns evidence,
// or nil if the rule has nothing to say.
type Rule interface {
    Name() string
    Evaluate(sym Symptom, cand Candidate) *Evidence
}

type Evidence struct {
    RuleName string
    Strength Strength // Strong | Medium | Weak
    Reason   string   // human-readable, shown verbatim in the UI
    EventIDs []event.ID // what this is derived from — always traceable
}
```

Requirements:
- **Pure.** No I/O, no clock (`Symptom` carries the time), no database.
- **Nil-returning.** A rule with nothing to say returns `nil`, never a Weak
  guess. Silence is a valid, valuable answer.
- **Traceable.** `EventIDs` must be populated so the UI can link back to the raw
  events. Evidence you cannot click through to is not evidence.
- **Human-readable `Reason`.** Written for a tired engineer at 9 a.m., not a log
  parser. `"deployed 2 minutes before the spike and changed a DB migration"`.

## Starter rule set

| Rule | Signal | Strength |
|---|---|---|
| `TemporalProximity` | change < 2 min before symptom | strong |
| | 2–10 min before | medium |
| | 10–30 min before | weak |
| | after the symptom | **nil** (cannot be a cause) |
| `SameService` | change targets the symptomatic service | strong |
| `DependencyPath` | change targets an upstream dependency | medium |
| `SchemaChange` | diff touches migrations / schema files | upgrade one level |
| `ConfigOnly` | only config/docs/README changed | downgrade one level |
| `FirstDeployInDays` | service was stable for days before this | medium |
| `RepeatOffender` | this file/service caused a prior incident | medium |
| `RolloutStalled` | rollout never completed | strong |
| `NoChangeInWindow` | nothing changed at all | **returns nil, and the UI says so plainly** |

`NoChangeInWindow` matters more than it looks: "nothing changed — this is
probably not a deploy problem, look at traffic, dependencies, or infrastructure"
is genuinely useful and stops the engineer wasting 20 minutes on the wrong theory.

## Test-first procedure for a new rule

### 1. RED — write the table of cases, including the negatives

```go
func TestRule_TemporalProximity(t *testing.T) {
    spike := t0.Add(10 * time.Minute)
    tests := []struct {
        name       string
        deployedAt time.Time
        want       *evidence.Strength // nil = no evidence
    }{
        {"90 seconds before is strong",  spike.Add(-90 * time.Second), ptr(evidence.Strong)},
        {"5 minutes before is medium",   spike.Add(-5 * time.Minute),  ptr(evidence.Medium)},
        {"20 minutes before is weak",    spike.Add(-20 * time.Minute), ptr(evidence.Weak)},
        {"2 hours before is nothing",    spike.Add(-2 * time.Hour),    nil},
        {"after the spike is nothing",   spike.Add(1 * time.Minute),   nil},
        {"exactly at the spike is strong", spike,                      ptr(evidence.Strong)},
    }
    // ...
}
```

**Always include:** a case that returns nil, a boundary case on each threshold,
and an "after the symptom" case. A rule that never returns nil is a rule that
manufactures suspects.

### 2. GREEN — implement the single rule
### 3. Add it to the registry and test ranking interaction

## Ranking

- Sort by strength, then by recency, then by **stable tie-break on event ID** —
  ranking must be deterministic, because non-deterministic output makes the tool
  feel unreliable even when it is right.
- Cap the list at 5 suspects. A list of 20 is noise.
- Multiple rules hitting one candidate: take the highest strength, and show
  **all** reasons (that stack of reasons is what convinces a human).

```go
func TestRank_EqualStrengthAndTime_OrdersDeterministically(t *testing.T)
func TestRank_MultipleRulesOnOneCandidate_ShowsAllReasons(t *testing.T)
func TestRank_MoreThanFiveCandidates_ReturnsTopFive(t *testing.T)
```

## Handling clock skew

Timestamps come from four systems that disagree. Therefore:
- Never treat a sub-30-second ordering as meaningful.
- A change whose `OccurredAt` is *slightly* after the symptom (within the skew
  tolerance) is still a candidate — flag it `[uncertain ordering]` rather than
  silently dropping it.
- Prefer `IngestedAt` ordering only within a single source, never across sources.

```go
func TestRule_ChangeTenSecondsAfterSymptom_StillCandidateWithSkewNote(t *testing.T)
```

## Evaluating the engine as a whole

The Phase 4 acceptance bar: across **10 injected failures**, the true cause is in
the **top 2 suspects at least 8 times**.

Measure this with a proper test using the fault-injection harness output:

```go
func TestEvidence_AgainstInjectedFailureCorpus_TrueCauseInTopTwo(t *testing.T)
```

Track precision honestly and record it in `docs/EVALUATION.md`, including the
cases where the engine was wrong. Documenting failure modes builds far more trust
than claiming a 93% number — and it is what makes this defensible in a viva.

## Checklist

- [ ] Rule is pure — no I/O, no clock, no DB
- [ ] Returns nil when it has nothing to say
- [ ] `EventIDs` populated for traceability
- [ ] `Reason` is readable by a human under stress
- [ ] Boundary, nil, and after-the-symptom cases all tested
- [ ] Ranking is deterministic
- [ ] No percentage, score, or "confidence" appears anywhere in the output
