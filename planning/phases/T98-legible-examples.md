# T98 — The examples say something a reader can understand

**Status**: InProgress
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T97
**Next**: T99
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Found by reading the generated compare pool: every question named works by an alphabetical head and mixed writers with titles | |
| 2026-12-14 | completed | Pending | Done | Catalogue sampled across kinds with summaries, titles-only naming, a length cap and open-ended timeline periods | |
| 2026-12-14 | reopened | Done | InProgress | The pool still paired a commentary with its subject and repeated authors; the question shape was the cause, so it becomes general and the pair travels as data | |

## Description

Path: a reader opens a new chat → reads the three comparison examples → every question names two
real works whose subjects are legible from their own words.

The pools T96 generated were readable as JSON and useless as examples. Every compare question
named a work from the `A`s of the shelf, half of them put a writer's name on one side and a title
on the other, and most ran past the four lines the bubble draws. The timeline pool was 95
questions of one shape: `between YYYY and YYYY`.

## Requirements

- [x] The catalogue a comparison draws from is sampled across every kind and the whole alphabet,
      not taken off a title-ordered head, and it carries each work's summary so the writer can
      judge whether a title means anything.
- [x] ~~A comparison names two works by title, in the question's own text~~ — **superseded by
      decision 11**: the question is now general and the pair travels as data. The naming rule
      shipped and held; it was the shape that was wrong.
- [x] Generation drops any question longer than the bubble holds rather than letting the client
      clamp it mid-sentence.
- [x] A timeline question states its period in words, in any of several shapes: two years, an open
      start, an open end, a decade, or the whole record.
- [x] The client adopts an open period as a bound, so a "since 1989" question does not show All time.
- [x] Choosing an example from another method clears a period a timeline example adopted.
- [x] Both pools are regenerated against the fixed code, and the result is recorded below.

## Verification

- `make verify-all` green.
- The four catalogue and naming rules fail without their fix, proved by restoring the defect:
  `TestSampleAcrossKindsReachesEveryKind` reported `map[article:120]`, and
  `TestSampleAcrossKindsSpreadsThroughTheAlphabet` stopped at `Article 0039`.
- The stale period is proved both ways: with the early return restored, the collapsed strip read
  `2 works, 1912–1921` for a comparison.

**What each requirement rests on.**

| Requirement | Proof |
| --- | --- |
| Sampled across kinds and the alphabet | `TestSampleAcrossKindsReachesEveryKind`, `TestSampleAcrossKindsSpreadsThroughTheAlphabet`, `TestSampleAcrossKindsIsDeterministic`, `TestSampleAcrossKindsHandlesTheEdges` |
| Two titles, never a writer | `TestGenerateSuggestionsDropsAComparisonNamingAWriterInsteadOfATitle`, `TestGenerateSuggestionsDropsAComparisonWhoseWorksAreNotBothNamed` |
| Nothing past the bubble | `TestGenerateSuggestionsDropsAQuestionThatWouldBeClamped` |
| A summary per work | `TestGenerateSuggestionsDescribesEachWorkByItsSummary` |
| A period in any shape | `period-years.test.ts` (`yearsIn`, `spanOf` cases for since/before/up to/bare year) |
| An open period reaches the picker | `ChatView.test.ts` "adopts a period a timeline example leaves open at one end" |
| Another method clears it | `ChatView.test.ts` "drops a timeline's period when a comparison example is chosen after it" |

## Files Modified

- `backend/database/queries/facets.sql` — `FacetWorkCatalogue` replaces `FacetWorks`
- `backend/database/store/facets.go` — the whole catalogue, and `sampleAcrossKinds`
- `backend/search/facets.go` — `Work.Summary`
- `backend/research/suggestions.go` — `namesBoth` without writer substitution, `fitsBubble`,
  `maxBubbleRunes`, the summary in the catalogue lines
