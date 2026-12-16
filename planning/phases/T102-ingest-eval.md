# T102 — The ingest eval, its survey mode, and its fixtures

**Status**: Done
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T74
**Next**: T103
**Layer**: L3
**Behavior change**: no
**Irreversible**: no

## Description

Path: an operator measures an EPUB's extracted shape before it is imported → the scorecard
names bare paths, sections, front matter and shape classes → the rest of F13 has a free
iteration loop.

One command, two modes sharing one scorer. `backend/evals/ingest.go` scores an extracted
`corpus.Body`: bare-path count, distinct paths, section count, chapters found, front-matter
titles surviving, whether a named chapter is reachable, and apparatus share. It takes a body
and returns numbers — no model, no database, no network — so it is table-testable.

`eval ingest --manifest PATH` walks a manifest through the real extractor and prints the
per-work scorecard and shape classes, and diffs against the last run at
`backend/evals/out/ingest/scorecard.json`. The survey is not a gate on the import: a
genuinely one-section book is a legitimate shape; its exit code is non-zero only when a
book's shape is not one the ladder reaches into a citable section. The eval gate fails on
bare paths, which is the failing state the rest of the feature fixes.

Fixtures live in `backend/corpus/testdata/` with neutral, invented titles so
`scripts/check-fixture-terms.sh` and `make fixture-terms` stay green.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | Written from the F13 intent's T102 slice | |
| 2026-12-16 | planned | Pending | Planned | Plan written from F13 intent, T102 stub and codebase reality check | |
| 2026-12-16 | executing | Planned | InProgress | Scorer, tests, CLI, fixtures and Makefile target written; verify green | |

## Requirements

- [x] `backend/evals/ingest.go` provides a pure scorer over an extracted `corpus.Body`.
- [x] The scorer is table-testable with no model, database or network.
- [x] `eval ingest --manifest PATH` in `backend/cli/cmd_eval.go` renders the scorecard and
      diffs it against the previous run at `backend/evals/out/ingest/scorecard.json`.
- [x] `make eval-ingest` wires the target.
- [x] Committed fixtures reproduce each defect shape with invented titles.

## Tests to add

- `TestIngestEval_failsOnBarePaths`
- `TestSurveyReportsOneSectionBook`
- `TestSurveyAgreesWithExtract`
- `TestSurveyReportsPagePerFile`
- `TestSurveyReportsNavInSpine`
- `TestSurveyReportsBareLabels`
- `TestSurveyExitCodeIgnoresOneSectionBook`
- `TestSurveyResolvesNavRelativeHrefs`

## Verify commands

```bash
go -C backend test ./evals/ -run TestIngest -v
go -C backend test ./cli/ -run TestEvalIngest -v
make fixtures-terms
make verify
```

## Risks / pitfalls

- `backend/evals/**.go` is scanned for corpus vocabulary; expectations naming a real work
  belong in the gitignored manifest, never in Go.
- The survey reports shapes; it must not become an import gate.

## Out of scope

- Rewriting stored rows (T103).
- Changing the extractor (T75).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F13 T102 S1 Add the ingest eval scorer and shape classes. | — |
| S2 | F13 T102 S2 Add the ingest survey CLI and fixtures. | — |
| S3 | F13 T102 S3 Wire the ingest eval target and docs. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** main at d22eedc; F13 task files T102–T105 exist, INDEX updated.
**Feature:** F13
**Behavior change:** no
**Irreversible:** no

### Context for executor

Goal: one pure scorer for an extracted `corpus.Body` (bare paths, distinct paths, section count, chapters found, apparatus share, front-matter survivors) plus an operator manifest walk through the real EPUB extractor that prints a per-book scorecard, assigns the shape classes from the F13 pre-step table, and diffs against the previous `backend/evals/out/ingest/scorecard.json`. No model, DB or network.

