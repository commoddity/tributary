# T01 — Skeleton entrypoint

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: —
**Next**: T02
**Layer**: L0
**Behavior change**: no
**Irreversible**: no

## Description

Creates the Go module, a minimal `tributary` entrypoint and one tiny `internal/` package with a test, so `make verify` (golangci-lint + `go test ./...` + build) runs on real code and passes. The bootstrap commit on `main` already contains the operating files and a thin module. This task finishes the entrypoint on `T01-skeleton` and does not rewrite `main`. No business logic.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-01 | planned | Pending | Planned | execution plan filled; CLI dispatch recorded in decisions.mdc | task-1-plan |
| 2026-12-01 | started | Planned | InProgress | execute began on `T01-skeleton` | task-2-execute |
| 2026-12-01 | completed | InProgress | Done | verify green, definition of done applied, branch pushed | task-3-complete |

## Requirements

- [x] Branch `T01-skeleton` already exists off `main` at `71de5eb`. Do not create it again. Do not commit on `main`. Do not rewrite, amend, or reset `71de5eb` (F01 D22). The stub's "unborn main" line is superseded by Reality notes.
- [x] Module path stays `github.com/commoddity/tributary`. Change the `go` directive from `1.27.3` to `1.27`. Do not run `go mod init` again. No third-party dependencies and no `go.sum` (F01 D1, Constraint).
- [x] `cmd/tributary/main.go` prints version and usage. Subcommands `serve`, `migrate`, and `push` are stubs. Exit codes are the 2026-12-01 command-dispatch decision.
- [x] Keep `internal/buildinfo` and its table-driven test. Do not delete it and do not add `internal/config`, `internal/logx`, `internal/server`, or `internal/auth` (those are T02).
- [x] `make verify` green (web-build and docs skip because `web/` and `docs/` do not exist) (F01 D20).
- [x] `make install-hooks` → `.git/hooks/pre-commit` exists (plus `commit-msg`, `pre-push`, `post-commit` from `lefthook.yml`).
- [x] `scripts/check-private-terms.sh --all` passes before the first commit (F01 D21).
- [x] S1 stages only named paths that this task changed: `README.md`, `planning/phases/T01-skeleton.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc`. Subject `F01 T01 S1 Record the skeleton plan and README status.` S2 stages only `go.mod`, `cmd/tributary/main.go`, `cmd/tributary/main_test.go`. Subject `F01 T01 S2 Add the skeleton entrypoint.` Never `git add -A`, never `--no-verify`. Never stage `.private/`, `tmp/`, or `graphify-out/`.
- [x] `README.md` is part of the S1 commit. Change only the Status table's product-code cell so it says the skeleton builds.
- [x] Run `GRAPHIFY_BACKEND=none graphify update .` once (graphify is on PATH). If it fails, record "graph absent". No other graphify subcommand.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

The bullets below were written for an unborn repository. Where they disagree with Reality notes or the execution plan, follow those. Do not recreate history.

- Order that still applies: write the skeleton to disk → `make verify` green → `make install-hooks` → private-term scan → S1 (operating-file paths only; leave the skeleton unstaged) → S2 (skeleton). If the hook runner hides unstaged files and S1's verify fails, stop and send the task back. Do not bypass hooks.
- Pitfall: golangci-lint 2.13.1 cannot typecheck Go 1.27. Use 2.15.0 built by the local toolchain (`GOTOOLCHAIN=local go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`). Check `golangci-lint version` before blaming the code.
- The `post-commit` hook runs `GRAPHIFY_BACKEND=none graphify update .`; `graphify-out/` is gitignored. A red post-commit hook does not undo the commit.
- Spokes: `.cursor/rules/go.mdc` (layout, tests, `CGO_ENABLED=0`), `.cursor/rules/private-material.mdc` (scan, `.private/` never staged) (logging) (attaches via `cmd/**`; one-shot CLI → "Nothing to observe").
- Reference: F01 D1, D2, D20, D21; hub sections Commit messages and Safety / Workflow Rails; `Makefile`, `lefthook.yml`, `.golangci.yml`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-01
**Codebase snapshot:** `71de5eb` (`initial commit`) on branch `T01-skeleton`, same commit as `main` and `origin/main`. `make verify` already exits 0 on that commit (golangci-lint 2.15.0 built with go1.27.3, `go test` cached pass for `internal/buildinfo`, web-build skipped, `go build` ok). Host `go version` is `go1.27.3 linux/amd64`. lefthook 2.2.2. The four lefthook hooks are already installed. `graphify` 0.9.114 is on `PATH`. `graphify-out/` exists and is gitignored.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** no
**Irreversible:** no

