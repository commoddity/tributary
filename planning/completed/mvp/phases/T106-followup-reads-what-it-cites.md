# T106 — A follow-up reads the passage it cites

**Status**: Done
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
| 2026-12-15 | planned | Pending | Planned | The clarify trace reuses the service's own `TraceFunc` instead of a new store method, and the reduced-set *line* is left to T107 while the bundle record lands here | |
| 2026-12-15 | completed | Planned | Done | 48 of 48 cited chunks supplied inside the 16,000-token budget at 14,928 tokens; the old path took 3 at 18,483 with 45 omitted | |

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

- [x] **S1, the bundle says what clarify read.** `BundleKnobs` (`backend/research/debug.go:50`)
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
      migration — `research_trace` rows key on `job_id` and the column set is unchanged. The write
      path is the service's existing `TraceFunc` (settled 2026-12-15, see the execution plan): the
      clarifier receives it, so `ClarifyStore` gains no method and the debug flag gates this stage
      like every other. A bundle from this run states 4 supplied of 57; today it says nothing.
- [x] **S2, a cited passage is supplied as its own chunk.** Add `Engine.ChunkTexts
      func(ctx, []int64) (map[int64]string, error)` wired to `store.ListChunkTexts` in
      `backend/stack/research_service.go`, and build cited passages from it before any
      expansion. Search hits over the cited works stay second, filling what is left.
      `backend/clarify/retrieve.go`, `assemble.go`, `engine.go`.
- [x] **S3, the cited passages are ordered by what the question asks.** Rank by question-term
      overlap across title, section and text, so "Cuban" floats `39297`, `66230`, `67843`,
      `67938` to the front. Ties keep citation order; a question sharing no term falls back to
      citation order unchanged.
- [x] **S4, a windowed passage cites the span it rendered.** `Passage.Locator` comes from the
      reading unit's own span when a passage was windowed, not from `e.Hit.Locator`, so a
      citation points at the sentence it quotes. Measured on one run: citation 49's locator ran
      569,014–570,829 while the quoted "foco" sentence sits at char 566,623.
      `backend/clarify/assemble.go`.
- [x] **S5, the docs say what a clarification reads.** Two sentences become inaccurate, in
      different ways. `docs/src/content/docs/concepts/research.md:113` says a clarification
      "answers only from the report's evidence and the passages a search of the cited works
      returns" — still true of the sources, imprecise about the order, and it must say the
      report's own cited chunks are read first and a search fills what is left.
      **Line 165 is the one that becomes wrong**: it calls a clarification "one retrieval
      confined to the report's cited works plus one generation", and after this task there are
      two reads (cited chunk texts, then a search over the cited works) before one generation.
      Both lines are fixed. The reduced-set *line* is T107's, so the docs do not
      claim it yet; what is described here is that the bundle records how much was
      supplied.
      `docs/src/content/docs/reference/debug-export.md` gains the `chat` knobs and the clarify
      record.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-15
**Codebase snapshot:** `16483dc` on `T95-two-views-proof`
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A clarification must read the report's own cited chunks first, so the evidence it needs fits inside
`chat.context_budget_tokens`. Today every cited source is expanded *whole* — `hitOf(src)` builds a
`search.Hit` and `AssembleBudgeted` calls `ExpandWhole` on it — and two 200k-character sections
spend the entire 16,000-token budget on four passages.

The fix is already half-built: `store.ListChunkTexts` returns chunk bodies, `(*store.Store).ChunkTextsByID`
(`backend/database/store/research_debug.go:110`) already wraps it as `map[int64]string`, and a
chunk's body is ~390 tokens. Supply that instead of expanding.

**Two stub corrections this planning pass settles** (the stub is superseded where it differs):

1. **The clarify trace reuses the service's `TraceFunc`, not a new store method.** The stub proposed
   adding a trace writer to `ClarifyStore`. The `Service` already carries `s.Trace TraceFunc`
   (`backend/research/service.go:333`), wired to `store.SaveTrace` only when `debug.research_export`
   is on (`backend/stack/research_service.go:82-84`), and a clarification knows the job id it is
   about — so `CorpusClarifier` gains a `Trace TraceFunc` field and the clarify record is written
   under that job. No interface method, no store method, and the flag keeps doing exactly what it
   does for every other stage.
