# T94 — A timeline shows the dates its evidence states

**Status**: InProgress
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

## Requirements

- [ ] A `build-a-timeline` report renders its periods on one axis, in the plan's declared
      order, never in date order.
- [ ] Each period states the range its own cited evidence carries: the earliest and latest
      `published_at` among the footnotes that period's blocks cite.
- [ ] A period whose evidence states no date says so, rather than being placed at an inferred
      point or omitted.
- [ ] A period whose stated dates contradict its position in the plan's order is marked as
      such and left where the plan put it.
- [ ] The same citation context as the prose, so a number in the timeline opens the same
      popover.
- [ ] A narrow screen keeps the order readable without a horizontal scroll that hides it.
- [ ] The three exporters are untouched.

## Verification

- `make verify-all` green.
- A component test proves period order follows the payload, the stated range is computed from
  the cited dates, and a period with no dated evidence says so.
- A test proves a date order that disagrees with the plan's order does not reorder the axis and
  does produce the marker.
- A test proves a `compare-sources` and a `literature-review` payload render no axis.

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
| S5 | Say what a timeline looks like in the web app. | — |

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
