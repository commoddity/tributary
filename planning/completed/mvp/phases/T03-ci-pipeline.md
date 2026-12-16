# T03 — Continuous integration

**Status**: Done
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
| 2026-12-01 | planned | Pending | Planned | execution plan filled; CI jobs and Dependabot ecosystems recorded in decisions.mdc | task-1-plan |
| 2026-12-01 | started | Planned | InProgress | execution started; INDEX left Planned per the execution plan (S1 is the last INDEX edit) | task-2-execute |
| 2026-12-01 | completed | InProgress | Done | verify green, definition of done applied, INDEX set to ✅, branch pushed | task-3-complete |

## Requirements

- [x] `.github/workflows/ci.yml` on push and pull request: golangci-lint (v2, `.golangci.yml`, version 2.15.0 to match the host), `go test ./...`, `go build ./...` plus a `CGO_ENABLED=0` build of `./cmd/tributary` (F01 D17, Constraint). Separate jobs vs one `make verify` job chosen during /task-1-plan.
- [x] Go version comes from `go.mod` (1.27), not a second hard-coded value.
- [x] Integration job present and running `make test-integration`. Until T07 there are no `integration`-tagged tests, so it runs the unit suite. T07 adds the ParadeDB service container (F01 D17).
- [x] `.github/dependabot.yml` for `gomod` and `github-actions` (F01 D17). Schedule chosen during /task-1-plan.
- [x] Third-party actions pinned; pin style (full SHA vs version tag) chosen during /task-1-plan.
- [x] CI uses no secrets and calls no paid API (F01 D17, hub quality bar). If CI runs `scripts/check-private-terms.sh`, it prints a notice and exits 0 because the term list is absent there (private-material.mdc 5). Whether to run it is chosen during /task-1-plan.
- [x] `docs.yml` is T04; `release.yml` is later (out of scope).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Local proof only: `actionlint` is not installed on the host today. Installing it is an operator choice; otherwise do a careful YAML review and run the exact commands each job runs locally. Record which.
- Read `.cursor/rules/ci.mdc` (workflow skeletons, ParadeDB service container, action pinning, Dependabot). Re-open its Docs URLs before relying on an action input.
- Pitfall: the golangci-lint action version must match the local 2.15.0, or CI and local lint disagree.
- Pitfall: `make test-integration` without a database must still pass until T07. Do not add a DB service yet.
- Reference: F01 D1, D17; hub Project quality bar; `Makefile` targets `verify`, `test-integration`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-01
**Codebase snapshot:** branch `T03-ci-pipeline` opened from `T02-runtime-config` at `0ea0ad6a51221abf46a3fef3f41e9b61468bb684`. `main` is `71de5eb`. There is no `.github/`. `go.mod` is `go 1.27` with no `toolchain` line. `go.sum` is present. No Go file has `//go:build integration`. `actionlint` is not on `PATH`. Host `golangci-lint` is 2.15.0 built with go1.27.3. `/dist/` is gitignored; a binary named `tributary` at the repo root is not.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** no
**Irreversible:** no

### Context for executor

Add the GitHub Actions gate and Dependabot config, plus the one Makefile target the build job calls. Copy the files below. Do not redesign job names, pins, or ecosystems. The binding choices are the 2026-12-01 entries in `.cursor/rules/decisions.mdc` titled "Continuous integration jobs" and "Dependabot ecosystems".

No product Go code changes. No new test. No new module requirement. No dependency spoke. `make verify` stays `lint` + `test` + `build`. The static binary is a separate target so the quality bar of `verify` does not change.

Key files:

- `Makefile` — add `build-binary` only
- `.github/workflows/ci.yml` — new
- `.github/dependabot.yml` — new
- `README.md` — table of contents line and one new section
- `planning/phases/T03-ci-pipeline.md` — include in every slice commit (requirement checkboxes and the Commits table as slices land)
- `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` — S1 only; do not edit either again

Invariants:

