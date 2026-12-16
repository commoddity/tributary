# T57 — Operator command tree

**Status**: Done
**Feature**: F09
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T56
**Next**: T58
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Replace the three operator mains with two binaries. `tributary` keeps `serve` and `version` on the standard-library flag parser. `tributary-cli` is a Cobra tree in `backend/cli`, with a main package that only calls `Execute`. Every current operator command moves onto that tree, import becomes `manifest`, `export`, and `sync`, and `cmd/tributary-import` and `cmd/erdgen` are deleted. Exit codes, eval scoring, and the import pipeline stay. The human summary and the existing import log lines stay in this task; the JSON item log is T58. Docs, scripts, and the spokes that name the old binaries change here, because this task is what makes them false.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-04 | created | — | Pending | stub seeded from the confirmed intent | |
| 2026-12-10 | revised | Pending | Pending | two binaries; Cobra tree is `backend/cli`; import subcommands land here | operator |
| 2026-12-10 | planned | Pending | Planned | execution plan filled | task-1-plan |
| 2026-12-10 | executed | Planned | InProgress | six product slices landed | task-2-execute |
| 2026-12-10 | completed | InProgress | Done | verify green; close-out | task-3-complete |

## Requirements

- [x] `backend/cmd` contains only `tributary` and `tributary-cli`. `tributary-cli/main.go` is `os.Exit(cli.Execute(...))`. The tree is `backend/cli`, one file per command, `NewRoot` per call, `RunE`, no `init()` registration (F09 D1, D2, D4, D5)
- [x] `github.com/spf13/cobra` v1.10.2 is a direct require. No Viper and no cobra-cli. The default `completion` command stays (F09 D3, Constraint)
- [x] `tributary` accepts only `serve` and `version`. Help exits 0. Any other command exits 2 as one `tributary:` line (F09 D11)
- [x] `tributary-cli import manifest <path>`, `export <url>`, and `sync <url>` use the flags and mutual-exclusion groups in F09 D7. Go checks in F09 D8 keep their meaning. `--kind` is not `MarkFlagRequired`
- [x] `eval` and its children, `migrate`, `push <path>`, `embed check`, `erd` / `erd --check`, and `version` / `--version` keep today's flags, defaults, and exit codes. Push's missing token stays 1. The error prefix is `tributary-cli:` (F09 D6, D9)
- [x] Help exits 0 on stdout. A bad command or flag exits 2 as one line and does not reprint the help. `SilenceUsage` and `SilenceErrors` are set (F09 D5, D6)
- [x] `newEmbedder`, `newRetriever`, and `newRetrieverWithKeep` live in `backend/stack`. Serve and eval both call them. `search` does not import `config` (F09 D10)
- [x] A command leaves its old main in the same commit that adds it to `tributary-cli`. Fetching does not move into `cmd/tributary` (F09 D1, Constraint)
- [x] `make erd`, `scripts/quickstart.sh`, `scripts/dev-up.sh`, and `scripts/stepwise-evals.sh` call `tributary-cli` (F09 D9)
- [x] README, `docs/src/content/docs/reference/cli.md`, the evaluation page, getting started, architecture, `planning/FUTURE.md`, and any other tracked sentence that names `tributary-import`, `cmd/erdgen`, or `tributary migrate|push|eval|embed` as the way to run that command, name the new binaries. ADR 0032 supersedes 0031. The layout line in `.cursor/rules/general.mdc` and the pipeline bullet in `.cursor/rules/corpus-import.mdc` match the tree (F09 Success)
- [x] Every command has a help test and a bad-flag test. Every import and push flag rule has a table row. Success paths inject the runner and do not open the network (F09 D14)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `backend/cli/` (one file per command), `backend/cmd/tributary-cli/main.go`, `backend/cmd/tributary/` (serve and version only), `backend/stack/` (the three constructors from `build.go`), `backend/go.mod` / `go.sum`. Delete `backend/cmd/tributary-import/` and `backend/cmd/erdgen/` in the commit that replaces each.
- Docs and callers that become false in this task: `README.md`, `docs/src/content/docs/reference/cli.md`, `docs/src/content/docs/evaluation.md`, `docs/src/content/docs/getting-started.md`, `docs/src/content/docs/concepts/tuning-retrieval.md`, `docs/src/content/docs/architecture.md`, `docs/src/content/docs/decisions/0032-operator-cli.md` (supersedes 0031), `planning/FUTURE.md`, `Makefile`, `scripts/quickstart.sh`, `scripts/dev-up.sh`, `scripts/stepwise-evals.sh`. Grep for any other hit. Pending intents that tell a later feature to run `tributary-import` get the new command in the same pass.
- Spokes: `go.mdc`, `corpus-import.mdc`, `docs.mdc`. The layout line in `general.mdc` and the `cmd/tributary-import` sentences in `corpus-import.mdc` are updated when this task makes them false. Cobra docs opened with the intent: https://cobra.dev/docs/tutorials/getting-started/ and https://cobra.dev/docs/explanations/philosophy/ .
- Slice the commits by command family. Suggested order: root and exit wrapper; `stack` plus serve-only `tributary`; `migrate`, `push`, `embed`; `eval`; `erd`; `import`; docs. Each command moves and loses its old main in one commit.
- Pitfall: `MarkFlagRequired` on `--kind`, or a one-required group that runs during `--help`, makes help exit 2. Test `import --help`, `sync --help`, and `embed check --help`.
- Pitfall: `--once` defaults to true. Disabling it is `--once=false`.
- Pitfall: a shared `rootCmd` leaks flag values between tests. Construct a new root each time.
- Pitfall: wrapping every `RunE` error as exit 2 turns a failed import into a usage error. Operational failures return `ExitError` with code 1.
- Pitfall: eval's current usage string says baselines are not built. The new help names the subcommands that exist.
- Reference: `planning/intents/F09.md` (D1–D11, D14).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-10
**Codebase snapshot:** main after F08 merge; three operator mains (`cmd/tributary` with serve/migrate/push/eval/embed, `cmd/tributary-import`, `cmd/erdgen`); `build.go` holds embedder/retriever constructors used by serve and eval.
**Feature:** F09
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: two binaries per F09 D1–D11. Server keeps `serve` and `version` on stdlib flags. Everything else is Cobra in `backend/cli`, invoked from `cmd/tributary-cli/main.go`. Import flags become `import manifest|export|sync`. JSON per-item import log is T58; keep today's plain-text failure list and summary in T57.
- Key paths: `backend/cli/` (new), `backend/stack/` (from `cmd/tributary/build.go`), `backend/cmd/tributary/` (serve-only dispatch + server build), `backend/cmd/tributary-cli/main.go`, delete `cmd/tributary-import` and `cmd/erdgen` when replaced.
- Invariants: no fetch in server (`corpus-import.mdc`); push missing token exit 1; import missing token exit 2; eval uses same retriever as serve via `stack`; tests use fakes, no network.

