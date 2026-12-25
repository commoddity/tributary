# T75 — Saved passages and highlights in the reader

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T69
**Next**: T76
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a signed-in reader can save a specific passage or highlighted text range inside a
book or article alongside the document-level favourite; saved passages link to their
document, list per work and across works, show per-work counts, open at their span and
can be removed with confirmation.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06/F11 intent | |

## Requirements

- [ ] Schema: `saved_passages` table keyed by `(owner_subject, id)` with `document_id`
      FK cascade, `section_path text[]`, `char_start int`, `char_end int`, `quote
      text`, optional `note text`, `created_at`, separate from `favourites`.
- [ ] API: `GET /v1/documents/{id}/passages`, `POST` save, `DELETE /v1/passages/{id}`,
      and `GET /v1/passages` feed; owner-scoped by auth subject; mirror favourites
      routes/OpenAPI; optional `saved_passage_count` on document/browse cards.
- [ ] Validation: document exists, offsets finite and within the section, `char_start
      < char_end`, section path matches stored section when given, following
      `section_path`/`char_start`/`char_end` locator conventions.
- [ ] Reader UI: text selection maps back to rune offsets (UTF-16 to rune via
      `utf16OffsetToRuneIndex` plus paragraph/page offsets); floating "Save passage" /
      "Highlight" action; distinct highlight style; saved passages tab/section and
      count pill; clicking opens the work at that span; remove with confirmation.
- [ ] Anchor drift handled by quote fallback or validation on open; cross-paragraph
      selections record start/end and normalized quote; tests cover API, validation,
      selection offsets, count display and removal; `make verify` green.

## Verification

- `make verify` green; API + component tests for save/list/open/remove and offset
  mapping; OpenAPI entries present.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F11 intent; original idea content is preserved in the intent and this stub.
- Open questions to settle in execution planning: exact offset mapping and anchor
  stability; duplicate spans/dedup vs multiple notes; optional note/colour presets; how
  per-work counts are derived (subquery vs denormalized column); cross-paragraph
  handling.
