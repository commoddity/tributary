# T73 — Printable report readability

**Status**: Done
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T68
**Next**: T74
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: printed/PDF research reports use a comfortably readable body size, line height,
heading scale and margins, with page-break control and print-styled endnotes and
citation markers, through one stylesheet for single-report and combined export.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06 intent | |
| 2026-12-21 | planned | Pending | Planned | execution plan written | |
| 2026-12-21 | completed | Planned | Done | print stylesheet updated; tests green | |

## Requirements

- [x] Raise print body size (e.g. 11.5-12pt), line height, heading sizes and margins;
      ensure page breaks before/within sections do not orphan headings or split
      citations awkwardly.
- [x] Style endnotes and citation markers for print; consider running headers/page
      numbers via `@page` margin boxes where CSS supports it.
- [x] One stylesheet serves both single-report (`GET /v1/research/{id}/export.html`) and
      combined (`GET /v1/research/{id}/compile.html`) exports; `backend/report/html.go`
      print CSS and tests updated.
- [x] No right-aligned combined-report configuration panel, synthesis model call,
      metering or synthesis evals in this task (F11 owns those); `make verify` green.

## Verification

- `make verify` green; print HTML stylesheet tests cover body size, line height,
  headings, endnotes/citation markers, page-break rules and both routes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the print-styling half of the report-export idea; the
  synthesis/right-panel half is captured in F11, and the intent preserves the full
  content.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-21
**Codebase snapshot:** `a22618f2` on branch `v0b-F06-T73-print-readability`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F06
**Task:** T73
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: make the print/PDF HTML export comfortably readable on paper. One shared `printCSS`
stylesheet in `backend/report/html.go` serves both `GET /v1/research/{id}/export.html`
(single report) and `GET /v1/research/{id}/compile.html` (combined thread) via
`Report.PrintHTML()`.

Binding choices:
- Print body size `12pt` with `line-height: 1.6`; screen remains readable with a `12pt`
  base too so browser print preview matches.
- `@page` margins `2cm 2.2cm`, size auto with running footer page counter via
  `@page { @bottom-center { content: counter(page); } }` (ignored where unsupported).
- Heading sizes: `h1` `1.8rem`, `h2` `1.25rem`, both `break-after: avoid`; `h3` covered.
- Page-break control: `h1, h2, h3 { break-after: avoid; page-break-after: avoid; }`,
  `p, li { orphans: 3; widows: 3; }`, `.endnotes { break-before: page; page-break-before: always; }`,
  `section { break-inside: auto; }` for body sections, and citations/anchors kept with
  preceding line via `a.mark { break-after: avoid; }`.
- Print endnotes/citation markers: `.mark` superscript `0.72em` colored black (not gray),
  `.endnotes` `font-size: 0.92rem`, `.endnotes li` `break-inside: avoid`, links in
  endnotes underlined only in print when needed? Keep `a { color: inherit; }` and remove
  link underlines in print (existing behavior) while keeping citation anchors as
  superscript black.
- Combined export composes sections and endnotes in one `Report`; same `PrintHTML()`
  path means one stylesheet serves both. Add an API-level/test-level assertion that
  `compileHTML` and `exportHTML` produce pages containing the print stylesheet
  (via `report` tests for combined `PrintHTML()` output).

### Steps
1. Add failing test `TestPrintStylesheetReadability` in `backend/report/export_test.go`
   covering: `font-size: 12pt`, `line-height: 1.6`, `@page`, `break-after: avoid`,
   `orphans: 3`, `widows: 3`, `.endnotes` page break, `.mark` styling, and combined
   report (via `Report.Preamble`/multiple sections) also carrying the same `printCSS`
   marker → verify: fails against current CSS.
2. Update `printCSS` in `backend/report/html.go` with the print typography rules; keep
   screen layout sane (`main` max-width) and `@media print` overrides →
   verify: new and existing report tests pass (`go -C backend test ./report ./api`).
3. Run `make verify`, commit S1.
4. Close out with status/index/learnings/manual test, commit S2.

### Tests to add
- `backend/report/export_test.go`: `TestPrintStylesheetReadability` asserting CSS tokens
  and combined output includes the same stylesheet; existing escape/link/marker tests stay.

### Commit subjects
1. `V0B F06 T73 S1 Give printed reports a readable stylesheet.`
2. `V0B F06 T73 S2 Record close-out for print readability.`

### Verify commands
- `make verify`
- `go -C backend test ./report ./api`

### Risks / pitfalls
- Keep `@media print` valid CSS with no nested media syntax; avoid external fonts/URLs
  (CSP `style-src 'unsafe-inline'`, `default-src 'none'`).
- `@page` margin boxes are ignored by some browsers; harmless if unsupported.
- Don't break existing tests expecting `@media print`, escaping, or marker placement.

### Pause points
- none

### Out of scope
- Combined-report synthesis panel, model call, metering, F11 items, EPUB styling.

## Learnings

- `PrintHTML()` is the single renderer for both export.html and compile.html; all print typography lives in `printCSS` constants, tested via `TestPrintStylesheetReadability`.
- `@page` margin boxes are ignored by unsupporting browsers but safe; keep `@media print` rules flat so CSP inline style stays valid.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | V0B F06 T73 S1 Give printed reports a readable stylesheet. | 9fcbea03 |
| S2 | V0B F06 T73 S2 Record close-out for print readability. | — |

## Manual test

- Run `go -C backend test ./report` and print preview a report HTML export (`GET /v1/research/{id}/export.html` and `compile.html`) in a browser; verify 12pt body, generous line height, clear heading hierarchy, endnotes starting on a new page, and no split citation markers.
