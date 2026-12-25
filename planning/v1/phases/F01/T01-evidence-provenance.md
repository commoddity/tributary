# T01 — Evidence provenance

**Status**: Pending
**Feature**: F01
**Origin**: moved from the MVP tree (old F14) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: —
**Next**: T02
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report with web sources. Every citation in a research report is a row in
`research_evidence`, and every row must have a `chunk_id` and a `document_id`
because both are `NOT NULL` and the downstream types are `int64` all the way to
`message_citations`. A web result has neither.

The primary key is `(job_id, sub_question_id, chunk_id)` and the upsert conflicts on
it, so a nullable `chunk_id` cannot simply stay in the key: two web rows for one
sub-question collide on insert, and a retry would overwrite the first result before
the writer ever sees it.

This task settles the schema and changes every path that assumes a corpus row, so a
web result can be stored, cited and rendered without a sentinel that silently merges
sources. It comes first because every later v1 F01 task writes evidence.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |
| 2026-12-11 | moved | Pending | Pending | F10's evidence task, now F14 with web search | |

## Requirements

- [ ] Decide and record: nullable ids plus a provenance kind, or a separate table. The decision, the
      conflict target it implies, and its rejected alternative go in this file's Decisions note
      before any code.
- [ ] Migration adds the provenance distinction without a data-losing change to existing rows.
- [ ] `research_evidence` accepts a web row: a URL, a title, a publication date when known, the
      quoted span, and the page content the quote is checked against, with no chunk and no document.
- [ ] Web rows carry source metadata for the perspective and coverage record: provider/site name,
      host/domain, language, publication date, a provenance/kind value (corpus vs web, and primary
      source vs commentary), and a perspective classification with an explicit unknown value —
      deterministic signals where possible (domain, language, site name, date) plus a small
      closed-vocabulary classification, so tests can assert coverage per angle.
- [ ] `store.EvidenceRow` and the generated scan tolerate a row without a chunk or document
      (no `cannot scan NULL into *int64`).
- [ ] `write.go`'s `sourcesOf` and `citer.number` no longer key on `chunk_id` alone: two web
      rows must produce two footnotes, not one. This is the failure a sentinel `0` causes.
- [ ] `report.Source`, `store.StoredCitation` and `message_citations` carry provenance and can hold
      an external URL. `Source.Definition` prints the URL rather than `DeepLink` for a web row.
- [ ] A corpus report is unchanged: its evidence, numbering and exports are byte-identical to
      before this task.
- [ ] Integration test stores one corpus row and one web row for the same job and reads both
      back through `EvidenceRows`.
- [ ] The stored web-row metadata can feed the report's structured coverage/perspectives record
      (which angles are represented and which are missing) and the reviewer pass.

## Verification

- `make verify` green, plus `make test-integration` for the new store test.
- A test asserts two web rows for one job produce two distinct footnotes; a sentinel id
  implementation fails it.
- A test asserts re-saving one web row for one sub-question updates it rather than appending a
  duplicate, so a retried sub-question does not double its sources.

## Notes

- `research_evidence.sql.go` is generated. Change `backend/database/queries/research_evidence.sql`
  and run `make sqlc`; never edit the generated file (see `database.mdc`).
- `kind` is already the document type (`book`, `article`, …) and reaches the citation chip, where
  `readerHref` only opens `book`, `article` and `report`. Provenance is a second field; it must not
  overwrite `kind`.
- The report payload is a snapshot and its citations are one conversation-wide sequence, so the
  web section needs an identity that does not reuse a footnote number.
- Perspective metadata is stored, not inferred at render time, so the coverage statement and
  reviewer can be asserted in tests; an explicit unknown value is preferred over a guess.
