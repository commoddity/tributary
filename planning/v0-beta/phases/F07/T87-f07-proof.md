# T87 — F07 proof

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T86, T88, T89
**Next**: T50
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: all F07 reading-surface, navigation, panel-layout, export-format and
simple-retrieval follow-up search changes are proved end to end. The shared Item
Header, cleaned reader panel, full-screen modal, turns navigator, fixed-width right
panel, persistent export rail, combined report format, cited-works cards, blue plan
header/glossary and the repaired simple-retrieval follow-up search work together, and
the browser proof passes.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |
| 2026-12-24 | moved | T82 | T86 | renamed from the earlier reading-surface proof so final proof covers elements 3–5 | |
| 2026-12-24 | moved | T86 | T87 | final proof follows the cited-works cards task | |

## Requirements

- [ ] Manual and component proof across citation popup, reader side panel,
      full-screen reader, turns navigator, fixed right panel and export rail/combined
      report: header rows, omitted absent rows, action button order and visibility,
      amber Favourite wording, Cited for panel, chapter selector only where expected,
      and the bottom border/shadow.
- [ ] No duplicated title, no redundant Read/Close row, no `Contents` text, and no
      content below the scrollable passage; the full-screen modal opens at chat width
      with rounded border, blurred overlay and closes by outside-click, Escape and X.
- [ ] Navigator lines list each turn's Plan/Report anchors with tooltips and scroll on
      click; the right panel no longer resizes and clears the top capsules; the export
      rail appears once a report completes and exports the combined all-turns document
      in Print/PDF, EPUB and Markdown with readable typography; cited-works cards open
      their work in the reader.
- [ ] Existing component, browser and e2e specs are updated for the new labels and
      structure; `make verify-all` green.
- [ ] T89 proof: a staged open-question follow-up is searched through cleaned, rewritten
      queries (never the raw UI staging text), anchors on the parent report's cited
      works, retries when the judge keeps nothing, records the search trail and phrases
      a no-answer report from that trail; `make verify-all` green.
- [ ] Docs/config notes that name the reading surfaces, export controls or report
      format are updated in step.

## Verification

- `make verify-all` green; manual proof recorded.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`; close-out also applies
  `planning/checklists/definition-of-done.md`.
