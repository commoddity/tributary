# T90 — Parent-section expansion in harvest and writer evidence

**Status**: Done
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
| 2026-12-30 | planned | Pending | Planned | T90 execution plan written; preconditions (reported-speech refusal, harvest quote merge, writer citation quote) present on main | |
| 2026-12-30 | started | Pending | InProgress | execution started on v0b-F12-T90-parent-section-expansion | |
| 2026-12-30 | completed | InProgress | Done | parent-section expansion wired in harvest and writer; prompts bumped; consecutive-marker dedupe; trace records expanded size; verify green | |

## Requirements

- [x] Add an optional expansion callback/wiring to `HarvestDeps` (or a retriever
      method already present on `search.Retriever`) so the read stage's passage
      text for a kept chunk comes from `Expand` (parent section) rather than the
      chunk body; transcripts keep the padded window behavior.
- [x] Wire `HarvestDeps` in `backend/stack/research_service.go` to call the
      retriever's `Expand`; on error, fall back to the chunk text so grounding and
      existing tests keep working.
- [x] Update `PassageText` in `NewResearchService` (or the function it calls) to
      resolve the abstract's/evidence's chunk to its expanded parent unit text,
      with fallback to `st.ListChunkTexts` when expansion fails or returns empty.
- [x] Keep citations, `QuoteAppears` grounding and `Locator`/`SectionPath`
      provenance on the cited chunk id. `SearchResult` chunk-id markers stay as
      they are. Expansion changes the text the harvest reader and writer see, and
      the stored citation quote and reader highlight follow that same text.
- [x] Confirm the F12 preconditions on this branch before expansion: a
      reported-speech contradiction side is refused, harvest quotes for one chunk
      are merged, and a literature-review citation quote is already the passage
      the writer read. If any of those is missing, land it in this task before
      wiring `Expand`.
- [x] `research_harvest.prompt` tells the reader that a kept chunk is a pointer
      and that the passage to read is the expanded parent unit. Quotes stay exact
      substrings of that parent text. Bump the prompt version and pin it in a
      prompt test.
- [x] After `PassageText` resolves the parent unit, `alignSourcesToWriter` stores
      that parent text as the citation quote, clipped only by the same bound
      `evidenceBlock` still applies until T96. The citation popover and reader
      highlight that quote. A sentence that appears only in the parent, not in
      the original chunk, is inside the highlight.
- [x] Literature-review write prompt: do not repeat the same citation marker on
      consecutive sentences. Cite a passage once for the claims it carries; when
      a second sentence needs a citation, cite a different passage. A sentence
      that adds no new claim carries no marker. This is the rule simple-retrieval
      already uses. Bump `research_write.prompt` and pin the rule in a prompt
      test.
- [x] Bound the expanded text by `reading.MaxTokens` (use `Expand`, not an
      unbounded whole-section path); record the expanded character count or token
      estimate in trace/debug output so cost impact is inspectable.
- [ ] Measure the real prompt growth on a capped run and record the figure in
      T97. The default `research.job_budget_usd` is raised from `$0.25` to the
      measured figure, because parent units push a literature review toward the
      budget; the raise lands with its measurement, not as a guess.
- [x] Tests: fake retriever whose `Expand` returns a longer parent section proves
      the read prompt and the writer's `evidenceBlock` contain the parent text,
      not only the chunk text; fallback path returns the chunk text; existing
      harvest/write tests pass with expansion returning the chunk's own text.
      The stored report source quote equals the parent text the writer read. A
      prompt test pins the consecutive-marker rule. If a fake writer still
      repeats one marker on consecutive sentences, assembly or a rewrite leaves
      the second sentence citing a different passage or carrying no marker.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-30
**Codebase snapshot:** `main` at `67dd0e4b` (F12 preconditions present)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T90
**Behavior change:** yes
**Irreversible:** no

### Context for executor

- Goal: make harvest stage 2 and the writer's evidence block read a kept chunk's
  **parent reading unit** (`search.Retriever.Expand`, bounded by
  `reading.MaxTokens = 4000`) instead of the bare chunk body, while keeping
  chunk-id citations, grounding and locators unchanged. The stored citation quote,
  the reader highlight and the writer's passage must be the same expanded text
  (still clipped at `evidenceContextChars = 2000` until T96). Also remove
  consecutive repeated citation markers in literature-review reports and state
  the "chunk is a pointer" rule in `research_harvest.prompt`.