### Context for executor

The goal is a stdlib-only `tributary` binary that prints its version and usage, names the three future subcommands as stubs, and keeps `make verify` green. `internal/buildinfo.Version` stays the string `dev`. Commit the plan and the README status first, then the entrypoint. Do not rewrite `main`.

Key files:

- `go.mod` — change the `go` line only
- `cmd/tributary/main.go` — replace the bootstrap `version`-only file
- `cmd/tributary/main_test.go` — new table-driven test of `run`
- `internal/buildinfo/buildinfo.go` and `internal/buildinfo/buildinfo_test.go` — do not edit
- `README.md` — one Status cell
- `.cursor/rules/decisions.mdc` — already written; do not edit it in this task
- `planning/phases/T01-skeleton.md` and `planning/phases/INDEX.md` — status updates from the execute procedure

Invariants:

- Module `github.com/commoddity/tributary`, binary name `tributary`, `CGO_ENABLED` left at the default. No cgo import and no third-party module.
- Tests are table-driven. No network, database, or paid API.
- `internal/buildinfo` is the package T02 must not delete. Do not create T02 packages.
- Logging: nothing to observe. Do not add `log/slog`. The process prints and exits.
- Neutral wording. Do not read `.private/banned-terms.txt` and do not copy from `.private/`.
- Stage named paths only. Never `git add -A`, never `--no-verify`, never a commit on `main`.
- Docs opened for the `go` line: https://go.dev/ref/mod#go-mod-file-go — a minor-only version such as `1.14` and a patch version such as `1.23.0` are both valid. Use `go 1.27`.

Size check passed. The title is one capability. S1 and S2 are the task's commit split, not a second subsystem.

`task-2-execute` step 2 still decides which files may share a commit: operating files in S1, product files in S2. Ignore that skill's "unborn main" paragraph. Do not commit at the start of execute. The worktree is dirty with this plan and `decisions.mdc`; leave those unstaged until step 8.

### Steps

1. Confirm the branch and the parent commit. Do not create the branch and do not check out `main`. → verify: `git branch --show-current` prints `T01-skeleton`, and `git rev-parse main` and `git merge-base HEAD main` both print `71de5eb24e90c6faee749ddb7cd32da426495262`.

2. Set this task and the T01 INDEX row to `InProgress` per `/task-2-execute`. Do not commit yet. → verify: the task **Status** line and the T01 INDEX cell both say `InProgress`.

3. Replace `go.mod` with exactly this file, including the trailing newline, and nothing else (no `toolchain` line, no `require`, no `go.sum`):

```
module github.com/commoddity/tributary

go 1.27
```

→ verify: `cat go.mod` matches that text, `test ! -f go.sum`, and `grep -n -E 'require|toolchain' go.mod` prints nothing. If a later `go` command rewrites the line to `1.27.3` or adds `toolchain`, put this text back before the commit. The local toolchain is already 1.27.3, which is newer than `go 1.27`.

4. Replace `cmd/tributary/main.go` with the program below. Copy the `usage` constant exactly, including the spaces. Do not call `flag.Parse`. Do not edit `internal/buildinfo`.

