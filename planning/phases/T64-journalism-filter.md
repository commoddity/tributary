# T64 — A marked item can be filtered

**Status**: InProgress
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T63
**Next**: T65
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
| 2026-12-12 | renumbered | Pending | Pending | Was T85 under F17; now T64, first task of the merged F11 | |
| 2026-12-12 | planned | Pending | Planned | Eleven steps; the mark travels manifest → contract → stored column → denormalised filters → search predicate; `ExcludeNews` records the zero-value choice | |
| 2026-12-12 | started | Planned | InProgress | The manifest accepts the mark; the contract, storage and filter slices follow | |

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

## Reality notes

- `documents` is created in `00001_schema.sql` and has no journalism column; the newest
  migration is `00018_research_trace.sql`, so this task adds `00019`.
- The filter is denormalised twice, on `chunks` and on `chunk_embeddings`
  (`00003_search_filters.sql`), and the covering BM25 index lists every filter column.
  A new filter column therefore needs: the document column, both denormalised columns, the
  `chunkParams` mapping, the `UpdateChunkFilters` and `UpdateDocumentMeta` queries, and a
  rebuilt `chunks_search_idx`. A column that is not in that index does not push down below
  the `LIMIT`, which is the failure mode `paradedb.mdc` warns about.
- `corpus/load.go` rejects an unknown manifest key through an `allowedFields` map beside
  `rawItem`. A new key means both, and `TestLoadFileCases`-style coverage lives in
  `backend/corpus/load_test.go`.
- `fingerprintOf` (`backend/corpus/state.go:14`) hashes locator, extractor version, kind,
  revision, updated_at and source name. The flag decides a stored value, so `corpus-import.mdc`'s
  fingerprint rule applies: it joins the hash.
- `metadataMatches` (`backend/ingest/meta.go:12`) decides `unchanged` for a push, so it must
  compare the flag or a re-push with a changed mark reports unchanged.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-12
**Codebase snapshot:** `c6f6b4c` on `T64-journalism-filter`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

One optional boolean travels the whole path: manifest → `corpus.Item` → `contract.Document` →
`documents.is_journalism` → the denormalised filter columns on `chunks`/`chunk_embeddings` →
`search.SearchRequest` → a SQL predicate in both the BM25 and the vector branch. It is optional
everywhere so a producer with no concept of journalism still imports, and omitted means `false`,
because "not marked" is the ordinary case.

Two naming decisions, recorded because they bind later tasks:

1. **The filter field is `ExcludeNews bool`, and its zero value includes news.** A field named
   `IncludeNews` would make `false` mean "exclude", which is the trap the intent names: every
   default request would silently narrow. T65 stores the reader's choice as
   `include_journalism` (positive, default `true`) on the job and flips it into `ExcludeNews`
   at the search boundary.
2. **The mark is per document, never per source.** A publication can carry a book and an
   article, and `sources` is shared.

Key files:
- `backend/database/migrations/00019_journalism.sql` (new)
- `backend/database/queries/store.sql` (insert, update, chunk filter refresh)
- `backend/database/sqlc/` (generated — `make sqlc` only)
- `backend/database/store/store.go` (`chunkParams`), `store.go` metadata, `candidates.go` (Filter)
- `backend/contract/document.go`, `backend/corpus/{load,manifest,document,state}.go`
- `backend/schemas/document.v1.json`
- `backend/ingest/{meta,pipeline}.go`
- `backend/search/{filters,search}.go`, `backend/api/search.go`

Invariants: migrations are goose SQL and `make sqlc` output is never hand-edited
(`database.mdc`); a filter column must be in the covering index (`paradedb.mdc`); the flag
decides a stored value so it joins the extraction fingerprint (`corpus-import.mdc`).

### Steps

1. **Failing loader tests first.** Add table cases to `backend/corpus/load_test.go`: an item
   with no `is_journalism` parses with `false`; an item with `true` parses with `true`; a
   non-boolean value is rejected with the field named. → verify: `go -C backend test ./corpus/
   -run 'Journalism'` fails because `rawItem` has no such field (unknown key today).
2. Add `IsJournalism bool` to `corpus.Item` and `rawItem`, register `"is_journalism"` in
   `allowedFields`, and make the decode reject a non-boolean with the field named. → verify:
   step 1's tests pass.
3. **Failing contract test.** Add a case to `backend/contract/document_test.go` that a document
   payload without the property still validates, and one that `true` round-trips. → verify: it
   fails because `Document` has no field.
4. Add `IsJournalism bool` to `contract.Document`, the optional property to
   `backend/schemas/document.v1.json`, and carry it through `corpus.DocumentFromItem`. → verify:
   step 3 passes and `go -C backend test ./contract/ ./corpus/` is green.
