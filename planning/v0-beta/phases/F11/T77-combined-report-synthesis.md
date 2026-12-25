# T77 — Combined-report configuration panel and model synthesis

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T75, T76
**Next**: T78
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a right-aligned floating-module panel opened from the floating right cluster on a
finalized research turn configures a combined report (selection, ordering, structure,
model synthesis vs cheap deterministic compile, title, source style, print options) and
produces a coherent combined report with metering and preview/export.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06/F11 intent | |

## Requirements

- [ ] Replace the composer-footer "Compile all N reports" button with a right-aligned
      panel opened from the floating right cluster on a finalized research turn; it
      configures included reports/turns (all or selection), ordering and section
      structure/normalization, model synthesis vs strict per-turn layout, optional
      title, source style and print options.
- [ ] Model-written synthesis produces one coherent narrative across turns (flowing
      prose, deduplicated findings, one shared source list) and replaces
      `POST /v1/research/{id}/compile` semantics; the cheap deterministic compile stays
      as a separate option (no model call).
- [ ] Synthesis carries cost, states it, respects usage limits, and uses a metered path;
      preview/read view and print/PDF/Markdown/EPUB export work for the synthesized
      report; existing single/combined export routes stay consistent with F06 print
      styling.
- [ ] Tests cover panel configuration, selection/ordering, deterministic compile,
      synthesis call (fake/recorded), cost/limit enforcement, preview and exports; `make
      verify` green.

## Verification

- `make verify` green; API/UI tests for panel, compile and synthesis with fakes; export
  tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the synthesis/right-panel half of the report-export idea; print styling is in F06 T73. F11 intent preserves the full idea content.
- Open questions to settle in execution planning: whether synthesis replaces compile
  endpoint or is a new mode (decided: replaces compile; deterministic compile remains
  separate); what "full findings" requires; selection scope; metered kind and limit
  plan; synthesis eval criteria (T78).
- Existing machinery: `usePanelLayout`/`useSourcePane`, `ReaderPanel`, `PanelResizer`,
  `backend/research/compile.go`, `report.Combine`.