- Precondition reality check (verified on `main`):
  1. Reported-speech contradiction side is refused in `buildContradiction`
     (`clarify.ReportedContradictionClaim`) and pinned by
     `backend/research/grounding_test.go:105`; prompts pinned by
     `backend/prompts/research_prompt_test.go:35,52`. Present.
  2. Harvest merges distinct quotes for one `(job, sub-question, chunk)` in
     `saveKeptEvidence`/`mergeHarvestQuote` (`harvest.go:1390+`), pinned by
     `backend/research/harvest_quote_merge_test.go`. Present.
  3. `alignSourcesToWriter` stores the writer's `PassageText` on the report
     source (`write.go:433,682`), pinned by
     `backend/research/write_test.go:81`. Present.
  No precondition slice is needed; all three stay pinned by their existing tests.
- Key files:
  - `backend/research/harvest.go` (`HarvestDeps`, `chunkTexts`, `readPrompt`,
    `readAndStore`, `saveKeptEvidence`, `shortlistPrompt`)
  - `backend/research/write.go` (`evidenceBlock`, `alignSourcesToWriter`,
    `writerPassageText`, `evidenceContextChars`, `Write`, `Review`,
    `placeMarkers`, `buildBlocks`, `rewriteIDs`)
  - `backend/stack/research_service.go` (`HarvestDeps`, writer `PassageText`)
  - `backend/research/state.go`/`service.go` only if prefixing report-wide
    markers is added to every block after `assemble`
  - `backend/prompts/research_harvest.prompt`, `backend/prompts/research_write.prompt`,
    `backend/prompts/prompts_test.go`
  - `backend/reading/unit.go` (`Unit`, `MaxTokens`)
- Invariants:
  - `Expand` (parent section, bounded by `reading.MaxTokens`) is used, never
    `ExpandWhole` (Decision 1).
  - On `Expand` error or empty text, fall back to `ChunkTexts`/the chunk body so
    grounding and existing tests keep working (`harvest.mdc`, Decision 1).
  - Chunk ids, `QuoteAppears` grounding and `Locator`/`SectionPath` stay on the
    cited chunk. Citations stay literal `[n]` at the end; no new comment may
    justify a shortcut (`comments.mdc`).
  - Transcripts keep the padded window (what `Expand` already returns for a
    segment document via `reading.Select`).
  - Prompt changes bump `version:` front matter and are pinned in
    `backend/prompts/prompts_test.go` (`research_write.prompt` is currently `v26`)
    and `research_prompt_test.go`.

### Steps

1. **Harvest parent expansion** (behavior change, test first).
   - Add a helper `HarvestDeps.expandChunkTexts(ctx, hits)` that for each unique
     chunk id (in `hit.ChunkIDs` order) calls `d.Retriever.Expand(ctx, id)`; a
     non-empty `unit.Text` wins, else it falls back to `d.ChunkTexts(ctx, ids)`
     (when set), else the hit's own `Passage` for its primary chunk. Record the
     expanded character count (sum of unique chunk texts) in the read trace
     payload as `expanded_chars` (and shortlist preview trace if convenient),
     plus `expanded_tokens` from `reading.CountTokens` when non-zero.
   - Route both `previewShortlist`/`d.chunkTexts` and `readAndStore` through the
     expanding helper. In `readPrompt`, render the expanded text: for a single
     chunk id use the expanded text in place of `hit.Passage`; for a joined hit
     either label each constituent with its expanded text or, if a constituent
     has no expanded text, fall back to `hit.Passage` (keep
     `labelsEveryConstituent` behavior valid). `readPrompt` must include the
     parent text that appears only in `Expand` output.
   - Keep `d.ChunkTexts` used for quote attribution/`attributeQuote` acceptance:
     a quote must appear in the expanded text the reader saw. `attributeQuote`
     currently checks `quoteIn(item.Quote, owner.Passage)` for a single-id hit;
     allow it when the quote is in the expanded text too (single-id: accept if in
     `owner.Passage` **or** in `texts[id]`).
   - Tests: new `backend/research/harvest_expand_test.go` with a fake retriever
     whose `Expand` returns `chunk text + " a parent-only sentence"` and a read
     prompt assertion containing the parent-only sentence; a fallback test where
     `Expand` errors and the chunk text is still used; a trace test asserting
     `expanded_chars` is recorded.
   → verify: `go -C backend test ./research -run TestHarvestExpandsParent` fails
     before the production edit (read prompt lacks the parent sentence), passes
     after.
