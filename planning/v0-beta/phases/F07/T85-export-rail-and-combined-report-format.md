# T85 — Persistent export rail and combined report format

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T84
**Next**: T86
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the "Take the report with you" block under a chat is replaced by a persistent
tall floating export rail just left of the right panel, offering Print/PDF, EPUB and
Markdown icons for the thread's combined all-turns document, while report typography is
raised across chat and every exporter and the combined document gains a title block,
per-turn chapters and one shared numbered source list.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] Remove the in-chat "Take the report with you" export block and the composer-footer
      "Compile all N reports" button; add a persistent tall floating export rail docked
      immediately left of the right panel on desktop (`lg+`), shifting when the right
      panel opens, and hidden on narrow viewports.
- [ ] The rail appears once a report in the thread completes and stays visible for the
      thread; it shows three icon-only buttons (Print/PDF, EPUB, Markdown) with
      tooltips and calls the existing combined `compile.html`/`compile.epub`/`compile.md`
      endpoints, exporting the combined all-turns document only.
- [ ] Raise report typography in chat (`ResearchReportMessage`/report prose) and in
      Print/PDF, EPUB and Markdown exporters so all formats share a comfortably
      readable body size and heading scale.
- [ ] The combined all-turns document renders with a title block, per-turn chapter
      headings and one shared numbered source/endnote list across Print/PDF, EPUB and
      Markdown via the shared report renderer.
- [ ] Vitest tests cover the export rail visibility, icon buttons/tooltips and export
      calls; Go report tests cover the typography and combined format; `make verify-all`
      green.

## Verification

- `make verify-all` green; component and report tests cover every requirement, plus a
  manual export check in Print preview and EPUB/Markdown output.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`; no model-written synthesis or new
  paid API calls (owned by F11 T77–T78).
- Existing machinery: `backend/research/compile.go`, `backend/report/{report,html,epub,synthesis}.go`,
  `frontend/src/components/ResearchReportMessage.vue`, `frontend/src/lib/export.ts`.