- `backend/prompts/research_suggestions_compare.prompt` — v3
- `backend/prompts/research_suggestions_timeline.prompt` — v2
- `frontend/src/lib/period-years.ts` — `Span`, `spanOf`
- `frontend/src/lib/date-range.ts` — the picker's `firstYear`/`lastYear`, shared
- `frontend/src/views/ChatView.vue` — `adoptStatedPeriod`, `resetPeriod`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Sample the comparison catalogue and name works by title. | `7c29700` |
| S2 | Adopt an open period and clear it with its method. | `29e55b7` |
| S3 | Record the legible-example rules and describe what ships. | `2b05790` |
| S4 | Keep a work with no summary in the catalogue. | `669d2a4` |
| S5 | Buy room when a generation call answers nothing. | `0d2eb45` |
| S7 | Record the reopen and its decisions. | `bb302a1` |
| S8 | Carry a comparison's works with their credits. | `7207348` |
| S9 | Refuse a pair that repeats an author or a title word. | `842762d` |
| S10 | Ask a general question and store the claim it rests on. | `facef7a` |
| S11 | Caption each comparison with both works and their credits. | `afd1a0d` |
| S12 | Forward the sampling temperature the pool needs. | `f48b7a4` |
| S13 | Serve deepseek through the plugin that takes a thinking switch. | `fe81ba7` |
| S14 | Leave the wire to the provider declaration. | `89fcdf0` |
| S15 | Record what switching the wire off thinking won. | `378d239` |
| S16 | Read the works and claim a comparison carries. | `49b8cbc` |

S12 was inert until S13: temperature is ignored in thinking mode, so forwarding it did nothing
until thinking was off. S14 is the one that made S13 real — the config default meant the new wire
was never selected, and only a regeneration showed it.

S4 and S5 came out of running the regeneration: the first catalogue excluded every work without a
summary, and the 150-character cap made the writer answer with nothing. Both were found by the
integration suite and the pool itself, not by the unit tests that shipped with S1.

## Reopened — the question stops naming its works

**Reopened**: 2026-12-14, after reading the regenerated pool. The naming rule held, but the pool
still paired a commentary with its own subject (`LENIN 150` beside *Foundations of Leninism*,
*Synopsis of Capital* beside *Capital - Volume II*), and 39% of the pool put the same author on
both sides. Those are relationship failures the prompt cannot fix: the catalogue carries titles,
authors, years and summaries, and nothing about how two works relate.

The deeper cause is that forcing two titles into one sentence is what made the questions hard to
read. **77% of the library's titles exceed 40 characters**, so a 180-character cap holding two of
them leaves almost nothing for the question itself. The shape changed instead: a general question,
with the pair carried as data.

### Reopened decisions

11. **A comparison is a general question about a claim in dispute**, answerable by either work,
    with no hint of which wins. Titles leave the sentence.
12. **`works` widens to objects** — `{title, authors, year, kind}` — because the card shows a
    caption and a tooltip that a bare title cannot fill. A recorded breaking change to
    `GET /v1/research/suggestions`.
13. **Four relationship filters run in Go against the catalogue**, each provable with a real pair:
    same author on both sides; a distinctive title word in common (stemmed, stop-worded); one work
    a synopsis, companion, introduction or commentary of the other; a work titled after a person
    paired with that person's own work. Verified against the two reported pairs — both caught —
    and against Guevara's *Guerrilla Warfare* beside Mao's *On Protracted War*, which survives
    clean.
14. **A pair that fails a filter is rejected outright**, never retried with the same works, and
    the prompt asks for more so the pool stays a reasonable size.
15. **The pool prefers books and keeps articles as a minority**, because a book argues one thing
    for 200 pages and an article is often a report or a rally notice.
16. **A question is capped at 120 characters**, since the 180 existed only to fit two titles.
17. **The shared claim is stored** with the suggestion, so a later reader can check that the
    question really belongs to its pair.
18. **`nameableTitle` relaxes to non-empty.** Its length, colon and conjunction rules existed only
    so a title could sit inside the question; a title now only has to fit a tooltip. This widens
    the eligible catalogue from 93 short-titled books to most of the 150.
19. **The card shows a caption and a tooltip.** The caption is one line of author and year for each
    work (`Stalin 1915 · Gaddafi 1975`); the tooltip carries both full titles, with author and year
    where the corpus records them. An unattributed work contributes nothing to the caption, so a
    pair of them shows no caption at all.
20. **The bubble row stays 112px.** Measured with a caption: 140 characters fit three lines in
    100px, so nothing has to grow.

### Reopened slices