2. **Writer passage expansion**.
   - In `backend/stack/research_service.go`, replace the writer's `PassageText`
     closure (`st.ListChunkTexts` for one id) with a helper that calls
     `retriever.Expand(ctx, chunkID)`; if error/empty fall back to
     `st.ListChunkTexts` then `"" ,false`.
   - `evidenceBlock` and `alignSourcesToWriter` already use `writerPassageText`,
     so they pick up expanded text automatically. Confirm the 2,000-char clip
     bound (`evidenceContextChars`) still applies here and in
     `alignSourcesToWriter` (T96 removes it). Keep the citation quote equal to
     the clipped writer passage until T96.
   - Tests: unit test on `Write` with `PassageText` returning a parent-only
     sentence proves the writer prompt contains it and `rep.Sources[0].Quote` is
     that passage (clipped at 2000 only when longer); extend
     `write_provenance_test.go` or add `write_expand_test.go`. Ensure existing
     tests using `PassageText` still pass.
   → verify: the new test fails before wiring (no parent sentence), passes after.
3. **Harvest + write prompts** (version bumps; pinned tests).
   - `research_harvest.prompt`: add a rule that a kept chunk id is a pointer and
     the passage to read is the expanded parent unit (the surrounding section)
     shown below; quotes must be exact substrings of that shown parent text.
     Bump `version: v4`.
   - `research_write.prompt`: add the consecutive-marker rule (do not repeat the
     same citation marker on consecutive sentences; cite a passage once for the
     claims it carries; if the next sentence needs a citation use a different
     passage or no marker when it adds no new claim). Bump `version: v27`.
   - `backend/prompts/prompts_test.go`: update expected `research_write.prompt`
     version to `v27` (and add `research_harvest.prompt` if not present).
   - `backend/prompts/research_prompt_test.go`: add assertions for the harvest
     pointer/parent rule and the write consecutive-marker rule.
   → verify: `go -C backend test ./prompts` passes; a prompt test fails before
     the prompt text is added.
4. **Literature-review consecutive-marker cleanup** (deterministic, test first).
   - Apply `dedupeAdjacentMarkers` to assembled research blocks so a repeated
     single marker on consecutive sentences is removed, matching simple
     retrieval's rule. Prefer report-wide state (track the last sentence's single
     marker across paragraph boundaries in `assemble` so a paragraph split does
     not defeat it); keep the existing `simple` behavior unchanged.
   - Add a unit test in `backend/research/write_test.go` (or
     `simple_query_test.go` style) where a fake writer repeats `[11]` on two
     consecutive sentences across a block/paragraph and assert the second is
     dropped while distinct markers survive.
   → verify: test fails before the assemble change, passes after.
5. **Run the suite and prompt/private scans**.
   - `make verify` (golangci-lint + comments/boundaries/subject/e2e +
     `go test ./...` + web lint/build). Fix failures without weakening tests.
   - No domain vocabulary in fixtures; keep tests synthetic.
   → verify: `make verify` green.

### Tests to add
- `backend/research/harvest_expand_test.go`:
  `TestHarvestExpandsParentUnit`, `TestHarvestFallsBackToChunkWhenExpandFails`,
  `TestHarvestRecordsExpandedChars`.
- `backend/research/write_expand_test.go` (or extend `write_provenance_test.go`):
  `TestWriteExpandsParentPassageAndQuote`.
- `backend/research/write_test.go`: `TestAssembleDoesNotRepeatAMarkerOnConsecutiveSentences`.
- `backend/prompts/research_prompt_test.go`: harvest pointer/parent rule; write
  consecutive-marker rule.
- Update `backend/prompts/prompts_test.go` expected versions.

### Commit subjects
1. `V0B F12 T90 S1 Read the parent section in harvest and the writer evidence.`
2. `V0B F12 T90 S2 Tell harvest the chunk is a pointer and stop repeated markers.`
3. `V0B F12 T90 S3 Record expanded passage size in the harvest trace.`

### Verify commands
- `go -C backend test ./research ./prompts`
- `make verify`
- `make verify-all` (when done / before PR; Docker required for integration/e2e)

