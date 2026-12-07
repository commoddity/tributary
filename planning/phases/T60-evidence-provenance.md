# T60 — Evidence provenance and the web schema

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T59
**Next**: T61
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report → web sources. Every citation in a research report is a row in
`research_evidence`, and every row must have a `chunk_id` and a `document_id`
because both are `NOT NULL` and the downstream types are `int64` all the way to
`message_citations`. A web result has neither.

This task settles the schema and changes every path that assumes a corpus row, so a
web result can be stored, cited and rendered without a sentinel that silently
merges sources. It comes first because every later F10 task writes evidence.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |

## Requirements

- [ ] Decide and record: nullable ids plus a provenance kind, or a separate table. The
      decision and its rejected alternative go in this file's Decisions note before any code.
- [ ] Migration adds the provenance distinction without a data-losing change to existing rows.
- [ ] `research_evidence` accepts a web row: a URL, a title, a publication date when known, and
      the quoted span, with no chunk and no document.
- [ ] `store.EvidenceRow` and the generated scan tolerate a row without a chunk or document
      (no `cannot scan NULL into *int64`).
- [ ] `write.go`'s `sourcesOf` and `citer.number` no longer key on `chunk_id` alone: two web
      rows must produce two footnotes, not one. This is the failure a sentinel `0` causes.
- [ ] `report.Source`, `store.StoredCitation` and `message_citations` carry provenance and can
      hold an external URL.
- [ ] A corpus report is unchanged: its evidence, numbering and exports are byte-identical to
      before this task.
- [ ] Integration test stores one corpus row and one web row for the same job and reads both
      back through `EvidenceRows`.

## Verification

- `make verify` green, plus `make test-integration` for the new store test.
- A test asserts two web rows for one job produce two distinct footnotes; a sentinel id
  implementation fails it.

## Notes

- `research_evidence.sql.go` is generated. Change `backend/database/queries/research_evidence.sql` and run
  `make sqlc`; never edit the generated file (see `database.mdc`).
- The rejected alternative and why: either nullable ids or a separate table. The argument
  either way belongs in this file once decided, so the next reader does not reopen it.
