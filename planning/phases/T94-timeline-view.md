# T94 — A timeline shows the dates its evidence states

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T93
**Next**: T95
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a reader asks a timeline → the plan's periods lie on one axis in the plan's order →
each states the dates its own evidence carries, or says it states none.

F12 made `build-a-timeline` order its sections by the plan's declared period sequence and
refused to sort them by a date parse (F12 Decision 3). This task draws that order and shows
the dates beside it without ever reading them as the order.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Second half of the requested F12a/F12b work | |
| 2026-12-14 | planned | Pending | Planned | The range comes from the dates the period's own footnotes resolve to; the axis never reorders | |
| 2026-12-14 | started | Planned | InProgress | The date reading lands beside T93's view rule rather than beside a second copy of it | |
| 2026-12-14 | completed | InProgress | Done | Five slices; the axis keeps the plan's order and states each period's own date range, with "no date stated" as a designed case | |

## Requirements

- [x] A `build-a-timeline` report renders its periods on one axis, in the plan's declared
      order, never in date order.
- [x] Each period states the range its own cited evidence carries: the earliest and latest
      `published_at` among the footnotes that period's blocks cite.
- [x] A period whose evidence states no date says so, rather than being placed at an inferred
      point or omitted.
- [x] A period whose stated dates contradict its position in the plan's order is marked as
      such and left where the plan put it.
- [x] The same citation context as the prose, so a number in the timeline opens the same
      popover.
- [x] A narrow screen keeps the order readable without a horizontal scroll that hides it.
- [x] The three exporters are untouched.

## Verification

- `make verify-all` green.
- A component test proves period order follows the payload, the stated range is computed from
  the cited dates, and a period with no dated evidence says so.
- A test proves a date order that disagrees with the plan's order does not reorder the axis and
  does produce the marker.
- A test proves a `compare-sources` and a `literature-review` payload render no axis.

**Result.** `make verify` green on `dec70fa`; the integration and browser suites are T95's
gate, and this task changed no Go. `report-view.test.ts` gains 10 cases (`periodRanges` for two
dates, one date, no date, only its own footnotes, payload order, an unresolvable footnote;
`axisOutOfOrder` for a reversed pair, agreeing dates, an undated period between two dated ones,
and a lone undated period). `TimelineView.test.ts` has 9, including order, range text, the
undated sentence, the no-reorder case, the marker, a live chip, and an axis where no period is
dated. `ResearchReportMessage.test.ts` gains the three-view case and loses T93's temporary
"timeline stays prose" case.

Every new test was proved non-vacuous: unexporting `periodRanges` and `axisOutOfOrder` fails
all 10 library cases; defeating the `if (!date) continue` guard fails 3; removing the
`TimelineView` call fails the axis case; and passing the whole `content` instead of
`proseWithoutSections` fails both shaped views.

**Definition of done.**

- Correctness: every acceptance criterion met; four test groups, each proved non-vacuous.
- Security: no new input. Dates come from the server's `published_at`; the prose goes through
  the same `escapeModelHtml` path; no `v-html`; no new dependency.
- Observability: Nothing to observe — a rendering change on an existing path.
- Public interface: unchanged. No payload field, route or OpenAPI entry is added; this task
  only reads fields T93 shipped.
- Docs: `concepts/research.md` now states the timeline's axis, ranges, undated periods and the
  out-of-order marker. `planning/FUTURE.md`'s "Timeline tool and timeline views" item said a
  dedicated view was "extra", with "add a view over dated evidence the report already cites" as
  how to start — which is exactly what shipped — so it is narrowed to the part still unbuilt: a
  tool that places discrete dated events rather than a range per period. The cross-tradition
  comparison item gains one clause noting that the comparison method now has side-by-side
  columns. README states neither fact.

## Notes

- **Reality note after T93:** every report section now carries `identity` and
  `identity_kind` (`work`, `period`, `sub_question`), and `frontend/src/lib/report-view.ts`
  owns `reportView(payload)`, which already answers `'timeline'` for a `build-a-timeline`
  method — today that answer renders the prose path, because `ResearchReportMessage.vue`
  switches only on `'comparison'`. This task adds the `'timeline'` branch and must not
  re-derive the view rule.