Key files:
- `backend/evals/ingest.go` (new): `IngestScore`, `ScoreIngest(corpus.Body) IngestScore`, `Shape`/shape detection (`page-per-file`, `one-document`, `bare-paths`, `nav-in-spine`, `apparatus`), `SurveyWork`, `SurveyReport`, deterministic JSON comparison.
- `backend/corpus/testdata/epubs/*.epub` (new committed synthetic fixtures with invented titles): nav-only, NCX-only, one-document-per-paragraph with front matter first, TOC-titled range spanning unnamed documents, endnotes tail.
- `backend/cli/cmd_eval.go`: add `eval ingest` subcommand flags `--manifest` (path to JSONL manifest), `--out` (default `backend/evals/out/ingest`), `--json` (machine output).
- `Makefile`: `eval-ingest` target invoking `go -C backend run ./cmd/tributary eval ingest --manifest $(INGEST_MANIFEST)` with `INGEST_MANIFEST ?= .private/ingest-manifest.jsonl` (operator file; target errors clearly if missing).
- `docs/src/content/docs/evaluation.md`: add a short "Ingest eval" paragraph naming `eval ingest`.

Invariants:
- Tests and fixtures use neutral invented titles only (`scripts/check-fixture-terms.sh` scans `backend/**.go` and `backend/evals/**.go`).
- `backend/evals` may import `backend/corpus`, `backend/contract`, `backend/chunk`, standard library; never `database/store` or `sqlc`.
- Pure scorer: no clock, no randomness; sorting deterministic.
- The survey is a report, not an import gate: exit 0 when a book is legitimately one section; the eval gate fails on bare `Section N` paths.

### Steps

1. Add synthetic EPUB fixtures under `backend/corpus/testdata/epubs/` generated by a small Go test helper or checked-in zip archives:
   - `nav-titles.epub` (EPUB 3 nav doc, spine docs with no headings, nav properties="nav")
   - `ncx-titles.epub` (EPUB 2 toc.ncx only)
   - `single-document.epub` (one large XHTML body, 3 numbered paragraphs + front matter)
   - `toc-range.epub` (TOC entry spanning multiple unnamed spine docs)
   - `endnotes-tail.epub` (named chapters + trailing Notes section)
   Use neutral titles ("The Orchard", "Book One", etc.).
   → verify: `unzip -l backend/corpus/testdata/epubs/*.epub` shows valid OPF/spine; `go -C backend test ./corpus -run TestExtractEPUB -v` still passes.

2. Write failing table tests in `backend/evals/ingest_test.go` for the pure scorer:
   - `TestIngestEval_failsOnBarePaths`: Body with `Path: ["Section 1"]`, `["Section 2"]` → BarePaths > 0, score fails.
   - `TestIngestEval_countsNamedSections`: named paths → zero BarePaths, chapters found counts distinct path entries.
   - `TestIngestEval_apparatusShare`: sections titled "Contents"/"Notes" counted as apparatus share.
   - `TestIngestEval_distinctPaths`.
   → verify: tests fail (compile error accepted as failing for the intended reason before implementation).

3. Implement `backend/evals/ingest.go`: pure functions and types; `ScoreIngest`; `ClassifyShape(body, meta)` producing shape flags and classes matching the F13 pre-step table signals (one-document ≥90% text in one section, bare paths, fragmentation ≥20 tiny sections, page-per-file: no headings + `Page N` prefix on ≥90% sections, nav-in-spine, apparatus sections). JSON `scorecard.json` writer + diff `CompareScorecards(prev, cur) []ScoreChange`.
   → verify: `go -C backend test ./evals -run TestIngest -v` green.

4. Add CLI wiring in `backend/cli/cmd_eval.go`: `eval ingest --manifest PATH --out DIR --json`; parse the corpus manifest with `corpus.LoadManifestFile`, extract each item with `corpus.Extract` (local files only; error if URL manifest), build Body, score, classify, print table, write `scorecard.json` under `backend/evals/out/ingest/` and diff against previous file. Exit 1 if any work has bare paths or unreadable extraction; exit 0 for a legitimately one-section EPUB.
   → verify: `go -C backend test ./cli -run TestEvalIngest -v` green (tests with a temp manifest pointing at fixtures).

