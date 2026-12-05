# T51 — Report export

**Status**: Done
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
| 2026-12-05 | completed | InProgress | Done | Three exports, three routes, export buttons | operator |

## Requirements

- [x] Markdown export: footnote markers `[^n]` with one definition per footnote (source, locator, deep link, quote); every marker resolves and every definition is referenced (F07 D9). `TestMarkdownFootnotesResolveBothWays`.
- [x] Print-friendly HTML page: print CSS, endnotes with anchors, no app chrome; served by the binary (F07 D9). `TestPrintHTMLEscapesAndLinks`.
- [x] EPUB export. No library was adopted: `internal/report/epub.go` writes the package with `archive/zip`, which keeps `CGO_ENABLED=0` and gives a deterministic identifier. `.cursor/rules/epub.mdc` records the decision and the rejected candidates (F07 D9).
- [x] Export endpoints with the right `Content-Type` and `Content-Disposition`, `research:run`, owner-only, 404 when there is no report (F07 D9, D10).
- [x] All model-produced text and quotes are escaped for HTML and XHTML (F07 D9). `TestPrintHTMLEscapesAndLinks` asserts an injected script is shown, not run.
- [x] The display policy does not trim export quotes: the report is the reader's document, and its quote is the checked span (F07 D8).
- [x] Export buttons on the report view: Markdown, print page, EPUB (F07 D10).
- [x] The export logs its format and outcome, and never the report text.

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

- [x] A finished report downloads as Markdown whose footnotes all resolve.
- [x] The print page renders with print styles and endnotes (`TestPrintHTMLEscapesAndLinks`).
- [x] The EPUB passes the structural check in `export_test.go` (mimetype, container, package, well-formed XHTML, two-way endnotes). EPUBCheck stays optional.
- [x] Export buttons work from the report view (`ResearchReportView.test.ts`).
- [x] Docs: the research concept page has an Exports section; OpenAPI has the three routes; `epub.mdc` records that no library is used.
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `F07 T51 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

`make verify` green on S1–S4 via the pre-commit hook (lint 0, Go tests, 293 web tests, web build, `go build`). `yarn typecheck` clean.

Security: exports are owner-only and 404 for another caller or a job with no report. Every model-produced string is escaped before it reaches HTML or XHTML, and the print page sets a `default-src 'none'` CSP. The EPUB carries no scripts and no remote resources. Filenames are built from the job id, so a title cannot break `Content-Disposition`.

Observability: `research_export` logs `outcome=written` with the job id and the format. Report text is not logged.

Dialectic: nothing to capture — session was routine. The EPUB is written directly with `archive/zip` rather than a library, which keeps output deterministic; `epub.mdc` records the rejected candidates.

Downstream: the research concept page has an Exports section. OpenAPI has the three export routes. T52's proof walks them.

Feature sweep: not last task.

## Files Modified

- `internal/report/html.go`, `epub.go`, `hash.go`, `export_test.go`
- `internal/api/research.go`, `research_test.go`
- `internal/research/service.go`
- `cmd/tributary/routes_test.go`
- `openapi/tributary.yaml`
- `web/src/lib/research.ts`, `web/src/components/ResearchReportView.vue` and its test, `web/src/views/ResearchView.vue`
- `docs/src/content/docs/concepts/research.md`
- `.cursor/rules/epub.mdc`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the report export plan. | `241b463` |
| S2 | Render a report as Markdown, print HTML, and EPUB. | `3b9653b` |
| S3 | Download a report as Markdown, HTML, or EPUB. | `dc11453` |
| S4 | Document the report exports. | `e815d18` |
| S5 | Record close-out for report export. | — |

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the report export plan. | — |
| S2 | Render a report as Markdown, print HTML, and EPUB. | — |
| S3 | Download a report as Markdown, HTML, or EPUB. | — |
| S4 | Document the report exports. | — |
| S5 | Record close-out for report export. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

```bash
go test ./internal/report/ -count=1
```

Success: the line ends in `ok`. With a finished job on the local stack, the report section shows Markdown, Print page and EPUB. The Markdown file opens with `[^1]` markers and a `[^1]:` definition. The print page previews without app chrome. The EPUB opens in a reader with clickable endnotes.

## Learnings

Nothing to capture — session was routine. The EPUB is written with `archive/zip`, and `epub.mdc` records why no library is used.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