```go
// Command tributary is the service binary.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/commoddity/tributary/internal/buildinfo"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintf(stdout, "%s\n\n%s", buildinfo.Version(), usage)
		return 0
	}
	switch args[0] {
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "tributary: version does not take arguments")
			return 2
		}
		fmt.Fprintln(stdout, buildinfo.Version())
		return 0
	case "serve", "migrate", "push":
		fmt.Fprintf(stderr, "tributary: %s is not implemented\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "tributary: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

const usage = `Usage: tributary <command>

Commands:
  serve    start the HTTP service
  migrate  apply database migrations
  push     push documents
  version  print the version
`
```

→ verify: `gofmt -w cmd/tributary/main.go` and `gofmt -l cmd/tributary/main.go` prints nothing.

5. Add `cmd/tributary/main_test.go` with the test below. This is scaffolding, so it lands in the same commit as `main.go`. Do not commit a failing test. The pre-commit hook runs `make verify`.

```go
package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	const help = "dev\n\nUsage: tributary <command>\n\nCommands:\n  serve    start the HTTP service\n  migrate  apply database migrations\n  push     push documents\n  version  print the version\n"
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{name: "no args", code: 0, stdout: help},
		{name: "help", args: []string{"help"}, code: 0, stdout: help},
		{name: "short help", args: []string{"-h"}, code: 0, stdout: help},
		{name: "long help", args: []string{"--help"}, code: 0, stdout: help},
		{name: "version", args: []string{"version"}, code: 0, stdout: "dev\n"},
		{name: "version extra", args: []string{"version", "now"}, code: 2, stderr: "tributary: version does not take arguments\n"},
		{name: "serve", args: []string{"serve"}, code: 1, stderr: "tributary: serve is not implemented\n"},
		{name: "serve flag", args: []string{"serve", "--config", "tributary.yaml"}, code: 1, stderr: "tributary: serve is not implemented\n"},
		{name: "migrate", args: []string{"migrate"}, code: 1, stderr: "tributary: migrate is not implemented\n"},
		{name: "push", args: []string{"push"}, code: 1, stderr: "tributary: push is not implemented\n"},
		{name: "unknown", args: []string{"eval"}, code: 2, stderr: "tributary: unknown command \"eval\"\n\nUsage: tributary <command>\n\nCommands:\n  serve    start the HTTP service\n  migrate  apply database migrations\n  push     push documents\n  version  print the version\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.code {
				t.Fatalf("code = %d, want %d", got, tt.code)
			}
			if stdout.String() != tt.stdout {
				t.Fatalf("stdout = %q, want %q", stdout.String(), tt.stdout)
			}
			if stderr.String() != tt.stderr {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.stderr)
			}
		})
	}
}
```

→ verify: `gofmt -w cmd/tributary/main_test.go` and `go test ./cmd/tributary ./internal/buildinfo` exits 0.

6. Run the gate. → verify: `make verify` exits 0. The log contains `web-build: web/package.json not present, skipping` and `0 issues.` If lint fails with a Go 1.27 typecheck error, confirm `golangci-lint version` is 2.15.0 built with go1.27. The binary on this machine already is. Only if it is missing or older, install with `GOTOOLCHAIN=local go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` and rerun. Do not change `.golangci.yml`.

7. Install hooks and scan. → verify: `make install-hooks` exits 0, then all four of `.git/hooks/pre-commit`, `.git/hooks/commit-msg`, `.git/hooks/pre-push`, and `.git/hooks/post-commit` exist, and `scripts/check-private-terms.sh --all` exits 0. If the scan hits a tracked file, reword that file in this task. If the hit is only in history, stop with Status `Blocked`. Do not rewrite history.

8. In `README.md`, replace only this Status cell:

```
| 🛠️ Product code | Not started — `T01` creates the skeleton |
```

with:

```
| 🛠️ Product code | Skeleton builds — `make verify` is green |
```