2. **The reduced-set line is T107's, not this task's.** The stub's Risks line already hands it over;
   the Requirements do not. S1 records the counts in the bundle; nothing here writes the `Limit:`
   line into stored content. T107 does that and would otherwise duplicate this slice.

Key files: `backend/clarify/retrieve.go`, `assemble.go`, `engine.go`, `passage.go`,
`backend/research/clarify.go`, `debug.go`, `backend/stack/research_service.go`,
`docs/src/content/docs/concepts/research.md`, `docs/src/content/docs/reference/debug-export.md`.

Invariants that apply (`harness.mdc`, `retrieval.mdc`, `go.mdc`): the harness reads the corpus only
through `search.Retriever`; a citation must resolve to a verified passage; never iterate a map for
ordered output; no test calls a paid API (fakes only); comments follow `comments.mdc` — no comment
inside a function body.

### Reality check

- `AssembleBudgeted` (`clarify/retrieve.go:109`) logs `context_budget` with `passages`, `omitted`
  and `candidates` but returns only `[]Passage`, so nothing downstream can record the counts. It has
  two callers, both in `clarify` (`InitialRetrieve`, `Gather`).
- `Gather` (`clarify/retrieve.go:63`) has exactly one caller: `CorpusClarifier.Clarify`
  (`research/clarify.go:86`). It takes nine parameters; a tenth would be unreadable.
- `report.Source` carries `ChunkID`, `DocumentID`, `Locator` and `Quote`, so a cited chunk's
  locator is already the span the report's own footnote points at. Nothing new is needed for it.
- `Passage.Locator` is set from `e.Hit.Locator` (`clarify/assemble.go:43`). A windowed unit's own
  span is on `e.Unit.Locator` and is currently discarded — that is S4's defect.
- `BundleKnobs` (`research/debug.go:50`) has no chat field. The values live on
  `svc.Clarifier.Engine` (`.Budget.Tokens`, `.Budget.MinPassages`, `.Keep`), not on `Service`, so
  the bundle reads them from there and no constructor changes.
- `PromptFile = "clarify_answer.prompt"` is exported by `clarify` and already in `bundlePrompts`,
  so the prompt text and version are in the bundle; what is missing is which version a *turn* ran.
- `store.ChunkTextsByID` already has the exact signature S2 needs.

### Steps

