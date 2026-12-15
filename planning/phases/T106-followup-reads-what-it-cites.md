# T106 — A follow-up reads the passage it cites

**Status**: Pending
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T101
**Next**: T107
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, not a new `T106-…` branch — the four follow-up
tasks are F18's and PR #45 already heads that branch. `/task-1-plan` would normally open a branch
named for the task file; the operator chose otherwise on 2026-12-15, and T107–T110 follow suit.
Subjects are `F18 T106 Sn <sentence>.`

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | A debug bundle showed a follow-up given 4 of a report's 57 cited passages, and none of the ones its question named | |

## Description

Path: a reader asks a follow-up on a finished report → clarify supplies the report's own cited
passages, the ones the question needs first → the answer is about what the report actually said.

Measured from one bundle: `context_budget … used_tokens=16000 passages=4 omitted=31
candidates=57`. The report's Cuba citations (chunks `39297`, `66230`, `67843`, `67938`) were
never supplied; the only passage that was is chunk `26847`. Each cited source was expanded
*whole*, and the two sections involved are 200,655 and 217,964 characters, so `ExpandWhole`
fell back to a ~4,000-token window per passage (`backend/clarify/retrieve.go`). Four passages
then spent the whole budget.

The instrumentation ships first, because the proof runs come last and cannot show what the
bundle does not record: T110's three runs are taken after T109, so a bundle without these fields
would leave the passage count existing only in the operator's logs. Settled 2026-12-15: no
baseline run is taken, so this is the only chance to have the fields in place before the one set
of runs that closes the feature.

## Requirements

- [ ] **S1, the bundle says what clarify read.** `BundleKnobs` (`backend/research/debug.go:50`)
      has no chat field at all today, so it gains a `chat` object carrying
      `context_budget_tokens` and `min_passages` (from `cfg.ChatContextBudgetTokens` and
      `cfg.ChatMinPassages`, `research_service.go:89-90`) **and `keep`** — which is
      `search.keep`, a search setting the clarify engine borrows
      (`clarify.NewEngine(retriever, chain, log, cfg.SearchKeep)`), so it is reported under the
      chat object because that is where it shapes the answer, and the field says
      `search.keep` so a reader is not misled about which knob it is.
      A `clarify` trace record then carries the passages supplied, the omitted count and
      `clarify_answer.prompt`'s version
      (`backend/research/debug.go`, `docs/src/content/docs/reference/debug-export.md`). No
      migration — `research_trace` rows key on `job_id` and the column set is unchanged — **but
      the write path does not exist yet**: `ClarifyStore` (`backend/research/clarify.go:17`) has
      `LatestReport`, `BeginChatTurn`, `SaveAssistantMessage` and no trace writer, and
      `TraceFunc` is only reachable from the research deps (`harvest.go`, `service.go`). So S1
      adds one method to that interface (and to the store, reusing `InsertResearchTrace`) and
      calls it from `CorpusClarifier.Clarify`, where the passages and the omitted count are
      already in hand. A bundle from this run states 4 supplied of 57; today it says nothing.
- [ ] **S2, a cited passage is supplied as its own chunk.** Add `Engine.ChunkTexts
      func(ctx, []int64) (map[int64]string, error)` wired to `store.ListChunkTexts` in
      `backend/stack/research_service.go`, and build cited passages from it before any
      expansion. Search hits over the cited works stay second, filling what is left.
      `backend/clarify/retrieve.go`, `assemble.go`, `engine.go`.
- [ ] **S3, the cited passages are ordered by what the question asks.** Rank by question-term
      overlap across title, section and text, so "Cuban" floats `39297`, `66230`, `67843`,
      `67938` to the front. Ties keep citation order; a question sharing no term falls back to
      citation order unchanged.
- [ ] **S4, a windowed passage cites the span it rendered.** `Passage.Locator` comes from the
      reading unit's own span when a passage was windowed, not from `e.Hit.Locator`, so a
      citation points at the sentence it quotes. Measured on one run: citation 49's locator ran
      569,014–570,829 while the quoted "foco" sentence sits at char 566,623.
      `backend/clarify/assemble.go`.
- [ ] **S5, the docs say what a clarification reads.** Two sentences become inaccurate, in
      different ways. `docs/src/content/docs/concepts/research.md:113` says a clarification
      "answers only from the report's evidence and the passages a search of the cited works
      returns" — still true of the sources, imprecise about the order, and it must say the
      report's own cited chunks are read first and a search fills what is left.
      **Line 165 is the one that becomes wrong**: it calls a clarification "one retrieval
      confined to the report's cited works plus one generation", and after this task there are
      two reads (cited chunk texts, then a search over the cited works) before one generation.
      Both lines are fixed, and the reduced-set behaviour is described.
      `docs/src/content/docs/reference/debug-export.md` gains the `chat` knobs and the clarify
      record.

## Tests to add

- `TestClarifySuppliesCitedChunksWithinBudget` — 48 cited chunks over a 200k-char section all
  arrive inside a 16,000-token budget, where today four pass.
- `TestClarifyRanksCitedChunksByQuestionTerms` — a fixture rebuilt from this run's 95 evidence
  rows supplies the four Cuba chunks, in a follow-up that names "Cuban".
- `TestClarifyFallsBackToCitationOrderOnAVagueQuestion` — "more detail" matches no term and
  leaves the order untouched.
- `TestBundleRecordsWhatClarifyRead` — the bundle carries the supplied count, the omitted count
  and the prompt version.
- `TestWindowedPassageCitesTheRenderedSpan` — a windowed passage's locator contains its quoted
  sentence; the locator this run recorded for chunk `26847` does not.

## Verify commands

```bash
go -C backend test ./clarify/... -v
go -C backend test ./research/ -run TestBundleRecordsWhatClarifyRead -v
make verify
```

## Risks / pitfalls

- **Supplying chunk text changes what clarify answers from.** A follow-up needing a sentence
  outside the cited chunk loses it; search hits over the cited works are the second tier for
  that case, and T107's reduced-set note stops the loss from reading as a finding.
- **Ranking by question terms is brittle on a vague follow-up.** It falls back to citation
  order when no term matches, and that fallback is tested rather than assumed.
- Raising `chat.context_budget_tokens` is **not** the fix: the selection is the cause, not the
  ceiling.
