# T01 — Skeleton entrypoint

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: —
**Next**: T02
**Layer**: L0
**Behavior change**: no
**Irreversible**: no

## Description

Creates the Go module, a minimal `tributary` entrypoint and one tiny `internal/` package with a test, so `make verify` (golangci-lint + `go test ./...` + build) runs on real code and passes for the first time. It also makes the repository's first two commits: the uncommitted operating files, then the skeleton. It comes first because the lefthook pre-commit hook runs `make verify`, which cannot pass without a module, so nothing can be committed until this exists. No business logic.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Repo state at start: no commits, unborn `main`, all operating files untracked. Create and switch to branch `T01-skeleton` (`git switch -c T01-skeleton`) before any commit; no commit ever lands on `main` (F01 D1, hub Safety rails).
- [ ] `go mod init github.com/commoddity/tributary`; `go` directive 1.27; no third-party dependencies (F01 D1, Constraint).
- [ ] `cmd/tributary/main.go`: prints version and usage; subcommand names `serve`, `migrate`, `push` may be listed as stubs (F01 D2). Stub behavior and exit codes chosen during /task-1-plan.
- [ ] One minimal `internal/` package with one table-driven test so lint and `go test ./...` exercise real code (package chosen during /task-1-plan; it must not be something T02 deletes).
- [ ] `make verify` green (web-build and docs skip because `web/` and `docs/` do not exist) (F01 D20).
- [ ] `make install-hooks` → `.git/hooks/pre-commit` exists (plus `commit-msg`, `pre-push`, `post-commit` from `lefthook.yml`).
- [ ] `scripts/check-private-terms.sh --all` passes before the first commit (F01 D21).
- [ ] Commit S1 stages only the operating files, by name: `.cursor/`, `planning/`, `Makefile`, `lefthook.yml`, `.golangci.yml`, `.gitignore`, `.graphifyignore`, `scripts/`, `README.md`, `LICENSE`. Subject `F01 T01 S1 Record the operating files and phase stubs.` Then commit S2 with the skeleton (`go.mod`, `cmd/`, `internal/…`), subject `F01 T01 S2 Add the skeleton entrypoint.` Never `git add -A`, never `--no-verify`; `.private/` and `tmp/` are never staged.
- [ ] `README.md` (written by bootstrap) is part of the S1 operating-files commit; update its Status section to say the skeleton builds.
- [ ] Run `GRAPHIFY_BACKEND=none graphify update .` once (graphify is on PATH). If it fails, record "graph absent". No other graphify subcommand.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Order matters: write the skeleton to disk → `make verify` green → `make install-hooks` → private-term scan → S1 (operating files only, skeleton still untracked on disk so the hook's `make verify` passes) → S2 (skeleton). If the hook runner hides untracked or unstaged files and S1's verify fails, stop and ask. Do not bypass hooks.
- Pitfall: golangci-lint 2.13.1 cannot typecheck Go 1.27. Use 2.15.0 built by the local toolchain (`GOTOOLCHAIN=local go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`). Check `golangci-lint version` before blaming the code.
- The `post-commit` hook runs `GRAPHIFY_BACKEND=none graphify update .`; `graphify-out/` is gitignored. A red post-commit hook does not undo the commit.
- Spokes: `.cursor/rules/go.mdc` (layout, tests, `CGO_ENABLED=0`), `.cursor/rules/private-material.mdc` (scan, `.private/` never staged) (logging) (attaches via `cmd/**`; one-shot CLI → "Nothing to observe").
- Reference: F01 D1, D2, D20, D21; hub sections Commit messages and Safety / Workflow Rails; `Makefile`, `lefthook.yml`, `.golangci.yml`.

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

- Proven on its own: `go run ./cmd/tributary` prints version and usage; `make verify` green; both commits pass the pre-commit, commit-msg and post-commit hooks.
- Test kinds: one table-driven unit test in the minimal `internal/` package.
- Commands: `make verify`, `make install-hooks && ls .git/hooks/pre-commit`, `scripts/check-private-terms.sh --all`, `git log --oneline`, `git ls-files | rg '^(\.private|tmp)/'` (expect no output), `GRAPHIFY_BACKEND=none graphify update .`
- Behavior changes: none (scaffolding); the verify gate still applies.

## Acceptance Criteria

- [ ] `go run ./cmd/tributary` prints version and usage and exits with the code planned
- [ ] `make verify` is green on branch `T01-skeleton`
- [ ] `.git/hooks/pre-commit` exists; S1 and S2 were committed with hooks active (no `--no-verify`)
- [ ] `git log` on `T01-skeleton` shows S1 (operating files only) then S2 (skeleton); `main` has no commits; no `.private/` or `tmp/` path is tracked
- [ ] `scripts/check-private-terms.sh --all` passes; the graphify result is recorded (graph built or "graph absent")
- [ ] README describes the layout and `make verify` / `make install-hooks` (docs site arrives in T04)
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
