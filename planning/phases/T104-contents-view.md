# T104 — A book's contents are visible

**Status**: Closed
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T76
**Next**: T105
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a reader opens a book → sees the chapters it actually has → clicks one and lands there.

`GET /v1/documents/{id}` gains `sections: [{ordinal, path, title}]`, titles only. A
titles-only query is added beside `ListReadingSections` in
`backend/database/queries/reading.sql` and regenerated with `make sqlc`;
`backend/openapi.yaml` gains the field.

A collapsible contents list in `frontend/src/components/ReaderPanel.vue` jumps to a section.
One flat joined string is not a contents list: `CitationPopover`'s and the reader's
`sectionLabel` both flatten the path with `·`, so the path is split once in
`frontend/src/lib/citation-display.ts` and both surfaces use it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | Written from the F13 intent's T104 slice | |
| 2026-12-16 | closed | Pending | Closed | Implemented titles-only query, document route sections, split path rendering and collapsible contents list; verify passed | |

## Requirements

- [x] A titles-only query returns a document's section ordinals, paths and titles.
- [x] `GET /v1/documents/{id}` carries `sections` with titles and no section text.
- [x] `backend/openapi.yaml` matches the route payload.
- [x] A nested path renders as a part and a chapter, not one flattened string.
- [x] `ReaderPanel.vue` has a collapsible contents list that jumps to a section.

## Tests to add

- A route test asserting the payload carries titles and no text.
- A component test asserting a nested path renders as a part and a chapter.
- A reader test asserting the contents list jumps to a section.

## Verify commands

```bash
go -C backend test ./api/ -v
make web-test
make verify
```

## Risks / pitfalls

- `make sqlc` must regenerate the titles-only query; never hand-edit generated code.
- One flat joined string is not a contents list.

## Out of scope

- The citation popover restyle (T105).
- A new route.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