| Sub | Slice |
| --- | --- |
| S7 | Record the reopen and its decisions. |
| S8 | Widen `works` to objects and relax `nameableTitle`. |
| S9 | Refuse a pair that repeats an author, shares a title word, or names its companion. |
| S10 | Rewrite the compare prompt for a general question with a stored claim. |
| S11 | Show the pair on the bubble: a caption of author and year, and a tooltip of titles. |
| S12 | Regenerate the compare pool and record what it reads like. |

## Notes

**The suggestion writer's reasoning is 91% of its spend, and can now be switched off.** Measured
across one regeneration before the fix: 29,696 reasoning tokens against 2,815 output, and the first
call returned **zero** output with its whole 12,000-token budget spent deliberating. `reasoning_effort:
low` was already being sent — DeepSeek's default is `high`, so that is the floor it offers.

Two things were needed, and the second was only found by running it:

1. **The dedicated `plugins/compat_oai/deepseek` plugin**, because the generic
   `compat_oai.OpenAICompatible` validates its config against a closed schema and refuses
   `thinking` (`additional property thinking is not allowed`). `RequestConfig.Extra`, the docs'
   documented escape hatch for undeclared fields, is refused there too. The dedicated plugin takes
   camelCase config (`maxOutputTokens`, `reasoningEffort`) and its typed `ChatConfig` carries
   `Thinking`, so `genkit.go` now has two config dialects and `providers.go` a `WireDeepSeek`.
2. **Leaving `implementation` unset in config.** `config/models.go` defaulted it to `"genkit"`, so
   `wire.go` never saw an empty value and never consulted the provider declaration — the new wire
   was unreachable and production kept the old plugin. The fix accepts `deepseek` as a third value
   and defaults to nothing, which is what makes the declaration authoritative.

After the fix, one call: **6,630 input, 2,788 output, 0 reasoning**, no retry. The pool is 23
questions, average 93 characters, longest 109, every one with a claim.

**The sampling temperature was inert.** `genkit.go` built its config from `max_tokens` and
`reasoning_effort` only, so the `suggestionTemperature` of 0.9 — whose own comment explains the
pool must be varied — never reached the provider on this path. Now forwarded, and
`TestTemperatureReachesTheProvider` fails with `temperature = <nil>` when the line is removed.

**The question stops naming its works.** Forcing two titles into one sentence is what made these
questions hard to read: 77% of the library's titles exceed 40 characters, so a 180-character cap
holding two of them left almost nothing for the question. The card now carries the pair as data —
author and year in a caption, both full titles in the tooltip — and the question is free to be a
question. `namesBoth` was inverted to `mentionsAWork`, which refuses a title or a writer's name
inside the sentence and matches a surname as a whole word so "Leninist" is not read as a mention.

**The generated pools, read by hand at close-out.** Neither writer has an eval baseline, so the
pool is judged by reading it. Against the defects that prompted this task:

| | Before | After |
| --- | --- | --- |
| Compare: longest question | 249 characters, all 26 clamped | 148, none clamped |
| Compare: questions naming an "A"-titled work | most | 1 of 28 |
| Compare: distinct works named | 30, from an alphabetical head | 33, across books and articles |
| Compare: a writer's name on one side | present (`Jeffrey D. Sachs and A Dialogue…`) | none; every name is a catalogue title |
| Timeline: "between X and Y" | 95 of 95 | 3 of 61 |
| Timeline: other shapes | none | 19 "whole record", 10 "since", 9 "from…to", 5 "a century", 2 "before" |

The compare pool is 28 rather than 100 because the sample carries two titles plus a clause inside
180 characters; the timeline's 61 is the honest ceiling of the corpus's dated span. Fewer real
comparisons beat a hundred restatements, which is what the prompt asks for.

The prompt had offered the model a shortcut — "name its writer instead when a title is long" — and
took it: a comparison listed a person on one side and a headline on the other. The catalogue it
was given carried titles only, so nothing told it that "A Dialogue Across Civilisations, for Now"
says nothing to a reader who has not already met the work. Both are now stated, and the title rule
is enforced in code against the catalogue rather than asked for in prose.

The 180-character cap is measured, not chosen: a bubble holds 180 characters at 1512px, 173 at
1440px and 138 at 1280px. Two full titles plus a clause do not fit in less than the widest case,
and the first attempt at 150 made the writer deliberate until it returned an empty answer with its
whole reasoning budget spent — the cap has to be reachable, or the pool comes back empty.