5. **Migration.** `00019_journalism.sql`: add `documents.is_journalism boolean NOT NULL DEFAULT
   false`; add `chunks.filter_journalism` and `chunk_embeddings.filter_journalism` (both
   `NOT NULL DEFAULT false`), backfill from the document, drop and recreate `chunks_search_idx`
   with `(filter_journalism::pdb.literal)` in it. Down drops the columns and restores the
   previous index definition. → verify: `make migrate` on the local DB, then `\d chunks` shows
   the column and `\di+ chunks_search_idx` lists it.
6. **Queries and generated code.** Add the column to `InsertDocument`, `UpdateDocumentMeta`'s
   set list, the `chunkParams`-fed `InsertChunk` column list, and the `UpdateChunkFilters`
   refresh. Run `make sqlc`. → verify: `make sqlc` leaves no diff on a second run, and
   `go -C backend build ./...` succeeds.
7. **Wire the store mapping.** Set `IsJournalism` in `InsertDocument`'s params, in
   `chunkParams` (`FilterJournalism`), and in the metadata read so `metadataMatches` can
   compare it; add the comparison. → verify: `go -C backend test ./ingest/ ./database/store/
   -count=1` green, and a new unit case in `backend/ingest/meta_test.go` that a changed flag
   means not-unchanged.
8. **Fingerprint.** Add the flag to `fingerprintOf`. → verify: a new case in
   `backend/corpus/state_test.go` asserts two items differing only in the flag hash
   differently, and `TestFingerprint*` still passes.
9. **Failing filter test.** Add an integration case (`//go:build integration`) that stores one
   marked and one unmarked document, then asserts: the unmarked one is absent from hits when
   `ExcludeNews` is set, present when it is not, and the marked one behaves the inverse. → verify:
   `make test-integration` fails because `store.Filter` has no such field.
10. Add `ExcludeNews bool` to `search.SearchRequest` and `store.Filter`, map it in
    `storeFilter` and `filterCount`, and emit `AND filter_journalism = false` in
    `writeFiltersFor` when set. → verify: step 9 passes.
11. Expose it on the search API as an optional `exclude_news` boolean, defaulting to false.
    → verify: `go -C backend test ./api/ -count=1` green, and a handler test asserts the body
    reaches `SearchRequest`.

### Tests to add

- `backend/corpus/load_test.go`: absent → false, `true` → true, non-boolean → refused naming the field.
- `backend/corpus/state_test.go`: the flag changes the fingerprint.
- `backend/contract/document_test.go`: absent property validates; `true` round-trips.
- `backend/ingest/meta_test.go`: a flag-only change is not `unchanged`.
- `backend/search/filters_integration_test.go` (integration): marked and unmarked documents
  filter both ways, with the page still filled.

### Commit subjects

1. `F11 T64 S1 Record the merged feature and its renumbered tasks.`
2. `F11 T64 S2 Record the journalism filter plan.`
3. `F11 T64 S3 Accept an optional journalism mark on an import item.`
4. `F11 T64 S4 Carry the mark onto the document contract.`
5. `F11 T64 S5 Store and denormalise the mark on the search index.`
6. `F11 T64 S6 Fold the mark into the extraction fingerprint.`
7. `F11 T64 S7 Filter marked documents out of a search.`

### Verify commands

- `go -C backend test ./corpus/ ./contract/ ./ingest/ ./search/ -count=1`
- `make verify`
- `make test-integration` (needs the local Compose DB)

### Risks / pitfalls

- The covering index rebuild is the step most likely to be skipped: adding the column without
  it leaves a filter that silently returns short pages. Confirm with `EXPLAIN` that the
  predicate appears in the index scan, not after it.
- `make sqlc` must be run after the migration, and its output committed — never edited.
- The fingerprint change means the next import re-extracts every item once. That is intended
  and is the point of the change; say so in the close-out rather than reporting it as a surprise.
- Do not relax `metadataMatches` to make an existing fixture pass; add the field to the fixture.

### Pause points

- none. The migration only adds columns with defaults and rebuilds an index; nothing is
  dropped or rewritten. `git revert` restores the previous state.

### Out of scope

- The job column, the create request and the panel (T65 and T71).
- Any web-search interaction (F14).
- A publisher-level attribute or a genre taxonomy.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the merged feature and its renumbered tasks. | `b884c39` |
| S3 | Accept an optional journalism mark on an import item. | `02046e0` |
| S4 | Carry the journalism mark onto the document contract. | `9b2a201` |
| S5 | Store and denormalise the mark on the search index. | `c524839` |
| S6 | Fold the mark into the extraction fingerprint. | `1c58bb9` |
| S7 | Filter marked documents out of a search. | — |

S2 was folded into S1: the plan landed in the same commit as the merged feature, because the
first commit had to carry both the renumber and the first task's plan.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Files Modified

- `backend/corpus/load.go`, `backend/corpus/manifest.go`, `backend/corpus/manifest_test.go`