### Steps
1. Failing tests: `cmd/tributary/main_test.go` expects `migrate`/`eval` to work — change to expect exit 2; add `backend/cli/root_test.go` help/bad-flag smoke. → verify: new tests fail before edits.
2. Add `backend/stack` with `NewEmbedder`, `NewRetriever`, `NewRetrieverWithKeep` moved from `build.go`; unit test nil store and keep override. Update `serve.go` to import `stack`. → verify: `go test ./stack/...` passes.
3. Add `backend/cli`: `ExitError`, `Execute`, `NewRoot(Opts)` with injectable import/eval runners; promote cobra to direct require. Stub commands return "not wired" until wired. Add `cmd/tributary-cli/main.go`. → verify: `go test ./cli/...` passes.
4. Slim `cmd/tributary/main.go` to `serve` and `version` only; remove migrate/push/embed/eval files from that package (after their logic lives in `cli`). → verify: server tests pass.
5. Move `migrate`, `push`, `embed check` into `cli` (from existing files, package `cli`); move `push_test.go`, `embed_test.go` with them; wire Cobra commands; delete old handlers from `tributary` in same commit. → verify: tests pass.
6. Move eval tree (`eval.go`, `eval_controls.go`, `eval_floor.go`, `eval_replay.go`, `eval_judge_agreement.go`, research tests) into `cli`; register under `eval` parent; update usage strings to `tributary-cli eval`. → verify: `go test ./cli/... ./cmd/tributary/...` passes.
7. Move `erdgen` logic into `cli erd` (`--check` flag); delete `cmd/erdgen`; Makefile `erd`/`erd-check` use `./cmd/tributary-cli`. → verify: `make erd-check` against unchanged tree passes.
8. Port `tributary-import` parse/run into `cli import` subcommands; injectable `ImportRunner` for tests; port `main_test.go` table to Cobra `SetArgs`; delete `cmd/tributary-import` in same commit. → verify: import flag tests pass without network.
9. Docs, scripts, ADR 0032, `general.mdc` layout line, `corpus-import.mdc` pipeline bullet, grep cleanup; `docker/Dockerfile` unchanged (still builds server only). → verify: `make verify` green.

