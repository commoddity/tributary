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
The harvest read prompt never says the chunk is a pointer. After expansion the
writer will see neighboring sentences the harvest quote may not cover, so the
stored citation quote and the reader highlight have to follow the same expanded
passage. Literature-review reports still repeat one marker on consecutive
sentences; expansion makes that repeat cover more neighboring claims.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later literature-review run: keep citation quote and highlight on the writer passage; harvest prompt treats the chunk as a pointer; literature-review consecutive markers | |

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
      provenance on the cited chunk id. `SearchResult` chunk-id markers stay as
      they are. Expansion changes the text the harvest reader and writer see, and
      the stored citation quote and reader highlight follow that same text.
- [ ] Confirm the F12 preconditions on this branch before expansion: a
      reported-speech contradiction side is refused, harvest quotes for one chunk
      are merged, and a literature-review citation quote is already the passage
      the writer read. If any of those is missing, land it in this task before
      wiring `Expand`.
- [ ] `research_harvest.prompt` tells the reader that a kept chunk is a pointer
      and that the passage to read is the expanded parent unit. Quotes stay exact
      substrings of that parent text. Bump the prompt version and pin it in a
      prompt test.
- [ ] After `PassageText` resolves the parent unit, `alignSourcesToWriter` stores
      that parent text as the citation quote, clipped only by the same bound
      `evidenceBlock` still applies until T96. The citation popover and reader
      highlight that quote. A sentence that appears only in the parent, not in
      the original chunk, is inside the highlight.
- [ ] Literature-review write prompt: do not repeat the same citation marker on
      consecutive sentences. Cite a passage once for the claims it carries; when
      a second sentence needs a citation, cite a different passage. A sentence
      that adds no new claim carries no marker. This is the rule simple-retrieval
      already uses. Bump `research_write.prompt` and pin the rule in a prompt
      test.
- [ ] Bound the expanded text by `reading.MaxTokens` (use `Expand`, not an
      unbounded whole-section path); record the expanded character count or token
      estimate in trace/debug output so cost impact is inspectable.
- [ ] Measure the real prompt growth on a capped run and record the figure in
      T97. The default `research.job_budget_usd` is raised from `$0.25` to the
      measured figure, because parent units push a literature review toward the
      budget; the raise lands with its measurement, not as a guess.
- [ ] Tests: fake retriever whose `Expand` returns a longer parent section proves
      the read prompt and the writer's `evidenceBlock` contain the parent text,
      not only the chunk text; fallback path returns the chunk text; existing
      harvest/write tests pass with expansion returning the chunk's own text.
      The stored report source quote equals the parent text the writer read. A
      prompt test pins the consecutive-marker rule. If a fake writer still
      repeats one marker on consecutive sentences, assembly or a rewrite leaves
      the second sentence citing a different passage or carrying no marker.

## Verification

- `make verify` green; replay and debug-bundle tests unaffected.
- A unit test with a synthetic passage shows the writer prompt containing text
  that appears only in the parent section returned by `Expand`, and the stored
  citation quote covering that same parent text.
- Harvest prompt test: the read prompt says the chunk is a pointer and the
  parent unit is what is read.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `retrieval.mdc`. `reading.Select` already bounds
  articles/books to `MaxTokens = 4000`; `ExpandWhole` is unbounded and not the
  choice here (Decision 1 in the intent). Chunk-id citations stay; only the
  quoted span follows the writer passage.
- Changing `research_harvest.prompt` or `research_write.prompt` needs an eval
  run under `harness.mdc`; say so at close-out rather than claiming one ran.
- Existing fake retrievers in `backend/research/*_test.go` implement `Expand` and
  `ExpandWhole`; check each fake returns a sensible value once harvest starts
  calling `Expand`.
