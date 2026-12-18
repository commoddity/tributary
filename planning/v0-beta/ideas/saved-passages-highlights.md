# Saved passages and highlights in the reader

**Status**: Idea sketch (not scheduled, not numbered; parked for v0-beta)

## What

Let a signed-in reader save a specific passage — or a highlighted text range —
inside a book or article, alongside the existing document-level favourite. Saved
passages are always linked to their parent document, can be browsed per work,
and are shown as a count on the work ("<BOOK> saved - 3 highlights saved").

## Why

Today a reader can favourite a whole document, but a work can be long and only a
few sentences matter. Saving the exact span lets a reader return to the quote,
compare passages across works, and see which works they actually engage with.
The reader already renders paragraph-preserved content and knows citation
`char_start`/`char_end` offsets, so the selection can reuse that model.

## What exists today

- `favourites` table (`backend/database/migrations/00031_favourites.sql`):
  `(owner_subject, document_id)` primary key with cascade delete. API in
  `backend/api/favourites.go`, store in `backend/database/store/favourites.go`,
  queries in `backend/database/queries/favourites.sql`.
- Reader panel tabs (`frontend/src/components/ReaderPanelTabs.vue`) already have
  Read / Search-Browse / Favourites. `ReaderPanel.vue` renders paragraph parts
  and highlights a citation span when `charStart`/`charEnd` are supplied. The
  panel receives a location from `sourceHref` (`/read/{id}?chunk_id=...&section=...&char_start=...&char_end=...`).
- Content offsets are Unicode rune offsets and `sections.paragraph_starts`
  records paragraph boundaries. Highlights in the UI currently render with `<mark>`.
- Auth subject is available server-side via `auth.IdentityFromContext`; all
  favourite endpoints are owner-scoped by subject.

## Sketch

Backend

- Schema: a `saved_passages` table keyed `(owner_subject, id)` or
  `(owner_subject, document_id, ...)` with `document_id` FK cascade,
  `section_path text[]`, `char_start int`, `char_end int`, `quote text`,
  optional `note text`, `created_at`. Keep it separate from document
  `favourites` so a work can be favourited without a passage and a passage
  without the work.
- API: `GET /v1/documents/{id}/passages` (per-work listing), `POST` to save a
  passage, `DELETE /v1/passages/{id}`. Also a `GET /v1/passages` feed for the
  user's saved passages across works. Owner scoped by auth subject; mirror the
  existing favourites routes and OpenAPI entries.
- A `GET /v1/documents/{id}` (or browse/favourites card) can carry
  `saved_passage_count` so cards can show "<BOOK> saved - 3 highlights saved".
- Save validation: document exists, offsets are finite and within the section,
  `char_start < char_end`, section path matches the stored section when given.
  Follow the existing locator conventions (`section_path`, `char_start`,
  `char_end`).

Frontend

- Reader panel: allow selecting text in the rendered passage (pointer selection
  maps back to rune offsets inside the section text, or capture the active span
  from the already-known citation highlight). A small floating action
  ("Save passage" / "Highlight") appears near the selection; clicking stores it
  and renders it with a distinct highlight style.
- Show saved passages as another tab or a per-work section (e.g. a count pill on
  the work in Favourites/Browse or a "Highlights" subsection in Read /
  Favourites). Clicking a saved passage opens the work at that span.
- Add per-work count in card display and in the Read header
  ("saved - N highlights saved").
- Selecting an existing saved span offers remove (with the same confirmation
  pattern as document favourite removal).

## Hard / open questions

- **Selection → offsets**: mapping browser `Selection` back to exact rune
  offsets is the sharpest edge. The DOM text comes from `parts` (paragraph
  splits and `<mark>` highlight). Walk the active paragraph's text nodes to the
  selection anchors, convert UTF-16 offsets to rune indices (`utf16OffsetToRuneIndex`),
  add the page `offset` and section start. Cross-paragraph selections need to
  record start/end and a normalized quote.
- **Anchor stability**: char offsets are stable only while `sections.text` is
  not rewritten. A re-ingest that changes text would orphan saved offsets; a
  `quote` fallback (locate quote inside the section) can re-anchor, or the span
  can be validated on open.
- **Duplicate spans**: same passage saved twice — whether to deduplicate by
  document + section + offsets, or let the user keep multiple notes/quotes.
- **Study claim and notes**: optional note per highlight, colour/label presets,
  or just plain saved spans in v1.
- **Counts**: per-work counts could be derived with a subquery in browse and
  favourites lists instead of a denormalized column.

## Related ideas

- [`paragraph-preservation.md`](paragraph-preservation.md) — paragraph
  boundaries are the foundation for accurate selection offsets.
- [`styling-improvements.md`](styling-improvements.md) — reader panel and
  floating controls where the selection action would live.
