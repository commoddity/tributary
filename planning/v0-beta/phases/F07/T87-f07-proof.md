# T87 — F07 proof

**Status**: Done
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
| 2026-12-26 | completed | Pending | Done | make verify-all green (verify + integration + 24 e2e); F07 sweep | |

## Requirements

- [x] Manual and component proof across citation popup, reader side panel,
      full-screen reader, turns navigator, fixed right panel and export rail/combined
      report: header rows, omitted absent rows, action button order and visibility,
      amber Favourite wording, Cited for panel, chapter selector only where expected,
      and the bottom border/shadow.
- [x] No duplicated title, no redundant Read/Close row, no `Contents` text, and no
      content below the scrollable passage; the full-screen modal opens at chat width
      with rounded border, blurred overlay and closes by outside-click, Escape and X.
- [x] Navigator lines list each turn's Plan/Report anchors with tooltips and scroll on
      click; the right panel no longer resizes and clears the top capsules; the export
      rail appears once a report completes and exports the combined all-turns document
      in Print/PDF, EPUB and Markdown with readable typography; cited-works cards open
      their work in the reader.
- [x] Existing component, browser and e2e specs are updated for the new labels and
      structure; `make verify-all` green.
- [x] T89 proof: a staged open-question follow-up is searched through cleaned, rewritten
      queries (never the raw UI staging text), anchors on the parent report's cited
      works, retries when the judge keeps nothing, records the search trail and phrases
      a no-answer report from that trail; `make verify-all` green.
- [x] Docs/config notes that name the reading surfaces, export controls or report
      format are updated in step.

## Verification

- `make verify-all` green; manual proof recorded.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`; close-out also applies
  `planning/checklists/definition-of-done.md`.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T87 S1 Tell the simple rewrite apart in the integration fake. | 94b16f14 |
| 2 | V0B F07 T87 S2 Record the F07 proof and its manual walkthrough. | — |

## Verification

- `make verify-all` green on `v0b-F07-T87-proof`: verify (lint, comments, boundaries,
  numerals, subjects, PR title, guard, config channels, e2e-live, release config, Go
  tests, 1282 web tests, web build, fixture-term scan) + integration (`TEST_DATABASE_URL`
  at the local `test_evals` DB) + 24 Playwright e2e specs.

## Files Modified

- `backend/research/simple_integration_test.go` (the rewrite branch in the fake).

## Learnings

- `make verify-all` needs `TEST_DATABASE_URL` carrying the real `POSTGRES_PASSWORD` from
  the stack `.env`; the obvious `tributary:tributary` URL fails with
  `store: database unavailable: ping`, which reads like a stopped database.
- Sourcing `.env` with `set -a` in the interactive shell leaks eleven `TRIBUTARY_*`
  values into every later `go test`, and `backend/cli`'s four token tests then fail with
  no diff to blame. Extract just the password
  (`rg -o '^POSTGRES_PASSWORD=(.*)$' -r '$1' .env`) instead of sourcing the file.
- A rewrite prompt built by appending to the judge prompt inherits its opening line, so a
  fake that keys on that line counts the rewrite as a judge call; key on the rewrite's
  own marker.

## Manual test

1. `cd frontend && corepack yarn dev`, sign in, open a conversation with two completed research turns.
2. Click a citation `[n]`. Success: frosted popover with the shared header (title, badge, publication, author · date, Cited for panel), action buttons Show in Context / Show Full Screen / Show Original / Download Book, an opaque resizable passage, and nothing below it.
3. Click Show in Context with the right panel last on Search / Browse. Success: the panel opens on Read with the passage highlighted and the popover closes.
4. Open the full-screen reader. Success: a chat-width rounded panel over a blurred app, no Read/Close row, X and Escape close it.
5. Success: the left-of-chat rail lists Plan/Report lines with tooltips; clicking one scrolls the transcript.
6. Success: the right panel has no drag handle, one fixed width, and the top-right capsule clears the question column.
7. Success: the export rail sits left of the right panel once a report completes; Print/PDF opens a chaptered document with one shared Sources list; Markdown and EPUB download.
8. Click "Cited N works". Success: dark frosted modal, Books above Articles, opaque narrow cards, question + stats header; a card opens the work in the reader.
9. Collapse the pinned question. Success: only the method strip remains.
10. Run a plan with an unfamiliar acronym. Success: the blue callout and a `Key terms` section; the finished report has a collapsed `Terms (N)` block.
11. Continue a simple-retrieval answer with a staged open question. Success: the follow-up is searched through cleaned, rewritten queries (the DB `search_trail` column shows them) and a no-answer report names what was searched.
