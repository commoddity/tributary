# T45 — Method documents

**Status**: InProgress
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

## Requirements

- [ ] Method document format: Markdown file with YAML front matter `name`, `description`, `when_to_use` (all required, non-empty); body = the investigation procedure in prose (F08 D3).
- [ ] Loader in `internal/skills`: parse front matter + body; reject a file with missing/empty fields, duplicate `name`, or over a size cap, with an error naming the file; results sorted by `name` (never map order) (F08 D3).
- [ ] Two sources: shipped examples embedded with `go:embed`, plus zero or more operator directories from config (e.g. `research.method_dirs`); operator methods live outside tracked files. Override rule when an operator `name` collides with a shipped one: chosen during /task-1-plan (F08 D3).
- [ ] Ship at least three neutral, generic examples: *build a timeline*, *compare sources*, *literature review*. No corpus, website, publisher or person names; private-term scan passes (F08 D3).
- [ ] API for consumers: list summaries (`name`, `description`, `when_to_use`) for the planner prompt and method picker; get full body by `name` for harvest/writer prompts; unknown name → typed error (F08 D3, D4).
- [ ] Directory reads are bounded: only `*.md` files directly in each configured directory; behaviour for missing directory (startup error vs warning) chosen during /task-1-plan (F08 D3).
- [ ] Optional `glossary` front-matter block: a mapping of term → sense. Absent is valid. A non-mapping, an empty term or an empty sense is a validation error naming the file (F08 D11).
- [ ] Method bodies are retrievable by `name` for injection into the harvest, writer and reviewer prompts, not only the planner (F08 D11).
- [ ] Startup log: count of methods loaded per source at info level; never method bodies (F08 D3).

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

- [ ] Shipped examples load from the binary with no configuration.
- [ ] An operator directory configured in config adds methods without code changes; invalid files fail with a message naming the file.
- [ ] Planner-facing summaries and full bodies are retrievable by `name`.
- [ ] Docs: method documents guide (format, front matter fields, where operators put private methods, config key) added; configuration reference updated.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T45 Sn One sentence.`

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
| S1 | Record the method document plan. | — |
| S2 | Load method documents from front matter. | — |
| S3 | Read operator method directories from configuration. | — |
| S4 | Log method counts when the server starts. | — |
| S5 | Document how method files are loaded. | — |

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
