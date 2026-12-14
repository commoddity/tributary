# T98 — The examples say something a reader can understand

**Status**: Done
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
- [x] A comparison names two works by title, in the question's own text; a writer's name is never
      a substitute for a title.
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

S4 and S5 came out of running the regeneration: the first catalogue excluded every work without a
summary, and the 150-character cap made the writer answer with nothing. Both were found by the
integration suite and the pool itself, not by the unit tests that shipped with S1.

## Notes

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
