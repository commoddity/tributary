# T73 — Printable report readability

**Status**: Pending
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

## Requirements

- [ ] Raise print body size (e.g. 11.5-12pt), line height, heading sizes and margins;
      ensure page breaks before/within sections do not orphan headings or split
      citations awkwardly.
- [ ] Style endnotes and citation markers for print; consider running headers/page
      numbers via `@page` margin boxes where CSS supports it.
- [ ] One stylesheet serves both single-report (`GET /v1/research/{id}/export.html`) and
      combined (`GET /v1/research/{id}/compile.html`) exports; `backend/report/html.go`
      print CSS and tests updated.
- [ ] No right-aligned combined-report configuration panel, synthesis model call,
      metering or synthesis evals in this task (F10 owns those); `make verify` green.

## Verification

- `make verify` green; print HTML stylesheet tests cover body size, line height,
  headings, endnotes/citation markers, page-break rules and both routes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the print-styling half of the report-export idea; the
  synthesis/right-panel half is captured in F10, and the intent preserves the full
  content.
