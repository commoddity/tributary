# T03 — Continuous integration

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T02
**Next**: T04
**Layer**: L1
**Behavior change**: no
**Irreversible**: no

## Description

Adds GitHub Actions CI (`ci.yml`: golangci-lint, unit tests, build, and an integration-test job that becomes real in T07) and Dependabot for Go modules and GitHub Actions. It comes early so every later commit is checked by the same gate as `make verify` once the operator creates the remote. No remote exists yet (F01 D1), so this task proves the workflows locally and they go green on the first push.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `.github/workflows/ci.yml` on push and pull request: golangci-lint (v2, `.golangci.yml`, version 2.15.0 to match the host), `go test ./...`, `go build ./...` plus a `CGO_ENABLED=0` build of `./cmd/tributary` (F01 D17, Constraint). Separate jobs vs one `make verify` job chosen during /task-1-plan.
- [ ] Go version comes from `go.mod` (1.27), not a second hard-coded value.
- [ ] Integration job present and running `make test-integration`. Until T07 there are no `integration`-tagged tests, so it runs the unit suite. T07 adds the ParadeDB service container (F01 D17).
- [ ] `.github/dependabot.yml` for `gomod` and `github-actions` (F01 D17). Schedule chosen during /task-1-plan.
- [ ] Third-party actions pinned; pin style (full SHA vs version tag) chosen during /task-1-plan.
- [ ] CI uses no secrets and calls no paid API (F01 D17, hub quality bar). If CI runs `scripts/check-private-terms.sh`, it prints a notice and exits 0 because the term list is absent there (private-material.mdc 5). Whether to run it is chosen during /task-1-plan.
- [ ] `docs.yml` is T04; `release.yml` is later (out of scope).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Local proof only: `actionlint` is not installed on the host today. Installing it is an operator choice; otherwise do a careful YAML review and run the exact commands each job runs locally. Record which.
- Read `.cursor/rules/ci.mdc` (workflow skeletons, ParadeDB service container, action pinning, Dependabot). Re-open its Docs URLs before relying on an action input.
- Pitfall: the golangci-lint action version must match the local 2.15.0, or CI and local lint disagree.
- Pitfall: `make test-integration` without a database must still pass until T07. Do not add a DB service yet.
- Reference: F01 D1, D17; hub Project quality bar; `Makefile` targets `verify`, `test-integration`.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F01
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** no
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Proven without a remote: `actionlint .github/workflows/*.yml` if installed, else a recorded YAML review; run each job's commands locally (`golangci-lint run ./...`, `go test ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./cmd/tributary`, `make test-integration`).
- First real run happens when the operator pushes; T11 or the first push records the result.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: none (pipeline config only).

## Acceptance Criteria

- [ ] `ci.yml` runs lint, unit tests and build, with Go from `go.mod` and golangci-lint 2.15.0
- [ ] The integration job exists, runs `make test-integration`, and is marked to gain a ParadeDB service in T07
- [ ] `dependabot.yml` covers `gomod` and `github-actions`
- [ ] Workflows pass `actionlint`, or the YAML review is recorded; no workflow references a secret or a paid API
- [ ] README has a CI section (what runs, that it goes green on first push)
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