- CI calls `make test`, `make build`, `make build-binary`, `make test-integration`, and `make check-private-terms`. Only lint uses an action. Do not inline `go test` or `go build` in the workflow.
- Go comes from `go-version-file: go.mod`. Do not set `go-version`. Do not write `1.27` in the workflow. Do not add a `toolchain` line.
- golangci-lint in CI is `version: v2.15.0` with default `install-mode` (`binary`). Do not set `latest`. Do not set `install-mode: goinstall`.
- Pin every `uses` to the commit SHA in this plan, with the tag in a same-line comment. Do not use a floating tag. Do not add a workflow lockfile.
- Workflow `permissions` is `contents: read` only. No `secrets.*`, no `${{ github.token }}`, no `github-token` input, no `pull_request_target`.
- `jobs.integration` has no `services` key. `make test-integration` must pass with no database.
- `persist-credentials: false` on every checkout. `fetch-depth: 0` only on `private-terms`.
- Do not read `.private/`, and do not print or copy the term list. Neutral wording only.
- Stage named paths. Never `git add -A`, never `--no-verify`, never a commit on `main`. Do not push.
- Two dirty files are not this task: `.cursor/skills/audit-rules/SKILL.md` and `.cursor/skills/build-entire-feature/SKILL.md`. Do not stage, revert, edit, or fold them into a commit.
- Size check passed. One capability, five product acceptance criteria, slices inside T03. Do not start T04. Do not set INDEX to `✅`.

Docs opened 2026-12-01 while writing this plan: workflow syntax, Actions security hardening, Dependabot configuration options, `actions/setup-go` v7.1.0 README (`go-version-file`, `cache-dependency-path`), `golangci/golangci-lint-action` v9.3.0 README (`version`, default `install-mode: binary`, `args`), `actions/checkout` v7.0.1 `action.yml` (`fetch-depth: 0` is all history, `persist-credentials` defaults true). Commit SHAs were resolved with the GitHub commits API on that date. The Astro Pages guide was not opened; `docs.yml` is T04.

### Steps

1. Commit the plan that is already in the working tree. Stage only `planning/phases/T03-ci-pipeline.md`, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc`. Subject is S1 below. → verify: `git status --short` still lists the two skill files and does not list the three committed paths. `git diff HEAD~1 --stat` lists only those three paths. `INDEX.md` has T03 `Planned`. Both new decision headings are in `HEAD`.

2. Add `build-binary` to the Makefile. In `.PHONY`, add `build-binary` next to `build`. In `help`, immediately after the `make build` echo, add this line (leading tab, same as the other echoes):

```makefile
	@echo "  make build-binary       - CGO_ENABLED=0 binary of cmd/tributary at dist/tributary"
```

After the `build` recipe, add:

```makefile
build-binary:
	@mkdir -p "$(DIST)"
	CGO_ENABLED=0 $(GO) build -o "$(DIST)/$(BINARY)" $(MAIN_PKG)
```

Do not add `build-binary` to the `verify` recipe. Do not set `CGO_ENABLED` on `build`, `test`, or `test-integration`. Commit as S2, staging only `Makefile` and `planning/phases/T03-ci-pipeline.md`. → verify: `make build-binary` exits 0, `test -x dist/tributary` succeeds, and `file dist/tributary` contains `statically linked`. `git check-ignore -q dist/tributary` exits 0. `make verify` still exits 0 and its log contains `web-build: web/package.json not present, skipping`. No file named `tributary` appears at the repo root (`git status --short` does not list it). If one was created, delete it and do not stage it.

3. Create `.github/workflows/ci.yml` with this exact content:

```yaml
name: ci

on:
  push:
  pull_request:

permissions:
  contents: read

env:
  CGO_ENABLED: "0"
  GOTOOLCHAIN: local

jobs:
  lint:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - name: Set up Go
        uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: go.sum
      - name: Lint
        uses: golangci/golangci-lint-action@ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a # v9.3.0
        with:
          version: v2.15.0
          args: ./...

  test:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - name: Set up Go
        uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: go.sum
      - name: Test
        run: make test

  build:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - name: Set up Go
        uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: go.sum
      - name: Build packages
        run: make build
      - name: Build static binary
        run: make build-binary

  integration:
    # T07 adds the ParadeDB service container on this job. No services key until then.
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - name: Set up Go
        uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: go.sum
      - name: Integration tests
        run: make test-integration

  private-terms:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
          fetch-depth: 0
      - name: Private-term scan
        run: make check-private-terms