- The dates are already on the payload: `PublishedAt` per citation, set in `reportTurn`
  (`backend/research/conversation.go`). No backend date work belongs here, and none of it belongs
  to a search.
- A year in prose is not a date. Only `published_at` counts, so the view cannot place a period
  by reading the report's own words.
- `sortByPeriod` (`backend/research/shape.go:123`) already fixed the order on the server. The
  view renders that order; it does not re-derive it.
- A shaped view draws the sections itself, so pass `proseWithoutSections(payload)` to the prose
  renderer and never the whole `content`, or every section prints twice. Keeping `CitedAnswer`
  mounted even when that prose is empty is what keeps the copy action and the cited-works list.
- A test asserting on rendered markdown must `await flushPromises()` and then `vi.waitFor` on
  the text, because `MessageResponse` parses on a promise (`vue.mdc`).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the timeline view plan. | `010a435` |
| S2 | Read the dates a period's evidence states. | `9b489b2` |
| S3 | Set a timeline's periods on an axis. | `69c828d` |
| S4 | Prove the three methods draw three shapes. | `8ecbe5e` |
| S5 | Say what a timeline looks like in the web app. | `dec70fa` |
| S6 | Record close-out for the timeline view. | — |

## Files Modified

- `frontend/src/lib/report-view.{ts,test.ts}` — `periodRanges`, `axisOutOfOrder`, and their cases
- `frontend/src/components/TimelineView.{vue,test.ts}` — the vertical spine
- `frontend/src/components/ResearchReportMessage.{vue,test.ts}` — the `'timeline'` branch and the
  three-view cases
- `docs/src/content/docs/concepts/research.md` — what a timeline renders
- `planning/FUTURE.md` — the timeline item narrowed to the part still unbuilt

## Learnings

**A period's date is a range over its own footnotes, and the "no date" case is the design.** The
tempting shape is one date per period, which forces a choice the payload does not support: a
period's evidence carries several publication dates. The range is the honest reading, and a
period whose footnotes resolve to no date states that rather than borrowing a neighbour's or
being dropped. Three of the ten library tests exist for cases where the answer is "nothing",
which is the case a naive implementation silently gets wrong.

**The comparison's grouping was reusable and the timeline needed the same rule.** `groupByWork`
already gathers sections by the identity T93 shipped, and for a timeline that identity is the
period. Reusing it meant the axis and the columns cannot disagree about what a section belongs
to. The bug this avoided: computing ranges from `payload.sections` while rendering `columns`,
which drift the moment two sections share a period — the second section's range would have been
read off the wrong index. Ranges are computed per column, from that column's own sections.

**Marking beats correcting when two sources of order disagree.** The plan's order and the
evidence's dates are both facts the reader is entitled to, and neither is authoritative over the
other: code cannot sort "the late colonial period" against "after independence" (F12's decision
3), and a period the plan declares at a position is not moved because a source inside it is
older than the plan suggested. The axis keeps the plan's order and the note says the evidence
disagrees. The test that reverses two periods is what makes this a decision rather than an
omission.

**A vertical spine is not a stylistic choice here.** The comparison's columns are side by side
because works are compared *with each other*; a timeline's periods are read *in sequence*, and a
horizontal axis on a phone hides exactly the order it exists to show. A vertical spine with a
marker per period reads at any width and needs no media query.

**A stale "why" is the part of FUTURE.md that rots first.** The item's "how to start" —
"add a view over dated evidence the report already cites" — was precisely this task, so shipping
it left an item that described its own implementation as future work. The item is now narrowed to
the part still unbuilt. The same check caught T93's close-out claiming those items stayed
accurate, which this task made false; that claim is now scoped to the moment it was written.

Dialectic: no new class. The two test-writing traps this task hit — a test that asserts on
markdown before the parse, and a shaped view that must not also draw the composed body — are
already in `vue.mdc` and in the comment beside the code, both captured at T93.

## Manual test

1. Start the local stack with authentication; every research route needs a bearer token.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Open the **Research setup** panel, choose **Build a Timeline**, leave **All time** on, and
   ask a question about how a term changed. Approve the plan.

   Success: the finished report draws **In the order you set** as a vertical spine, one marker
   per period the plan declared, in the plan's order.