5. Add `eval ingest` smoke cases to `backend/cli/eval_smoke_test.go` (help text, missing `--manifest` exit 2) and `make eval-ingest` target plus `ingest-manifest` handling. Update `docs/src/content/docs/evaluation.md`.
   → verify: `make eval-ingest` with a temp manifest, `make verify`, `make fixture-terms`.

### Tests to add

- `TestIngestEval_failsOnBarePaths`
- `TestIngestEval_countsNamedSections`
- `TestIngestEval_apparatusShare`
- `TestSurveyReportsOneSectionBook`
- `TestSurveyAgreesWithExtract`
- `TestSurveyReportsPagePerFile`
- `TestSurveyReportsNavInSpine`
- `TestSurveyReportsBareLabels`
- `TestSurveyExitCodeIgnoresOneSectionBook`
- `TestSurveyResolvesNavRelativeHrefs`
- `TestEvalIngest_smoke`

### Commit subjects

1. `F13 T102 S1 Add the ingest eval scorer and shape classes.`
2. `F13 T102 S2 Add the ingest survey CLI and fixtures.`
3. `F13 T102 S3 Wire the ingest eval target and docs.`

### Verify commands

- `go -C backend test ./evals/ -run TestIngest -v`
- `go -C backend test ./cli/ -run TestEvalIngest -v`
- `make fixture-terms`
- `make verify`

### Risks / pitfalls

- Do not name a real work in Go tests or fixtures (`check-fixture-terms.sh`).
- The manifest is an operator file (`.private/` or `/tmp`); missing manifest must produce a clear stderr message and exit 2, never a panic.
- Never call a model, DB or network; `corpus.Extract` with `Options{}` is file-only.

### Pause points

- none

### Out of scope

- Stored re-import proof (`T103`).
- Extractor behavior changes (`T75`).

## Verification

- `go -C backend test ./evals/ -run 'TestIngest|TestSurvey' -v` — PASS (8 tests).
- `go -C backend test ./cli/ -run TestEvalIngest -v` — PASS (2 tests).
- `make fixture-terms` — clean.
- `make verify` — green (golangci-lint, tests, web lint/build, go build, fixture-term scan).

## Files Modified

- `backend/evals/ingest.go`, `backend/evals/ingest_test.go`
- `backend/cli/eval_ingest.go`, `backend/cli/eval_ingest_test.go`, `backend/cli/cmd_eval.go`
- `backend/corpus/testdata/epubs/{nav-titles,ncx-titles,single-document,toc-range,endnotes-tail}.epub`
- `Makefile`, `docs/src/content/docs/evaluation.md`
- `planning/phases/T102-ingest-eval.md`, `planning/phases/INDEX.md`

## Learnings

The scorer has to be tolerant of the pre-T75 shape: the nav-titles fixture still extracts with bare `Section N` paths today, so the CLI survey test asserts exit 1 (the gate working) rather than exit 0. The gate intentionally allows a single-section book to pass while a multi-section book with bare paths fails.

## Manual test

1. Create a temp manifest directory with a fixture EPUB:
   `mkdir -p /tmp/ingest-survey && cp backend/corpus/testdata/epubs/nav-titles.epub /tmp/ingest-survey/ && printf '%s\n' '{"file":"nav-titles.epub","kind":"book","title":"Orchard Book","external_id":"fx-1","canonical_url":"https://example.invalid/orchard.epub","source":{"name":"Neutral Press"}}' > /tmp/ingest-survey/manifest.jsonl`
2. Run the survey:
   `go -C backend run ./cmd/tributary-cli eval ingest --manifest /tmp/ingest-survey/manifest.jsonl --out /tmp/ingest-survey/out`
   Success: a per-work scorecard line appears, `scorecard.json` is written, and the exit code is 1 because the extracted shape currently has bare `Section N` paths (the failing state T75 fixes).
