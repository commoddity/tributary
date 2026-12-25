# T90 — Parent-section expansion in harvest and writer evidence

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T55
**Next**: T91
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a harvest read and the writer's evidence block resolve a kept chunk to its
parent reading unit (the parent section, up to the reading unit's ~4,000-token
limit) instead of the bare stored chunk (~1,000–2,300 characters). The method
document already tells the reader to "use a match only as a pointer, then read
the surrounding section", and `clarify/retrieve.go` already calls
`Retriever.Expand`; the research path currently bypasses it: `harvest.go`'s
`chunkTexts` reads only chunk bodies and `PassageText` in
`backend/stack/research_service.go` calls `st.ListChunkTexts` for one chunk id.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |

## Requirements

- [ ] Add an optional expansion callback/wiring to `HarvestDeps` (or a retriever
      method already present on `search.Retriever`) so the read stage's passage
      text for a kept chunk comes from `Expand` (parent section) rather than the
      chunk body; transcripts keep the padded window behavior.
- [ ] Wire `HarvestDeps` in `backend/stack/research_service.go` to call the
      retriever's `Expand`; on error, fall back to the chunk text so grounding and
      existing tests keep working.
- [ ] Update `PassageText` in `NewResearchService` (or the function it calls) to
      resolve the abstract's/evidence's chunk to its expanded parent unit text,
      with fallback to `st.ListChunkTexts` when expansion fails or returns empty.
- [ ] Keep citations, `QuoteAppears` grounding and `Locator`/`SectionPath`
      provenance on the cited chunk id; expansion only changes what text the
      harvest reader and writer see. `SearchResult` chunk-id markers stay as they
      are.
- [ ] Bound the expanded text by `reading.MaxTokens` (use `Expand`, not an
      unbounded whole-section path); record the expanded character count or token
      estimate in trace/debug output so cost impact is inspectable.
- [ ] Tests: fake retriever whose `Expand` returns a longer parent section proves
      the read prompt and the writer's `evidenceBlock` contain the parent text,
      not only the chunk text; fallback path returns the chunk text; existing
      harvest/write tests pass with expansion returning the chunk's own text.

## Verification

- `make verify` green; replay and debug-bundle tests unaffected.
- A unit test with a synthetic passage shows the writer prompt containing text
  that appears only in the parent section returned by `Expand`.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `retrieval.mdc`. `reading.Select` already bounds
  articles/books to `MaxTokens = 4000`; `ExpandWhole` is unbounded and not the
  choice here (Decision 1 in the intent).
- Existing fake retrievers in `backend/research/*_test.go` implement `Expand` and
  `ExpandWhole`; check each fake returns a sensible value once harvest starts
  calling `Expand`.
