# T85 — A marked item can be filtered

**Status**: Pending
**Feature**: F17
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T84
**Next**: T86
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a marked item can be filtered. A provider that distinguishes a publication
reporting events from a book or a paper can say so on an item, and the search layer
can drop those items on request. Nothing in Tributary can express the distinction
today: the importer rejects a field it does not know, so a marked export cannot even
be loaded.

The field is optional in both shapes it crosses — the import JSONL and the document
payload the importer pushes — because a producer with no concept of journalism must
still import. Omitted and `false` are the same: not a news outlet.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Optional field, stored column, search filter | |

## Requirements

- [ ] The import JSONL accepts an optional `is_journalism` boolean. Absent, `false` and
      `null` store `false`. A value that is not a boolean rejects that item, and the error
      names the field.
- [ ] `backend/schemas/document.v1.json` gains the same optional property, and a document
      payload without it still validates. `contract.Document` carries it to the wire encoder,
      so the importer's push keeps it.
- [ ] Migration adds `documents.is_journalism boolean NOT NULL DEFAULT false`.
- [ ] The import change fingerprint includes the flag, so a re-import against rows stored
      before this task rewrites them rather than reporting `unchanged`.
- [ ] `search.SearchRequest` gains an include-news control whose zero value is "include",
      so a caller that does not set it is unaffected. With news excluded, hits keep only
      documents stored `false`; the filter runs on the same path as the kind and date
      filters.
- [ ] The facet and page-filling behaviour holds: a selective news filter still fills the
      page (pgvector iterative scan) and does not return fewer rows than asked for when
      enough matching documents exist.

## Verification

- `make verify` green, plus `make test-integration` for the filter and the fingerprint.
- Tests: an item with no field imports as `false`; an item with `true` stores `true`; a
  `true` document is absent from hits when news is excluded and present when included; a
  non-boolean value is rejected with the field named; an old document payload without the
  property still validates.
- A test asserts a document stored before the field existed is rewritten on the next
  import of a marked item, rather than counted `unchanged`.

## Notes

- `make sqlc` regenerates the querier; edit `backend/database/queries/` and the migration,
  never `backend/database/sqlc/*.sql.go` (see `database.mdc`).
- If the BM25 path needs the flag as an indexed column, the index change is a
  `CREATE INDEX CONCURRENTLY` rebuild as `paradedb.mdc` describes; confirm the filter
  pushes down below the `LIMIT` in `EXPLAIN`.
- Do not put the flag on `sources` instead. A publication can carry both a book and an
  article, and the provider's own search treats the mark as per item.