Do not edit any other README section. The layout, getting started, and dependencies sections already describe `make verify` and `make install-hooks`. The docs site is T04. → verify: `git diff -- README.md` shows only that one line.

9. Commit S1. Stage by name, while the skeleton edits stay unstaged:

```bash
git add -- README.md planning/phases/T01-skeleton.md planning/phases/INDEX.md .cursor/rules/decisions.mdc
git diff --cached --name-only
git commit -m "$(cat <<'EOF'
F01 T01 S1 Record the skeleton plan and README status.

EOF
)"
```

Do not use the stub subject `Record the operating files and phase stubs.` Those files are already in `71de5eb`. Before `git commit`, `git diff --cached --name-only` must be exactly those four paths. Do not stage `.cursor/skills/` even if those files are dirty; that dirt is not this task. → verify: after the commit, `git status --short` still shows `go.mod`, `cmd/tributary/main.go`, and `cmd/tributary/main_test.go`, and `git rev-parse main` is still `71de5eb24e90c6faee749ddb7cd32da426495262`. A red post-commit `graphify` hook does not undo the commit. If pre-commit fails because the hook hid the unstaged skeleton, stop and send the task back. Do not pass `--no-verify`.

10. Commit S2. Stage by name:

```bash
git add -- go.mod cmd/tributary/main.go cmd/tributary/main_test.go
git diff --cached --name-only
git commit -m "$(cat <<'EOF'
F01 T01 S2 Add the skeleton entrypoint.

EOF
)"
```

Before `git commit`, `git diff --cached --name-only` must be exactly those three paths. → verify: after the commit, `git status --short` lists no `go.mod` or `cmd/` path; `make verify` exits 0; `git rev-parse main` is still `71de5eb24e90c6faee749ddb7cd32da426495262`. Leave any `.cursor/skills/` dirt unstaged.

11. Run the entrypoint. → verify: the outputs and codes match.

```bash
go run ./cmd/tributary; echo "exit:$?"
go run ./cmd/tributary version; echo "exit:$?"
go run ./cmd/tributary serve; echo "exit:$?"
go run ./cmd/tributary nosuch; echo "exit:$?"
```

No args: stdout is `dev`, a blank line, then the usage text, exit 0. `version`: stdout `dev`, exit 0. `serve`: stderr `tributary: serve is not implemented`, exit 1. `nosuch`: stderr starts with `tributary: unknown command "nosuch"`, exit 2.

12. Refresh the local graph once. → verify: `GRAPHIFY_BACKEND=none graphify update .` is run exactly once by you (the post-commit hook may also have run it). On success, write `graph built` in **Verification**. On a non-zero exit or a missing binary, write `graph absent`. Do not run any other graphify subcommand. Do not stage `graphify-out/`. A graph failure is not a verify failure.

13. Check the acceptance criteria, fill **Verification**, **Files Modified**, and the **Commits** table from `git log`. Do not push. Do not start T02. → verify: `git log --oneline` shows `71de5eb`, then the S1 subject, then the S2 subject, and `git ls-files | rg '^(\.private|tmp)/'` prints nothing.

### Tests to add

- `cmd/tributary/main_test.go` `TestRun`, the eleven cases in step 5: no args, `help`, `-h`, `--help`, `version`, `version` with an extra argument, `serve`, `serve` with a flag, `migrate`, `push`, and an unknown command. Compare stdout, stderr, and the exit code exactly.
- Leave `internal/buildinfo.TestVersion` as it is. It already asserts `Version() == "dev"`.

### Commit subjects

1. `F01 T01 S1 Record the skeleton plan and README status.`
2. `F01 T01 S2 Add the skeleton entrypoint.`

### Verify commands