1. **S1 — the bundle says what clarify read.**
   - In `backend/research/debug.go`, add `Chat BundleChat `json:"chat"`` to `BundleKnobs` with
     `ContextBudgetTokens int `json:"context_budget_tokens"``, `MinPassages int `json:"min_passages"``
     and `SearchKeep int `json:"search_keep"``. Read them in `DebugBundle` **and** `DebugJobBundle`
     from `s.Clarifier.Engine` (a nil engine or zero budget yields zeros, which reads as "not
     configured" rather than a wrong number). The `search_keep` field's doc comment names it as the
     `search.keep` setting, because the value sits in the chat object for where it acts, not for
     which section of the config it comes from.
   - In `backend/research/clarify.go`, add `Trace TraceFunc` to `CorpusClarifier` and record one
     `TraceEvent{Stage: "clarify", Kind: "clarify"}` under the report's job id, with a payload of
     `cited` (sources considered), `supplied`, `omitted`, `candidates`, `used_tokens`,
     `budget_tokens`, `supplied_chunk_ids` and `prompt_version`. Record it after the prompt version
     is read and before the model call, so a turn that fails to generate still leaves its record.
   - In `backend/stack/research_service.go`, pass `Trace: svc.Trace` when building the
     `CorpusClarifier`. The flag that already gates every other stage gates this one.
   → verify: `TestBundleRecordsWhatClarifyRead` fails first (no `chat` object, no trace row), then
     passes; `TestNewResearchService_wiresTheClarifier` still passes with the flag off, and a new
     case in `backend/stack/research_service_test.go` asserts the clarifier's trace is nil when
     `debug.research_export` is off and non-nil when it is on.

2. **S2 — a cited passage is supplied as its own chunk.**
   - `clarify.Engine` gains `ChunkTexts func(ctx context.Context, ids []int64) (map[int64]string, error)`.
   - `Gather` becomes a method, `func (e *Engine) Gather(ctx context.Context, question string, cited []report.Source, documents []int64) (Context, error)`, because a tenth parameter is unreadable; `CorpusClarifier.Clarify` calls `c.Engine.Gather(...)`.
   - Turn `AssembleBudgeted` into `assembleBudgeted(ctx, r, candidates []candidate, budget, log) ([]Passage, Selection)`
     where `candidate` is `{Hit search.Hit; Text string}`: a non-empty `Text` is used as the unit body
     with no expansion, an empty one goes through the existing `ExpandWhole`/`Expand` path. Build the
     cited candidates from `e.ChunkTexts` over `cited`'s chunk ids; a cited chunk whose text did not
     come back is dropped rather than expanded, and search hits over the cited works follow.
   - `Context` gains `Selection` (`Supplied`, `Omitted`, `Candidates`, `UsedTokens`, `BudgetTokens`),
     filled from the same `reading.Used` the log line already reads.
   → verify: `TestClarifySuppliesCitedChunksWithinBudget` fails first — 48 cited chunks of ~300 tokens
     over a section that `ExpandWhole` reports as 200k characters supply 4 passages today, and 48
     after — then passes.

3. **S3 — the cited passages are ordered by what the question asks.**
   - In `backend/clarify`, add `rankCited(question string, cited []report.Source, texts map[int64]string) []report.Source`
     scoring each source by how many distinct question terms appear in its `Title`, its `SectionPath`
     and its chunk text (case-folded, punctuation trimmed, terms under 4 runes and function words
     dropped through a small local table — `clarify` cannot import `research`, and copying its
     `queryStop` table is the alternative the one-way dependency rules out).
   - Stable-sort by score descending; zero scores keep citation order, so a question sharing no term
     with any chunk leaves the list untouched with no separate branch. Call it in `Gather` before
     the candidates are built.
   → verify: `TestClarifyRanksCitedChunksByQuestionTerms` fails first (four Cuba chunks arrive
     fourth-eighth, so a budget of four passages misses them) and passes; 
     `TestClarifyFallsBackToCitationOrderOnAVagueQuestion` passes and would fail if the ranker
     reordered equal scores.

4. **S4 — a windowed passage cites the span it rendered.**
   - In `clarify/assemble.go`, take `Locator` from `e.Unit.Locator` when `e.Unit.Truncated` is set and
     the unit carries one, and from `e.Hit.Locator` otherwise. A whole unit keeps pointing at the
     chunk the report names; only a window, whose text extends past that chunk, points at the window.
   → verify: `TestWindowedPassageCitesTheRenderedSpan` fails first (a truncated unit's locator is
     replaced by the hit's) and passes; the existing `TestAssemble_numbering` and
     `TestAssemble_carriesTruncation` stay green.

5. **S5 — the docs say what a clarification reads.**
   - `docs/src/content/docs/concepts/research.md:113`: state that the report's own cited chunks are
     read first, ordered by what the question names, and a search of the cited works fills what the
     budget leaves.
   - `docs/src/content/docs/concepts/research.md:165`: the "one retrieval confined to the report's
     cited works plus one generation" sentence becomes two reads then one generation.
   - `docs/src/content/docs/reference/debug-export.md`: `meta.knobs.chat` in the knobs table (naming
     `search_keep` as the `search.keep` setting) and a `clarify` row in the trace table.
   → verify: `make verify` green; the two sentences no longer say one retrieval.

### Tests to add

- `clarify/retrieve_test.go`: `TestClarifySuppliesCitedChunksWithinBudget` — 48 cited sources whose
  chunk texts are ~300 tokens each, an `ExpandWholeFn` that reports a 200,000-character section and
  an `ExpandFn` that returns a 4,000-token window, budget `{Tokens: 16_000, MinPassages: 3}`: all 48
  arrive, and every supplied passage's text is its chunk body, not a section.
- `clarify/retrieve_test.go`: `TestClarifyRanksCitedChunksByQuestionTerms` — eight cited sources
  where four mention "Cuban" in title, section path and body; the question names Cuban agriculture;
  a budget that fits four passages supplies exactly those four.
- `clarify/retrieve_test.go`: `TestClarifyFallsBackToCitationOrderOnAVagueQuestion` — "more detail
  please" shares no term, and the supplied passages are the first cited sources in citation order.
- `clarify/assemble_test.go`: `TestWindowedPassageCitesTheRenderedSpan` — a truncated unit whose own
  locator spans 566,623–567,000 and whose hit spans 569,014–570,829 produces a passage locator at
  the unit's span; a whole unit keeps the hit's.
- `research/clarify_test.go` (new, unit, with a fake implementing `ClarifyStore` and a captured
  `TraceFunc`): `TestBundleRecordsWhatClarifyRead` — the bundle's `meta.knobs.chat` carries the
  budget, the floor and `search.keep` from the engine; the recorded trace row names the supplied and
  omitted counts and the prompt version.
- `backend/stack/research_service_test.go`: the clarifier's `Trace` is set when
  `debug.research_export` is on and nil when it is off.

### Commit subjects

1. `F18 T106 S1 Record what a clarification read in the bundle.`
2. `F18 T106 S2 Supply a cited passage as its own chunk.`
3. `F18 T106 S3 Read the cited chunks the question names first.`
4. `F18 T106 S4 Cite the span a windowed passage rendered.`
5. `F18 T106 S5 Describe what a clarification now reads.`

### Verify commands

```bash
go -C backend test ./clarify/... -v
go -C backend test ./research/ -run TestBundleRecordsWhatClarifyRead -v
go -C backend test ./stack/ -run TestNewResearchService -v
make verify
```

### Risks / pitfalls

- **A cited passage's locator is the report's own.** `store.ChunkText` carries no char span, so a
  cited passage takes `report.Source.Locator`, which is the span the report's footnote already
  points at. That keeps the two views agreeing; T109 revisits attribution for merged hits.
- **Supplying chunk text changes what clarify answers from.** A follow-up needing a sentence outside
  the cited chunk loses it; search hits over the cited works are the second tier for that case, and
  T107's reduced-set note stops the loss from reading as a finding.
- **Ranking by question terms is brittle on a vague follow-up.** It falls back to citation order when
  no term matches, and that fallback is tested rather than assumed.
- Raising `chat.context_budget_tokens` is **not** the fix: the selection is the cause, not the ceiling.
- Do not change `InitialRetrieve`'s behaviour beyond the signature: the corpus-wide quick path has no
  cited chunks and must keep expanding.

### Pause points

- none. No auth, no migration, no deletion, no paid run: every test uses fakes, and the model calls a
  live clarification makes are the operator's normal use of the app.

### Out of scope

- The `Limit:` line a reduced answer carries (T107).
- Re-attributing a quote to the chunk that holds it, and the reviewer's evidence (T109).
- Any change to `chat.context_budget_tokens` or its default.
- The report's prose, the writer prompt and the planner.

## Verification

- `make verify` green on `T95-two-views-proof`: golangci-lint, the comment, boundary, numeral,
  subject, guard, channel, e2e-live and sqlc checks, `go test ./...`, web lint/typecheck/test/build,
  Go build, fixture-term scan.
- `go -C backend vet -tags integration ./...` clean.
- `go -C backend test ./clarify/... ./research/... ./stack/ ./api/` green.
- Measured, not assumed: `TestClarifySuppliesCitedChunksWithinBudget` supplies **48 of 48** cited
  chunks inside a 16,000-token budget at 14,928 tokens used;
  `TestClarifyWithoutChunkTextsCollapsesToAFewPassages` shows the old path taking **3** at 18,483
  tokens with 45 omitted — the shape the bundle reported as 4 of 57.
- The ranking test fails without the ranking (`[1 2 3 4]`, citation order) and passes with it
  (`[3 4 6 8]`), checked by reverting `rankCited`'s early return temporarily.
- `make docs` builds 60 pages.
- `make verify-all` stays for T110: this task added no route and no browser path.
- Definition of done: security — no untrusted input path changed, no auth, no secret; the clarify
  route and its permission are untouched. Observability — the path already logs `context_budget`
  at info, and it now also records a `clarify` trace row gated by `debug.research_export`; a chunk
  text read that fails logs `clarify_chunk_texts outcome=failed` with the store's error.

## Files Modified

- `backend/clarify/retrieve.go` — `Engine.Gather`, `candidate`, `assembleBudgeted`, `Selection`.
- `backend/clarify/rank.go` (new), `rank_test.go` (new), `retrieve_test.go`, `assemble.go`,
  `assemble_test.go`, `engine.go`
- `backend/research/clarify.go`, `clarify_trace.go` (new), `clarify_test.go` (new), `debug.go`,
  `debug_test.go`
- `backend/stack/research_service.go`, `research_service_test.go`
- `docs/src/content/docs/concepts/research.md`, `docs/src/content/docs/reference/debug-export.md`
- `.cursor/rules/harness.mdc`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record what a clarification read in the bundle. | `c6cc145` |
| S2 | Supply a cited passage as its own chunk. | `d809799` |
| S3 | Read the cited chunks the question names first. | `0eb7f09` |
| S4 | Cite the span a windowed passage rendered. | `ee3d835` |
| S5 | Describe what a clarification now reads. | `ab7015f` |
| S6 | Record close-out for the follow-up that reads what it cites. | — |

## Notes

The execution plan above supersedes the earlier stub text where the two differ: the clarify trace
rides the service's existing `TraceFunc` rather than a new `ClarifyStore` method, and the reduced
answer's `Limit:` line belongs to T107.

## Learnings

**A budget spent on the wrong unit is not a budget that is too small.** The bundle said
`passages=4 omitted=31 candidates=57`, which reads as an answer starved of context. The unit was the
defect: each cited source was expanded to its 200k-character parent section, so one passage cost
4,000 tokens and the ceiling was reached after three. The same 16,000 tokens hold 48 chunk bodies.
Raising `chat.context_budget_tokens` would have bought four more passages and left the ratio intact —
which is why the intent excludes it.

**A ranked list has a winner, so a cited set needs an order of its own.** Citation order is the
report's reading order, not the follow-up's. The four Cuba citations sat last of 57 and were cut
before they were considered. Scoring each cited chunk by the question's own terms costs one pass over
text that was already being read, and it degrades to citation order when the question shares no term
— so a vague "more detail" is unaffected.

**A locator guard that compares the wrong pair of ids passes for the wrong reason.** The first
version of `passageLocator` compared `Unit.Locator.DocumentID` with `Hit.DocumentID`; the hit's own
`DocumentID` field is 0 when only the locator is populated, so the guard never fired and the window's
span was silently discarded — the same class of bug the task fixes. The test caught it because it
asserted a specific character offset rather than "a locator exists". The guard now asks whether the
unit carries a span at all, which is the property it actually needs.

**Instrumentation that arrives after the proof is instrumentation nobody reads.** T110's runs are
taken once, after T109. A bundle without `meta.knobs.chat` and a `clarify` trace row would leave the
supplied and omitted counts in a container log that is not part of the record, and the fix's effect
would be unverifiable exactly where it matters. The bundle fields therefore ship in the first slice,
before the behaviour they measure.

## Manual test

1. Start the local stack with the debug export on:

   ```bash
   printf 'debug:\n  research_export: true\n' >> /tmp/tributary-debug.yaml
   ```

   then run `make stack-up` and `go -C backend run ./cmd/tributary serve --config <your config>` with
   `debug.research_export: true` in that config. Success: the header shows a **DEBUG** button.

2. Ask a research question that cites many works, then send a follow-up naming one of them
   ("what did it say about <a term only one work uses>?"). Success: the answer answers from that
   work's own passage rather than the report's opening.

3. Download the bundle: press **DEBUG**, or

   ```bash
   curl -sS -H "Authorization: Bearer $TOKEN" \
     "http://127.0.0.1:8080/v1/conversations/$CONVERSATION_ID/debug.json" -o debug.json
   jq '.meta.knobs.chat, [.jobs[].trace[] | select(.stage=="clarify")]' debug.json
   ```

   Success: `context_budget_tokens`, `min_passages` and `search_keep` are present, and the `clarify`
   row carries `supplied`, `omitted`, `candidates`, `prompt_version` and `supplied_chunk_ids`.

4. Confirm the supplied set is large where it used to be four:

   ```bash
   jq '[.jobs[].trace[] | select(.stage=="clarify") | {supplied, omitted, candidates, used_tokens, budget_tokens}]' debug.json
   ```

   Success: `supplied` is close to `candidates` for a report whose sections are large, rather than a
   single-digit number of a fifty-plus candidate set.

5. Open a citation chip on the follow-up's answer and check the reader lands on the quoted sentence.
   Success: the highlighted span contains the words the answer quoted, rather than starting hundreds
   of thousands of characters later.

