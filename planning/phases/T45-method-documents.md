# T45 — Method documents

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T44
**Next**: T46
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the first
precondition of the path: the method documents ("skills") the planner chooses from
exist, parse and validate. It delivers the `internal/skills` loader, the shipped
neutral example methods and the config key for operator method directories. It
comes first because it is pure core with no database, model or UI dependency, and
T47 (planner), T48 (method picker), T49 (harvest) and T50 (writer) all read
method documents.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | planned | Pending | Planned | Loader, three embedded examples, operator dirs, startup log | operator |
| 2026-12-05 | started | Planned | InProgress | Execute the loader, the config key, and the startup log | operator |
| 2026-12-05 | completed | InProgress | Done | Loader, config key, startup log, and the method page | operator |

## Requirements

- [x] Method document format: Markdown file with YAML front matter `name`, `description`, `when_to_use` (all required, non-empty); body = the investigation procedure in prose (F07 D3).
- [x] Loader in `internal/skills`: parse front matter + body; reject a file with missing/empty fields, duplicate `name`, or over a size cap, with an error naming the file; results sorted by `name` (never map order) (F07 D3).
- [x] Two sources: shipped examples embedded with `go:embed`, plus zero or more operator directories from config (`research.method_dirs`); operator methods live outside tracked files. An operator file replaces a shipped method of the same name. Two operator files with the same name are an error (F07 D3).
- [x] Ship at least three neutral, generic examples: *build a timeline*, *compare sources*, *literature review*. No corpus, website, publisher or person names; private-term scan passes (F07 D3).
- [x] API for consumers: list summaries (`name`, `description`, `when_to_use`) for the planner prompt and method picker; get full body by `name` for harvest/writer prompts; unknown name → typed error (F07 D3, D4).
- [x] Directory reads are bounded: only `*.md` files directly in each configured directory. A missing directory is a startup error naming the path (F07 D3).
- [x] Optional `glossary` front-matter block: a mapping of term → sense. Absent is valid. A non-mapping, an empty term or an empty sense is a validation error naming the file (F07 D11).
- [x] Method bodies are retrievable by `name` for injection into the harvest, writer and reviewer prompts, not only the planner (F07 D11).
- [x] Startup log: count of methods loaded per source at info level; never method bodies (F07 D3). `methods_loaded` with `embedded` and `operator`.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/skills/` (loader, types, tests), embedded examples directory (path chosen during /task-1-plan, e.g. `internal/skills/examples/*.md`), `internal/config` (method dirs key), `docs/` method documents guide.
- Spokes: `harness.mdc` (neutral examples only, operator methods outside tracked files), `go.mdc`, `private-material.mdc` (neutral wording), `docs.mdc`.
- Front matter parsing: prefer a YAML library already in `go.mod` (from T02 config); new dependency only with a reason.
- Pitfall: example methods must stay generic; do not copy wording from `.private/` or any operator method.
- Reference: `planning/intents/F08.md` (D3, D4).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `0272691` on `T45-method-documents` (branched from the T44 close-out, which is `main` plus that close-out)
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Build the method-document loader the planner, harvester, writer and reviewer will call. No job, no model, no retrieval. The stub's "F08 D3 / D11" citations are the pre-renumber names. Obey `planning/intents/F07.md` decisions 3 and 11.

A method file is Markdown. It starts with a YAML front matter block between `---` lines. Required keys, each non-empty after trim: `name`, `description`, `when_to_use`. The body after the closing `---` is the procedure and must be non-empty after trim. Optional `glossary` is a mapping of term to sense. Absent is valid. A non-mapping, an empty term, or an empty sense is an error. Unknown front-matter keys are errors.

The repo ships three examples via `go:embed`. An operator adds directories with `research.method_dirs`, a comma-separated string of paths, same shape as `links.deny_hosts`. The config walker accepts scalars only (`internal/config/config.go` rejects a non-scalar). Empty means shipped examples only. A configured directory that does not exist is an error from `Load`, and `serve` returns 1 before it opens the database. Only `*.md` files directly in each directory are read. Subdirectories and other names are ignored.

**Binding choices**

- An operator file whose `name` matches a shipped example replaces that example. Two operator files with the same `name` are an error naming both paths. Two shipped examples with the same `name` cannot occur; a test locks the three shipped names as unique.
- Whole-file cap is 64 KiB. Over that, the error names the file and does not parse the rest.
- `name`, `description` and `when_to_use` are trimmed, must be non-empty, must not contain a newline, and must be at most 200 runes (`name`) or 500 runes (the other two).
- Results are sorted by `name` with `slices.SortFunc`. Never rely on map order.
- The startup log is one info line, component `skills`, message `methods_loaded`, attributes `outcome=loaded`, `embedded` count, `operator` count. Counts are methods in the final catalog. An overridden shipped example counts as operator. Do not log bodies, names, or paths.

### Key files

- `internal/skills/load.go` — `Load`, `Catalog`, `Get`, `List`, `LogLoaded`
- `internal/skills/load_test.go`
- `internal/skills/examples/build-a-timeline.md`
- `internal/skills/examples/compare-sources.md`
- `internal/skills/examples/literature-review.md` (this one carries a glossary)
- `internal/config/config.go` — section `research`, key `method_dirs`, env `TRIBUTARY_RESEARCH__METHOD_DIRS`, field `ResearchMethodDirs []string`
- `internal/config/config_test.go`
- `tributary.example.yaml` — the key, default empty
- `cmd/tributary/main.go` — `serve` calls `skills.Load` immediately after `config.Load`, before the database check
- `cmd/tributary/main_test.go` — missing directory exits 1 and names the path
- `docs/src/content/docs/reference/method-documents.md` — replace the "planned" stub
- `docs/src/content/docs/reference/configuration.md` — a Research section for this key only

### Invariants

- Decode front matter with `go.yaml.in/yaml/v4` (`yaml.Load`, `WithKnownFields`, `WithUniqueKeys`), already required by `internal/config`. No new module.
- Do not read `.private/`. Example prose is generic: concepts and relations before any search, read the surrounding section, keep a disagreement open with a source on each side, cite the passage. No person, publisher, or corpus name.
- Operator paths stay out of tracked files. Tests use `t.TempDir()`.
- `Get` of an unknown name returns a typed error, `ErrNotFound`, wrapping nothing from the disk.
- `List` returns `name`, `description`, `when_to_use` only. `Get` returns those, the body, and the glossary.

### Steps

1. Add `internal/skills/load_test.go` covering: a valid temp file; each required field missing or blank; malformed front matter; unknown key; glossary that is not a mapping; empty glossary term; empty sense; file over 64 KiB; duplicate operator names; operator name replacing a shipped example; non-`.md` and a subdirectory ignored; missing directory names the path; `List` sorted by name; `Get` unknown name is `ErrNotFound`; the three embedded examples load, and `literature-review` has a glossary. → verify: `go test ./internal/skills/ -count=1` fails because the package behavior is absent.
2. Implement `Load` and the three example files until that test passes. → verify: `go test ./internal/skills/ -count=1` passes.
3. Commit the loader and its tests. → verify: `make verify` green and the subject is `F07 T45 S2 Load method documents from front matter.`
4. Add a failing config test: `research.method_dirs` splits on commas, trims, drops empty pieces, and a YAML sequence is an unknown/invalid value. → verify: `go test ./internal/config/ -count=1 -run 'MethodDir'` fails.
5. Add the key to `allowed`, `envKeys`, `defaults`, and `loadResearch`. → verify: the config test passes.
6. Commit the config key. → verify: subject `F07 T45 S3 Read operator method directories from configuration.`
7. Add `TestServeRejectsMissingMethodDir` in `cmd/tributary/main_test.go`. → verify: it fails because `serve` does not load methods yet.
8. Call `skills.Load(cfg.ResearchMethodDirs)` in `serve` before the database check. On error, write `tributary: %v` to stderr and return 1. On success, log with `LogLoaded` on component `skills`. → verify: the serve test passes.
9. Commit the startup check. → verify: subject `F07 T45 S4 Log method counts when the server starts.`
10. Replace `docs/src/content/docs/reference/method-documents.md` and add the key to `docs/src/content/docs/reference/configuration.md`. Body links use the `/tributary/` base. → verify: the pages name `research.method_dirs`, the three examples, the front matter, and that private files stay outside the repo.
11. Commit the docs. → verify: subject `F07 T45 S5 Document how method files are loaded.`

The plan file itself is committed first as `F07 T45 S1 Record the method document plan.` when execute finds it uncommitted.

### Tests to add

- `TestLoad` table in `internal/skills/load_test.go` for the cases in step 1.
- `TestLoadEmbeddedExamples` for the three shipped files.
- Config cases in `internal/config/config_test.go`.
- `TestServeRejectsMissingMethodDir` in `cmd/tributary/main_test.go`.

### Commit subjects

1. `F07 T45 S1 Record the method document plan.`
2. `F07 T45 S2 Load method documents from front matter.`
3. `F07 T45 S3 Read operator method directories from configuration.`
4. `F07 T45 S4 Log method counts when the server starts.`
5. `F07 T45 S5 Document how method files are loaded.`
6. `F07 T45 S6 Record close-out for method documents.`

### Verify commands

- `go test ./internal/skills/ ./internal/config/ ./cmd/tributary/ -count=1`
- `make verify` before each product commit

### Risks / pitfalls

- `yaml.Load` on a struct with `WithKnownFields` rejects unknown keys. Do not decode into `map[string]any` and then hope.
- A glossary key that is present and null is not a mapping. Fail it.
- Config values are strings. Do not add a YAML sequence for paths.
- `serve` must fail on a bad method dir before `store.Open`, or a test that has no database will hang or fail for the wrong reason.
- Example text must stay generic. The private-term scan runs in the commit hook.

### Pause points

- none

### Out of scope

- The research job, planner, checkpoint, harvest, writer, and `research.context_budget_tokens`.
- Loading methods anywhere except `serve`. `migrate` and `eval` do not need them.

### Size note

One capability: load and validate method files. Config and the startup log are the wiring that capability needs, not a second product.

## Test Plan

- Table-driven loader tests with `t.TempDir()` fixtures: valid file; each required field missing/empty; malformed front matter; duplicate `name` across sources; oversize file; non-`.md` and subdirectory files ignored; name collision follows the chosen override rule.
- Ordering test: output sorted by `name` regardless of file system order.
- Embedded examples test: every shipped example loads and validates; list contains the three named examples.
- `Get` unknown name returns the typed error.
- Private-term scan over the examples: `scripts/check-private-terms.sh`.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Shipped examples load from the binary with no configuration. `TestLoadEmbeddedExamples`.
- [x] An operator directory configured in config adds methods without code changes; invalid files fail with a message naming the file. `TestLoadFileCases`, `TestServeRejectsMissingMethodDir`.
- [x] Planner-facing summaries and full bodies are retrievable by `name`. `Catalog.List` and `Catalog.Get`.
- [x] Docs: method documents guide (format, front matter fields, where operators put private methods, config key) added; configuration reference updated.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T45 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S5 via the pre-commit hook (lint 0 issues, `go test`, web tests, web build, `go build`). Toolchain present: `Makefile` `verify`, `lefthook.yml`, `.golangci.yml`.

Definition of done: acceptance criteria checked. Behavior is covered by tests that failed before the production edit (`Load` undefined, `ResearchMethodDirs` undefined, `serve` exited on a missing issuer instead of the method path).

Security: operator method files are untrusted local input. The loader caps each file at 64 KiB, rejects a bad front matter before use, and does not pass the text to a shell or a query. This is not an HTTP path. No new dependency, secret, or destructive change. The commits revert with `git revert`.

Observability: `serve` logs `methods_loaded` at info with `outcome=loaded`, `embedded`, and `operator` before it opens the database. A bad directory is a stderr line and exit 1. No method body is logged.

Dialectic: graph refreshed by the post-commit hook. One YAML decode failure was visible from the error text (`field source not found in type Node`) and was fixed in the same slice by walking the mapping. Mode A: no trigger past one obvious failure. Mode B: the harness spoke already describes method documents. Nothing to capture — session was routine.

Downstream: `docs/src/content/docs/reference/method-documents.md` and the configuration page state `research.method_dirs`. README points at `tributary.example.yaml` for keys and does not name this key itself. `FUTURE.md` does not describe method loading. Reality notes on T47–T50 name `skills.Load`.

Feature sweep: not last task.

## Files Modified

- `internal/skills/load.go`, `internal/skills/load_test.go`
- `internal/skills/examples/build-a-timeline.md`, `compare-sources.md`, `literature-review.md`
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `cmd/tributary/main.go`, `cmd/tributary/main_test.go`
- `docs/src/content/docs/reference/method-documents.md`
- `docs/src/content/docs/reference/configuration.md`
- `planning/phases/T45-method-documents.md`, `INDEX.md`
- Reality notes in T47, T48, T49, T50

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the method document plan. | `fdb7635` |
| S2 | Load method documents from front matter. | `4884c0b` |
| S3 | Read operator method directories from configuration. | `09a62f9` |
| S4 | Log method counts when the server starts. | `927383f` |
| S5 | Document how method files are loaded. | `4fa66be` |
| S6 | Record close-out for method documents. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

1. Load the shipped methods.

   ```bash
   go test ./internal/skills/ -count=1 -run TestLoadEmbeddedExamples
   ```

   Success: the line ends in `ok`.

2. Reject a missing operator directory before any database connection.

   ```bash
   dir=$(mktemp -d)
   sed 's#method_dirs: ""#method_dirs: /tmp/tributary-methods-missing#' tributary.example.yaml > "$dir/tributary.yaml"
   go run ./cmd/tributary serve --config "$dir/tributary.yaml"; echo "exit $?"
   ```

   Success: exit status 1, stderr contains `/tmp/tributary-methods-missing`, and there is no `database_check` log line.

## Learnings

Nothing to capture — session was routine. The loader rejects a bad file by name, and the tests cover that. No spoke change.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