- `make verify`
- `make install-hooks`
- `scripts/check-private-terms.sh --all`
- `go test ./cmd/tributary ./internal/buildinfo`
- `go run ./cmd/tributary` and the three other `go run` lines in step 11
- `git log --oneline`
- `git ls-files | rg '^(\.private|tmp)/'`
- `GRAPHIFY_BACKEND=none graphify update .`

### Risks / pitfalls

- `71de5eb` already committed the operating files and a `version`-only `main.go`. Replaying the stub's "first commit of every operating file" produces an empty commit or a history rewrite. Do neither.
- golangci-lint older than 2.15 cannot typecheck Go 1.27. This machine's binary is 2.15.0. Do not downgrade it.
- Lefthook's pre-commit runs `make verify` on the working tree. S1 must see a green skeleton even though those files are unstaged. If that assumption fails, stop.
- `go mod init` in an existing module fails. Do not run it.
- Do not let `go` insert a `toolchain` line or change `go 1.27` back to `go 1.27.3` in the committed file.
- The post-commit hook runs graphify. A red hook does not undo the commit. `graphify-out/` stays untracked.
- `.cursor/skills/` may be dirty from outside this task. Do not stage, revert, or fold those files into S1 or S2.

### Pause points

- none

### Out of scope

- YAML config, `log/slog`, the HTTP server, health routes, and the dev-token middleware (T02)
- Implementing `serve`, `migrate`, or `push` (T02, T07, T09)
- GitHub Actions (T03) and the Starlight site (T04)
- Any new module, `go.sum`, CLI library, or Makefile / lefthook / lint-config edit
- Pushing the branch or opening a pull request

### Execute model recommendation

- medium/small — the file contents, exit codes, and the two commit path lists are fixed above.

## Test Plan

- Proven on its own: `go run ./cmd/tributary` prints version and usage; `make verify` green; both commits pass the pre-commit, commit-msg and post-commit hooks.
- Test kinds: the existing table-driven `internal/buildinfo` test, plus the table-driven `TestRun` cases in `cmd/tributary/main_test.go` from the execution plan.
- Commands: `make verify`, `make install-hooks && ls .git/hooks/pre-commit`, `scripts/check-private-terms.sh --all`, `git log --oneline`, `git ls-files | rg '^(\.private|tmp)/'` (expect no output), `GRAPHIFY_BACKEND=none graphify update .`
- Behavior changes: none (scaffolding); the verify gate still applies.

## Acceptance Criteria

- [x] `go run ./cmd/tributary` prints `dev` and the usage text and exits 0; `version` exits 0; `serve` exits 1; an unknown command exits 2
- [x] `make verify` is green on branch `T01-skeleton`
- [x] `.git/hooks/pre-commit` exists; S1 and S2 were committed with hooks active (no `--no-verify`)
- [x] `git log` on `T01-skeleton` shows `71de5eb`, then S1 (plan, decision, README status), then S2 (skeleton). `main` is still `71de5eb`. No `.private/` or `tmp/` path is tracked
- [x] `scripts/check-private-terms.sh --all` passes; the graphify result is recorded (graph built or "graph absent")
- [x] README describes the layout and `make verify` / `make install-hooks` (docs site arrives in T04)
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