3. Read each period's date line.

   Success: a period whose cited works are dated shows the earliest and latest as a range
   ("2 March 1975 — 1 May 1990"); a period whose cited works carry one date shows it once; a
   period whose cited works record no date reads **No date stated in its evidence**.

4. Open the plan and reorder its periods, then run the research again with the same question.

   Success: the spine follows the new plan order, and it is never re-sorted into date order even
   when the dates would sort differently.

5. Where a period's evidence is dated before the period above it, read the note under its name.

   Success: the period carries "Its evidence is dated before the period above it", and it stays
   where the plan put it.

6. Choose **Compare Sources** on a new question, then **Literature Review** on another.

   Success: the comparison draws its columns and the survey draws plain prose — neither draws the
   timeline's spine.

7. Export the timeline report as Markdown.

   Success: the file has `## <title>` per period as before. No axis, no date line and no marker
   appear in it, so the export matches what the same report produced before this change.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-14
**Codebase snapshot:** `a8fe670` (T93 closed)
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Size note

One capability — a timeline drawn against the dates its evidence states — and the criteria are
one reading function plus one component. It is one task.

### Context for executor

The server already ordered the periods correctly. This task draws that order and states each
period's own date range, read from the citations its blocks cite. It never sorts by date.

Key files:

- `frontend/src/lib/report-view.ts` — `reportView` already returns `'timeline'` for
  `build-a-timeline`; `groupByWork`/`columnWork` already read a period identity. This task adds
  a date reading beside them and does not duplicate the view rule.
- `frontend/src/lib/api.ts` — `CitationPayload.published_at?: string`, an RFC 3339 timestamp
  written by the server. `ResearchTurnPayload.sections[].blocks[].footnotes` are the numbers
  that resolve to it.
- `frontend/src/components/ResearchReportMessage.vue` — the switch. Today it branches
  `view !== 'comparison'` for prose and `v-else` for the comparison; a timeline branch goes
  beside the comparison one, and this is where a timeline currently falls through to prose.
- `frontend/src/components/ComparisonView.vue` — the sibling view to copy for structure: it
  provides no citation context of its own (the parent already does) and renders each section's
  blocks with `linkCitationMarkers`.
- `frontend/src/lib/citation-markdown.ts` — `linkCitationMarkers`, the one way `[n]` becomes a
  chip.
- `backend/research/shape.go:123` — `sortByPeriod`, which fixed the order. Read it, do not call
  it from the client.
- `docs/src/content/docs/concepts/research.md` — the Report section, already describing the
  comparison's columns; the timeline's sentence goes beside it.

Invariants that apply:

- **No date is inferred.** Only `published_at` counts. A year inside the prose is not a date and
  must not be parsed into one.
- **The order is the plan's, never the dates'.** A date that disagrees with the position is a
  fact worth marking, never a reason to move a period.
- A period's range is computed from the footnotes its own blocks cite, so a period citing
  nothing dated says so rather than borrowing a neighbour's date.
- No new dependency; the axis is CSS and the dates are `Intl.DateTimeFormat`.
- Comments are one line and state what the code cannot say.

### Binding decisions

1. **The range is a min and max over the period's own footnotes, and a single date is a range of
   one.** Two dates render as a range; one renders as itself.
2. **A period with no dated evidence says "No date stated" and stays on the axis in its plan
   position.** Dropping it would hide a period the plan declared; placing it at an inferred point
   would invent a fact.
3. **A date out of plan order is marked, not corrected.** When a period's earliest date is
   earlier than the previous period's, the period carries a note saying its evidence dates
   precede the period before it. The axis keeps the plan's order.
4. **The axis is vertical on a narrow screen and vertical everywhere.** A horizontal axis with
   period columns is the comparison's layout, and a horizontal scrollbar is exactly what hides
   the order on a phone. A vertical spine with a marker per period keeps the order readable at
   any width and needs no media query.
5. **The view keys off `reportView`, not off the presence of period identities**, so a survey
   with a stray period concept still renders as prose.