### Risks / pitfalls
- Existing fakes in `backend/research/*_test.go` return empty units/errors from
  `Expand`; the fallback must preserve every old test's passage expectations.
- `readBudget` in `harvest.go` currently sums `len(hit.Passage)` (chunk length),
  not the expanded text; update it to use the rendered text length so a large
  parent does not silently overflow stage 2. Keep the 14,000-char budget and the
  existing first-passage-always-shown rule.
- The `sourcesOf`/`alignSourcesToWriter` clip (2,000 chars) is intentionally kept
  until T96; do not remove `evidenceContextChars` in this task.
- Prompt version `v26 -> v27` must match every test asserting it (search for
  `v26`).
- No test calls a paid API; fake models/retrievers only. The close-out note must
  state that a prompt change needs an eval run under `harness.mdc` rather than
  claiming one ran.

### Pause points
- none

### Out of scope
- Removing the evidence clip / input ceiling (T96).
- Changing chunk-id citations, locators, `QuoteAppears`, export formats.
- Sufficiency-driven harvest, gap rounds (T91), vocabulary (T92/T98).

## Verification

- `make verify` green; replay and debug-bundle tests unaffected.
- `TEST_DATABASE_URL='postgres://tributary:tributary@127.0.0.1:5433/test_evals?sslmode=disable' make test-integration` green (local `tributary-dev-db-1` postgres on port 5433). `make verify-all` not run here because no `TEST_DATABASE_URL` was set; integration suite passed when pointed at the dev DB.
- A unit test with a synthetic passage shows the writer prompt containing text
  that appears only in the parent section returned by `Expand`, and the stored
  citation quote covering that same parent text.
- Harvest prompt test: the read prompt says the chunk is a pointer and the
  parent unit is what is read.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Learnings

- **Fake retrievers in existing harvest/write tests can return empty `Expand` units.** The expansion helper must fall back to `d.ChunkTexts` / `hit.Passage` so old fixtures keep their quote attribution and prompt expectations.
- **Consecutive-marker dedupe needs cross-paragraph state.** A stateless call per block misses a repeated marker split across paragraph boundaries; `sentenceMarkerDeduper` carries the previous sentence's markers through `buildBlocks`.

## Manual test

```bash
go -C backend test ./research ./prompts ./stack
TEST_DATABASE_URL='postgres://tributary:tributary@127.0.0.1:5433/test_evals?sslmode=disable' make test-integration
```

Success: `TestHarvestExpandsTheParentSection`, `TestHarvestFallsBackToChunkWhenExpandFails`, `TestHarvestRecordsExpandedCharsInTrace`, `TestWriteExpandsParentPassageAndQuote`, `TestWriteExpandsParentPassageAndQuote` (writer prompt + source quote) and `TestAssembleDoesNotRepeatAMarkerOnConsecutiveSentences` all pass, and the integration suite is green against the local dev DB. Prompt changes (`research_harvest.prompt` v4, `research_write.prompt` v27) still need an eval run under `harness.mdc` before relying on them in production.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | `V0B F12 T90 S1 Record the operating files and phase stubs.` | c006d6ac |
| S2 | `V0B F12 T90 S2 Read the parent section in harvest and the writer evidence.` | de3b143c |
| S3 | `V0B F12 T90 S3 Tell harvest the chunk is a pointer and stop repeated markers.` | 13fb2875 |
| S4 | `V0B F12 T90 S4 Record expanded passage size in the harvest trace.` | 224c908d |
| S5 | `V0B F12 T90 S5 Record expanded size in the shortlist trace and docs.` | 4796b169 |
| S6 | `V0B F12 T90 S6 Record close-out for parent-section expansion.` | — |

## Notes

- Follow `harness.mdc` and `retrieval.mdc`. `reading.Select` already bounds
  articles/books to `MaxTokens = 4000`; `ExpandWhole` is unbounded and not the
  choice here (Decision 1 in the intent). Chunk-id citations stay; only the
  quoted span follows the writer passage.
- **Prompt changes need a paired eval.** `research_harvest.prompt` (v4) and `research_write.prompt` (v27) were bumped; a capped eval run under `harness.mdc` is required before/after to validate the new pointer and consecutive-marker rules. No paid eval ran here.
- Existing fake retrievers in `backend/research/*_test.go` implement `Expand` and
  `ExpandWhole`; check each fake returns a sensible value once harvest starts
  calling `Expand`.
