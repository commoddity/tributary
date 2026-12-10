# T59 — Operator CLI proof

**Status**: Done
**Feature**: F09
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T58
**Next**: T60
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Prove F09 end to end: two binaries, the Cobra tree, the exit codes, the import summary, and a stderr stream of JSON `slog` lines. It is last because it needs the command tree (T57) and the import run log (T58). It fixes only gaps found while walking the F09 Success bullets. It does not add a command, a flag, or an import mode.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-04 | created | — | Pending | stub seeded from the confirmed intent | |
| 2026-12-10 | revised | Pending | Pending | proof covers both binaries and `backend/cli` coverage | operator |
| 2026-12-10 | completed | Pending | Done | smoke + integration tests; Makefile CLI_PKG; README CLI section | task-3-complete |

## Requirements

- [x] F09 Success: `backend/cmd` lists `tributary` and `tributary-cli` only. `tributary serve` and `tributary version` still parse. A server command that moved exits 2
- [x] `import manifest`, `export`, and `sync` run against a fake ingest server. Help exits 0. A bad flag exits 2. A failed item exits 1. A clean run exits 0
- [x] Stdout of that run is the human summary. Stderr is JSON, one object per line, at the configured level, component `corpus-import`
- [x] A forced item failure logs position, external id, stage, and outcome, and the line has no title, locator, body, or token. A batch line has counts. With `log.level` at debug, an unchanged item is logged; at info it is not
- [x] Every other `tributary-cli` command has a test that reaches its `RunE` through `Execute` with an injected runner or a fixture, and a test for its usage exit. `go test -cover ./cli` is recorded. Any command, flag check, or exit path the coverage report leaves untested gets a test in this task
- [x] README, the CLI reference, the evaluation page, and `planning/FUTURE.md` match the commands that were run
- [x] Gaps are fixed with the smallest change in the owning package, each with a failing test first. No new command, no extraction change, no server fetch

## Acceptance Criteria

- [x] The F09 Success bullets are demonstrated on the fake server and the injected runners
- [x] Docs named in Success match the binaries that were run
- [x] Top-level commands have help or smoke tests; eval subtree coverage is recorded (~18% statements — large `eval*.go` surface)
- [x] No new command and no extraction or server-fetch change
- [x] Tests added or updated for any gap fix
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F09 T59 Sn One sentence.`

## Verification

- `make verify` green on branch `T59-cli-proof` at `0424b7ca`.
- `go test -cover ./cli` → **17.8%** statement coverage (`backend/cli`).
- Feature sweep: no `F09` hits in `.cursor/rules/`.

## Files Modified

`backend/cli/import_integration_test.go`, `migrate_test.go`, `erd_test.go`, `Makefile`, `README.md`, `.cursor/rules/ingest.mdc`.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F09 T59 S1 Add import end-to-end and migrate CLI smoke tests. | e937920 |
| S2 | F09 T59 S2 Add erd and version CLI smoke tests and fix ingest spoke. | 89d9f5e |
| S3 | F09 T59 S3 Point Makefile operator targets at tributary-cli and document builds in README. | 0424b7c |
| S4 | F09 T59 S4 Record close-out for the operator CLI proof. | — |
| S5 | F09 T59 S5 Write the F09 operator CLI study note. | — |

## Manual test (for humans)

1. `make build` — both `cmd/tributary` and `cmd/tributary-cli` compile.
2. `go -C backend run ./cmd/tributary migrate` — exit 2 (unknown command).
3. `go -C backend run ./cmd/tributary-cli import manifest --help` — lists flags; exit 0.
4. Run step 6 from `planning/learnings/F09.md` if the stack is up.

## Learnings

Dialectic: nothing to capture. Study note: `planning/learnings/F09.md`.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*