6. **A timeline draws its sections itself**, so `ResearchReportMessage.vue` passes
   `proseWithoutSections(payload)` to the prose renderer in the timeline branch exactly as it
   does for the comparison, or every period prints twice.

### Steps

1. **S1 — record this plan.** Fill this section, set Status `Planned`, add the Status History
   row, update the INDEX row. → verify: this file's header reads `**Status**: Planned` and the
   history has the new row.

2. **S2 — read the range from the citations.** Write the test first in
   `frontend/src/lib/report-view.test.ts`: a period whose blocks cite two dated notes gives the
   earlier and later date; a period citing one gives a range of one; a period citing a note with
   no `published_at` gives none; two periods out of date order keep payload order.
   → verify: the test fails because `periodRanges` does not exist.

3. **S2, continued — the implementation.** Add `periodRanges(sections, citations)` to
   `frontend/src/lib/report-view.ts`, returning per section its earliest and latest date and a
   `dated` flag, reading only `published_at` and only the footnotes that section's blocks cite.
   Add `axisOutOfOrder(periods)` returning which periods' dates precede the one before.
   → verify: the S2 test passes.

4. **S3 — the axis.** Write `frontend/src/components/TimelineView.test.ts` for: one marker per
   period in payload order, each naming its period; a period showing its stated range; a period
   saying "No date stated"; the out-of-order marker on the period that earns it and no
   reordering; a live citation chip in a period's prose. Then add
   `frontend/src/components/TimelineView.vue` (a vertical spine, `data-testid` per period) and
   wire the `'timeline'` branch in `ResearchReportMessage.vue`, passing
   `proseWithoutSections`.
   → verify: `make web-test` green; adding `TimelineView` then deleting its call fails the
   report-message test, which proves the wiring.

5. **S4 — the report-message cases.** Extend `ResearchReportMessage.test.ts`: a
   `build-a-timeline` payload renders the axis and no comparison columns; a comparison and a
   survey render no axis. Replace the temporary "keeps a timeline in prose" case T93 added.
   → verify: `make web-test` green.

6. **S5 — the docs sentence.** Update `docs/src/content/docs/concepts/research.md` so the
   timeline's axis, its stated ranges and its out-of-order marker are stated as what the web app
   draws. → verify: the sentence matches the component's behaviour, read side by side.

### Tests to add

- `frontend/src/lib/report-view.test.ts` — `periodRanges` for two dates, one date, no date, and
  the out-of-order detection.
- `frontend/src/components/TimelineView.test.ts` — order, range text, the undated sentence, the
  marker, a live chip.
- `frontend/src/components/ResearchReportMessage.test.ts` — the three view cases.

### Commit subjects

1. `F18 T94 S1 Record the timeline view plan.`
2. `F18 T94 S2 Read the dates a period's evidence states.`
3. `F18 T94 S3 Set a timeline's periods on an axis.`
4. `F18 T94 S4 Prove the three methods draw three shapes.`
5. `F18 T94 S5 Say what a timeline looks like in the web app.`

### Verify commands

- `cd frontend && yarn vitest run src/lib/report-view.test.ts src/components/TimelineView.test.ts src/components/ResearchReportMessage.test.ts`
- `cd frontend && yarn vue-tsc --noEmit -p tsconfig.app.json`
- `make verify`

### Risks / pitfalls

- **Parsing a year out of the prose** is the tempting shortcut and it invents a date the source
  did not state in that form. Only `published_at` counts.
- **Borrowing a neighbour's date** for a period whose own evidence is undated misattributes
  evidence. The range is over that period's own footnotes.
- **Sorting the axis by date** reverses F12's decision 3. A date that disagrees with the plan's
  order is marked, never acted on.
- A timeline whose periods all lack dates is a legitimate report; the axis must still draw.
- `published_at` is optional on the payload and absent on an old stored turn; a missing value is
  the undated case, not an error.
- `make verify` does not run the browser suite. `T95` is where the rendered result is proved.

### Pause points

- none. No auth, no migration, no deletion, no paid call.

### Out of scope

- Prompt, planner, writer, reviewer and method-document changes.
- Any change to `compare-sources` or `literature-review` rendering.
- A date-based sort, a date repair of the plan, or a `published_at` written by this task.
- The three exporters.