### Tests to add
- Server rejects `migrate`, `eval`, `push`, `embed` with exit 2.
- `cli` root: bare help 0, unknown command 2, `SilenceUsage` (stderr one line, no Usage body duplicate).
- Per-command help and bad-flag tests as files land.
- Import flag table ported from `cmd/tributary-import/main_test.go`.
- `stack` retriever nil store, keep override.

### Commit subjects
1. `F09 T57 S1 Add stack constructors shared by serve and eval.`
2. `F09 T57 S2 Add the tributary-cli Cobra root and main package.`
3. `F09 T57 S3 Restrict the server binary to serve and version.`
4. `F09 T57 S4 Move migrate push and embed check onto tributary-cli.`
5. `F09 T57 S5 Move the eval command tree onto tributary-cli.`
6. `F09 T57 S6 Move erd generation onto tributary-cli.`
7. `F09 T57 S7 Move import onto tributary-cli import subcommands.`
8. `F09 T57 S8 Update docs scripts and rules for the two binaries.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Package-level cobra root leaks flag state between tests — always `NewRoot`.
- `MarkFlagRequired("--kind")` breaks `import --help`.
- Treating all `RunE` errors as exit 2 — use `ExitError{Code:1}` for operational failures.
- Eval file move breaks `package main` unexported helpers — keep helpers unexported inside `cli`.

### Pause points
- none

### Out of scope
- JSON per-item import stderr (T58); compose image does not need `tributary-cli` until an operator asks (FUTURE systemd note only).

### Execute model recommendation
- medium/small — large file moves but mechanical; no new algorithms.

## Test Plan

- Table tests for the server binary: help, `version`, `serve` flag parse, and a rejected `migrate` / `eval` / `import`.
- Table tests for each CLI command: help exits 0; an unknown flag exits 2 as one line without the help body; missing args exit 2.
- Import tables: missing kind, bad kind, bad window, missing token (exit 2), unreadable config (exit 1), sync with both schedules, sync with neither, export `--external-id` with `--since`.
- A success-path test per command family injects the runner and asserts the resolved options. Eval, push, and embed tests that exist today move with the code and keep failing for the same reasons.
- `backend/stack` tests cover a nil store, a missing embedder config, and a keep override above the configured keep.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `backend/cmd` is `tributary` and `tributary-cli` only, and the tree matches F09 D4 and D7
- [x] Exit codes match F09 D6 and D9, including push's missing token at 1 and import's at 2
- [x] Serve and eval construct the retriever through `backend/stack`
- [x] README, the CLI reference, the evaluation page, `planning/FUTURE.md`, the scripts, and the two spokes describe the binaries that run
- [x] ADR 0032 supersedes 0031
- [x] Tests added or updated for new behavior, with no network and no paid API
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F09 T57 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify` green on branch `T57-operator-commands` at close-out (golangci-lint, `go test ./...`, frontend test + build, `tributary-cli erd --check`).

## Files Modified

`backend/stack/`, `backend/cli/`, `backend/cmd/tributary/` (serve-only), `backend/cmd/tributary-cli/`, `backend/corpus/run_test.go`, docs (CLI reference, architecture, evaluation, ADR 0032), `planning/FUTURE.md`, scripts, rules spokes, `tributary.example.yaml`, `Makefile`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F09 T57 S1 Record the F09 operator CLI planning revisions. | 90481ea |
| S2 | F09 T57 S2 Add stack constructors shared by serve and eval. | 23cc28f |
| S3 | F09 T57 S3 Restrict the server binary and add tributary-cli. | 55dbdf2 |
| S4 | F09 T57 S4 Update docs scripts and rules for the two binaries. | b71eb52 |
| S5 | F09 T57 S5 Finish CLI reference docs ADR 0032 and Cobra import tests. | 7e50114 |
| S6 | F09 T57 S6 Update the evaluation page for tributary-cli eval. | 3cd4a71 |
| S7 | F09 T57 S7 Record close-out for the operator command tree. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

1. `go -C backend run ./cmd/tributary migrate` — exit 2; stderr is one `tributary:` line naming an unknown command.
2. `go -C backend run ./cmd/tributary-cli migrate --help` — exit 0; stdout mentions `--config`.
3. `go -C backend run ./cmd/tributary-cli import --help` — exit 0; lists `manifest`, `export`, and `sync`.
4. `make erd-check` — exit 0; ERD matches migrations.

## Learnings

Dialectic: nothing to capture — mechanical binary split and doc sweep. Import JSON stderr lines and their proof tests are T58/T59.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