- Branch `T01-skeleton`; `git rev-parse main` and `git merge-base HEAD main` = `71de5eb24e90c6faee749ddb7cd32da426495262` before and after both commits.
- `go.mod` is exactly `module github.com/commoddity/tributary` / `go 1.27`; no `go.sum`, no `require`, no `toolchain`.
- `gofmt -l cmd/` empty; `go test ./cmd/tributary ./internal/buildinfo` ok.
- First `make verify` failed: errcheck flagged the five unchecked `fmt.Fprint*` returns in the planned `main.go`. Fix: discard them explicitly with `_, _ =`. Output, exit codes, and `TestRun` are unchanged. `.golangci.yml` was not edited.
- `make verify` exit 0 (`0 issues.`, tests ok, `web-build: web/package.json not present, skipping`, `go build ./...` ok), before S1, in the S2 pre-commit hook, and after S2.
- `make install-hooks` ok; `.git/hooks/{pre-commit,commit-msg,pre-push,post-commit}` exist. S1 and S2 were committed with hooks active (no `--no-verify`).
- `scripts/check-private-terms.sh --all`: clean.
- Entrypoint: no args prints `dev`, blank line, usage, exit 0; `version` prints `dev`, exit 0; `serve` stderr `tributary: serve is not implemented`, exit 1; `nosuch` stderr `tributary: unknown command "nosuch"`, exit 2.
- `git log --oneline`: `71de5eb`, then S1, then S2. `git ls-files | rg '^(\.private|tmp)/'` prints nothing.
- `GRAPHIFY_BACKEND=none graphify update .` exit 0: graph built.
- Close-out (`/task-3-complete`): `Makefile` `verify`, `lefthook.yml`, and `.golangci.yml` present. `make verify` exit 0 (`0 issues.`, `cmd/tributary` and `internal/buildinfo` tests ok, web-build skipped, `go build ./...` ok), and again immediately before the close-out commit.
- Definition of done: all items pass. Security: not applicable (no untrusted network input, auth, or secrets; CLI args only select a fixed message). Observability: Nothing to observe — a one-shot CLI that prints and exits, with no long-running path.
- Downstream sync: no later stub is stale; README already updated in S1.
- Feature sweep: not last task.

## Files Modified

*(Filled by `/task-2-execute`)*

- S1: `README.md` (Status product-code cell), `planning/phases/T01-skeleton.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` (written by `/task-1-plan`)
- S2: `go.mod`, `cmd/tributary/main.go`, `cmd/tributary/main_test.go` (new)

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | `F01 T01 S1 Record the skeleton plan and README status.` | `534ceda` |
| S2 | `F01 T01 S2 Add the skeleton entrypoint.` | `3e77559` |
| S3 | `F01 T01 S3 Record close-out for the skeleton entrypoint.` | — |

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

From the repo root on branch `T01-skeleton`:

```bash
make verify                                   # ends with go build ./... and exit 0; lint prints "0 issues."
go run ./cmd/tributary; echo "exit:$?"         # "dev", blank line, usage listing serve/migrate/push/version; exit:0
go run ./cmd/tributary version; echo "exit:$?" # "dev"; exit:0
go run ./cmd/tributary serve; echo "exit:$?"   # stderr "tributary: serve is not implemented"; exit:1
go run ./cmd/tributary nosuch; echo "exit:$?"  # stderr 'tributary: unknown command "nosuch"' then usage; exit:2
```

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

- The planned `main.go` failed errcheck on unchecked `fmt.Fprint*` returns; execute discarded them with `_, _ =`. `make verify` already refuses this, so the destination is the verify gate and no rule was added.
- Dialectic: Nothing to capture — session was routine (one corrective attempt, cause named by the lint message; graph fresh, no `errcheck` node).

## Reality notes

Recorded by `/task-1-plan` on 2026-12-01. No upstream close-out exists (T01 is the first task).

The stub assumed an unborn `main` and untracked operating files. That is not the tree. `main` and `origin/main` are `71de5eb` with message `initial commit`, and that commit already contains the operating files plus `go.mod` (`go 1.27.3`), `cmd/tributary/main.go` (a `version` subcommand only; anything else prints `usage: tributary version` and exits 2), and `internal/buildinfo` with `TestVersion`. `make verify` is already green. Lefthook hooks are already installed. `graphify-out/` is present and gitignored.

F01 decision 22 forbids rewriting that commit. The execution plan supersedes the stub's "main has no commits" and "S1 records every operating file" lines. The `go` directive becomes `1.27` (https://go.dev/ref/mod#go-mod-file-go, opened 2026-12-01: a minor-only version is valid). Command exit codes are the 2026-12-01 entry in `.cursor/rules/decisions.mdc`.
