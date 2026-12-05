# T51 — Report export

**Status**: InProgress
**Feature**: F07
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T50
**Next**: T52
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: question → plan review → cited report → export. This task proves the last
step: a finished report leaves Tributary as Markdown with resolvable `[^n]`
footnotes, a print-friendly HTML page (browser print / save as PDF) and an EPUB
with endnotes. It follows T50 because exports render the stored report, and
precedes T52 because the holistic proof walks the full path including exports. It
adds the export buttons to the report view.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-05 | started | Pending | InProgress | Markdown, print page, EPUB built with archive/zip | operator |

## Requirements

- [ ] Markdown export: footnote markers `[^n]` with one definition per footnote (source, locator, deep link, quote); every marker resolves and every definition is referenced (F08 D9).
- [ ] Print-friendly HTML page for a report: print CSS, endnotes with back-links, no app chrome when printed; served by the binary (F08 D9).
- [ ] EPUB export via a maintained Go EPUB library chosen and verified during /task-1-plan of T51 (must build with `CGO_ENABLED=0`); minimal CSS, endnotes, metadata (title from the question, date, language); pick from the candidates in `.cursor/rules/epub.mdc` and record the choice and its Docs URL there (F08 D9).
- [ ] Export endpoints (permission `research:run`, owner-only; route shape chosen during /task-1-plan) with correct `Content-Type` and `Content-Disposition`; available for `done` and partial reports only (F08 D9, D10).
- [ ] All model-produced text and quotes escaped for HTML/XHTML (print page XSS; EPUB well-formedness) (F08 D9; `security.mdc`).
- [ ] Whether the deployment display policy (quote length cap) applies to quotes in exports chosen during /task-1-plan (F02 D8).
- [ ] Export buttons on the report view: Markdown download, open print page, EPUB download; error state visible (F08 D10).
- [ ] Log export format and outcome per request; no report text at info level (`go.mdc` logging).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/report/` (Markdown, HTML print, EPUB renderers over the T50 report model), `internal/api/` (export handlers), `openapi/tributary.yaml`, `web/src/` (export buttons; print page route or server-rendered template — chosen during /task-1-plan), `.cursor/rules/epub.mdc` (new dependency spoke, written via the library decision).
- Spokes: `epub.mdc`, `harness.mdc`, `security.mdc`, `astro.mdc`, `go.mdc` (new dependency needs a reason and a docs spoke; static binary).
- Pitfall: EPUB zip must store `mimetype` first and uncompressed; XHTML content must be well-formed or readers reject it.
- Pitfall: footnote numbering must be identical across all three formats (one source of truth in the report model).
- Reference: `planning/intents/F08.md` (D9, D10).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-05
**Codebase snapshot:** `8abca7b` on `T51-report-export`
**Feature:** F07
**Behavior change:** yes
**Irreversible:** no

### Context for executor

All three formats render the one `internal/report.Report`. EPUB is built with `archive/zip` rather than a library; `epub.mdc` records why. The exports are served by the binary.

**Binding choices**

- Routes: `GET /v1/research/{id}/export.md`, `/export.html`, `/export.epub`, all `research:run` and owner-only.
- An export needs a stored report; a job without one is 404. `done`, `writing` and `reviewing` may have one; so may a `failed` job that wrote a partial report.
- The display policy does not trim quotes in an export. A report is the reader's document, not a snippet API.
- Content-Disposition filenames are ASCII and derived from the job id, so a title cannot break the header.

### Steps

1. Exports in `internal/report` with the structure tests.
2. Export routes and handlers.
3. Export buttons on the report view.
4. Docs.

### Commit subjects

1. `F07 T51 S1 Record the report export plan.`
2. `F07 T51 S2 Render a report as Markdown, print HTML, and EPUB.`
3. `F07 T51 S3 Download a report as Markdown, HTML, or EPUB.`
4. `F07 T51 S4 Document the report exports.`
5. `F07 T51 S5 Record close-out for report export.`

### Verify commands

- `make verify`

### Pause points

- none

### Out of scope

- PDF rendering. The print page is what a browser saves as PDF.

## Test Plan

- Markdown structure test: parse markers and definitions; every `[^n]` has exactly one definition and vice versa; golden file for a fixture report.
- Print page test: handler returns 200 with print stylesheet, endnote anchors and back-links; injected `<script>` in fixture text is escaped.
- EPUB structural check in Go: zip opens; `mimetype` first and stored; `META-INF/container.xml` points to the OPF; manifest/spine/nav present; every XHTML file parses as XML; endnote links resolve.
- EPUBCheck optional: a local-only make target or script runs it when installed; not in `make verify` or CI.
- Handler tests: 401/403/404; export of a non-finished job refused; headers correct.
- Cross-format test: same footnote count and numbering in all three outputs.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A finished report downloads as Markdown whose footnotes all resolve.
- [ ] The print page renders and prints cleanly (manual check: browser print preview / save as PDF).
- [ ] The EPUB passes the structural check (and EPUBCheck when available locally).
- [ ] Export buttons work from the report view.
- [ ] Docs: research mode concept page gains exports; research API reference and OpenAPI updated for export endpoints; README dependency table + `epub.mdc` added for the chosen library.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F07 T51 Sn One sentence.`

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
| S1 | Record the report export plan. | — |
| S2 | Render a report as Markdown, print HTML, and EPUB. | — |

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