```

Install actionlint for the local proof only. Do not add it to `go.mod` or `go.sum`:

```bash
mkdir -p tmp/actionlint-bin
GOBIN="$PWD/tmp/actionlint-bin" GOTOOLCHAIN=local go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
tmp/actionlint-bin/actionlint .github/workflows/ci.yml
```

`tmp/` is gitignored. Do not stage it. If the only extra message is that shellcheck is not installed, and the exit code is 0, record that in Verification and continue. Do not install shellcheck. If actionlint fails only because it cannot download action metadata, record the message and walk the checklist in Risks instead of changing a pin. A syntax or schema error means fix the YAML so it matches this step.

Then run the job commands locally: `make lint`, `make test`, `make build`, `make build-binary`, `make test-integration`. For the missing term list, run `PRIVATE_TERMS_FILE="$PWD/tmp/no-such-banned-terms.txt" make check-private-terms` and do not create that file. Also run `make check-private-terms` with no override so the local list still passes. If that fails, reword the new tracked text in a fix to this slice. Do not add an exception and do not copy a term into the task file.

Commit as S3, staging only `.github/workflows/ci.yml` and `planning/phases/T03-ci-pipeline.md`. → verify: `actionlint` exits 0. `grep -E 'secrets\.|github\.token|pull_request_target|go-version:' .github/workflows/ci.yml` prints nothing. `grep -n 'services:' .github/workflows/ci.yml` prints nothing. `grep -n '1\.27' .github/workflows/ci.yml` prints nothing. The five job ids are present. `make test-integration` exits 0 without a database. The missing-list command prints `term list not found` and exits 0. `make check-private-terms` exits 0.

4. Create `.github/dependabot.yml` with this exact content:

```yaml
version: 2
updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
  - package-ecosystem: "github-actions"
    directory: "/"
    schedule:
      interval: "weekly"
```

Commit as S4, staging only `.github/dependabot.yml` and `planning/phases/T03-ci-pipeline.md`. → verify: the file has `version: 2`, ecosystems `gomod` and `github-actions` only, both `directory: "/"`, both `interval: "weekly"`. `grep -En 'npm|docs|web|registries|secret' .github/dependabot.yml` prints nothing.

5. In `README.md`, add this table-of-contents line immediately after the Getting started entry:

```markdown
- [✅ Continuous integration](#-continuous-integration)
```

Insert this section immediately before `## 📂 Repo layout`:

```markdown
## ✅ Continuous integration

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on every push and every pull request. It uses no repository secrets and calls no paid API. The Go version comes from `go.mod`. golangci-lint is 2.15.0, the same version as the local gate.

| Job | What it runs |
| --- | --- |
| `lint` | golangci-lint 2.15.0 with `.golangci.yml` |
| `test` | `make test` |
| `build` | `make build`, then `make build-binary` (`CGO_ENABLED=0`, output `dist/tributary`) |
| `integration` | `make test-integration`. No database service until `T07`, so this currently runs the unit suite. `T07` adds a ParadeDB service container to this job. |
| `private-terms` | `make check-private-terms` on the full git history. A missing term list prints a notice and the job passes. The list is never stored as a secret. |

The workflow is proven locally. There is no GitHub remote yet, so the first push is the first live run, and that run is expected to be green.

[`.github/dependabot.yml`](.github/dependabot.yml) checks Go modules and GitHub Actions once a week. Yarn directories are added when `docs/` and `web/` exist.
```

In this same commit, record in Verification the passing results from steps 2, 3, and 5: actionlint `v1.7.12` and its exit code, each `make` exit code, the `file` line for `dist/tributary`, and the missing-list notice. Re-run a command if its output was not saved. Do not mark INDEX `✅`. Commit as S5, staging only `README.md` and `planning/phases/T03-ci-pipeline.md`. → verify: the new heading and the TOC line are present, `make verify` exits 0, `make check-private-terms` exits 0, and Verification names every command from the Verify commands section with a passing result.

### Tests to add

None. This task does not change product behavior. Do not add a Go test. Local proof is actionlint plus the Makefile targets the jobs run.

### Commit subjects

1. `F01 T03 S1 Record the continuous integration plan.`
2. `F01 T03 S2 Add the static command binary target.`
3. `F01 T03 S3 Add the continuous integration workflow.`
4. `F01 T03 S4 Add weekly Dependabot updates.`
5. `F01 T03 S5 Document the continuous integration gate.`

### Verify commands

- `make verify`
- `make build-binary` and `file dist/tributary`
- `make test-integration`
- `tmp/actionlint-bin/actionlint .github/workflows/ci.yml` after `go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12` into that `GOBIN`
- `PRIVATE_TERMS_FILE="$PWD/tmp/no-such-banned-terms.txt" make check-private-terms`
- `make check-private-terms`

### Risks / pitfalls

- The lint action is not executed locally. `make lint` on the host 2.15.0 binary is the stand-in. If a future CI log says export data v5, keep `version: v2.15.0` and stop. Do not bump the linter and do not switch to `goinstall` inside this task.
- `go build ./cmd/tributary` writes `./tributary`, which is not gitignored. Use `make build-binary` (`dist/tributary` only).
- `make test-integration` with zero integration-tagged tests runs `go test -tags integration ./...` and must pass with no database. Do not add a service container.
- Workflow-level `GOTOOLCHAIN=local` is for the Go commands and the linter. If `setup-go` itself fails before Go is on `PATH`, move `GOTOOLCHAIN` onto the Lint step and the `make` steps only. Keep `CGO_ENABLED`.
- actionlint may say shellcheck is absent. Exit 0 is enough. If it cannot fetch action metadata, confirm this checklist in Verification and do not retag a SHA: `on` is `push` and `pull_request`; permissions are only `contents: read`; every `uses` is a 40-character SHA with a same-line tag comment; no `secrets` expression; no `services:`; `go-version-file: go.mod` and no `go-version`; golangci `version: v2.15.0` and `args: ./...`; run lines are only the five `make` targets in this plan; `private-terms` has `fetch-depth: 0` and `persist-credentials: false`; the integration job id is `integration`.
- SHA comments must stay on the same line as `uses` or Dependabot's action updates will not match `ci.mdc`.

### Pause points

- none

### Out of scope

- Creating the GitHub remote, pushing, Pages source, a custom domain, or DNS
- `docs.yml` (T04) and `release.yml`
- A ParadeDB service container (T07, on `jobs.integration` only)
- An `npm` Dependabot entry (T04 adds `/docs`; T22 adds `/web`)
- Product Go code, `.golangci.yml`, `go.mod`, and a new rules spoke
- Editing or staging `.cursor/skills/audit-rules/SKILL.md` or `.cursor/skills/build-entire-feature/SKILL.md`

### Execute model recommendation

- medium/small — the workflow, Dependabot file, Makefile target, and README section are copied from this plan.

## Test Plan

- Proven without a remote: `actionlint .github/workflows/*.yml` if installed, else a recorded YAML review; run each job's commands locally (`golangci-lint run ./...`, `go test ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./cmd/tributary`, `make test-integration`).
- First real run happens when the operator pushes; T11 or the first push records the result.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: none (pipeline config only).

## Acceptance Criteria

- [x] `ci.yml` runs lint, unit tests and build, with Go from `go.mod` and golangci-lint 2.15.0
- [x] The integration job exists, runs `make test-integration`, and is marked to gain a ParadeDB service in T07
- [x] `dependabot.yml` covers `gomod` and `github-actions`
- [x] Workflows pass `actionlint`, or the YAML review is recorded; no workflow references a secret or a paid API
- [x] README has a CI section (what runs, that it goes green on first push)
- [x] Tests added or updated for new behavior (none: no behavior change; the plan adds no test)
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

Run 2026-12-01 on branch `T03-ci-pipeline`, host golangci-lint 2.15.0, Go 1.27.

- `make verify` — exit 0; log contains `web-build: web/package.json not present, skipping`.
- `make lint`, `make test`, `make build` — each exit 0.
- `make build-binary` — exit 0; `file dist/tributary`: `ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked`. `git check-ignore -q dist/tributary` exit 0; no repo-root `tributary` binary.
- `make test-integration` — exit 0 with no database (no integration-tagged tests yet).
- `tmp/actionlint-bin/actionlint .github/workflows/ci.yml` (actionlint v1.7.12, installed into gitignored `tmp/` via `GOTOOLCHAIN=local go install`) — exit 0, no output.
- `PRIVATE_TERMS_FILE="$PWD/tmp/no-such-banned-terms.txt" make check-private-terms` — prints `private-term scan: term list not found (…); skipping`, exit 0.
- `make check-private-terms` — `private-term scan: clean (--all)`, exit 0.
- Workflow greps: no `secrets.`, `github.token`, `pull_request_target`, `go-version:`, `services:` or `1.27`; job ids `lint`, `test`, `build`, `integration`, `private-terms` present. Dependabot grep for `npm|docs|web|registries|secret` prints nothing.
- Reviewer pass (review.mdc): no bugs; files match the plan exactly.

Close-out re-run 2026-12-01 (`/task-3-complete`):

- Tooling present: `Makefile` `verify`, `lefthook.yml` pre-commit runs `make verify`, `.golangci.yml`.
- `make verify` — exit 0: golangci-lint `0 issues.`, `go test ./...` all ok, `web-build` skipped, `go build ./...` ok.
- Definition of done: all items checked. Security checklist not applicable (no untrusted input, auth, or secrets; workflow uses no secrets and `contents: read` only). Nothing to observe — CI config and a build target add no server, daemon, or worker path.

## Files Modified

- `Makefile` — `build-binary` target (`CGO_ENABLED=0`, `dist/tributary`); not part of `verify`.
- `.github/workflows/ci.yml` — new: five jobs on push and pull request, SHA-pinned actions.
- `.github/dependabot.yml` — new: weekly `gomod` and `github-actions` at `/`.
- `README.md` — table-of-contents line and the Continuous integration section.
- `planning/phases/T03-ci-pipeline.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` — plan record (S1); task file updated each slice.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T03 S1 Record the continuous integration plan. | e2c2470 |
| S2 | F01 T03 S2 Add the static command binary target. | e52af84 |
| S3 | F01 T03 S3 Add the continuous integration workflow. | f9f9e19 |
| S4 | F01 T03 S4 Add weekly Dependabot updates. | 528c9c3 |
| S5 | F01 T03 S5 Document the continuous integration gate. | e0d9f6b |
| S6 | F01 T03 S6 Record close-out for the continuous integration gate. | — |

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

From the repo root on branch `T03-ci-pipeline`:

```bash
make build-binary && file dist/tributary   # "statically linked"
make test-integration                      # exit 0 with no database
make check-private-terms                   # exit 0
gh run list --branch T03-ci-pipeline       # ci run for the pushed head
gh run watch                               # lint, test, build, integration, private-terms all green
```

Success is a green `ci` run on GitHub for this branch's head commit with all five jobs passing. Dependabot version-update pull requests appear only after `.github/dependabot.yml` reaches the default branch (`main`).

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

- Dialectic Mode A: no debugging triggers — execute copied the plan, actionlint passed first time, and the reviewer found no bugs.
- Dialectic Mode B: refined the Makefile-target map line in [`ci.mdc`](../../.cursor/rules/ci.mdc) to list `make build-binary` and `make check-private-terms` and to point at `dist/tributary` instead of a repo-root binary. Graph refreshed; no tracked code changed, so no edges were used.
- Downstream: the GitHub remote already exists (T01 and T02 branches are on origin), so the README line saying there was no remote was corrected. T07 and T11 stubs are not stale (T07 edits job `integration`; T11 handles the remote conditionally). Feature sweep: not last task.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-01. Branch `T03-ci-pipeline` was opened from `T02-runtime-config` at `0ea0ad6`. `main` is still `71de5eb`. `.github/` does not exist. `go.mod` is `go 1.27` with no `toolchain` line, and `go.sum` is present. No Go file uses `//go:build integration`, so `make test-integration` runs the unit suite. `actionlint` is not on `PATH`. Host `golangci-lint` is 2.15.0 built with go1.27.3. `/dist/` is gitignored; a repo-root `tributary` binary is not.

T02's close-out said downstream stubs were not stale. T07 already says it adds the ParadeDB service container to the CI integration job from this task. The job id to edit is `integration`.

Docs opened 2026-12-01: GitHub workflow syntax, Actions security hardening, Dependabot configuration options, setup-go v7.1.0 README, golangci-lint-action v9.3.0 README, and checkout v7.0.1 `action.yml`. Action commit SHAs were resolved through the GitHub commits API. The Astro Pages deploy guide was not opened; this task does not deploy docs.
