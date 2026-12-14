# T94 — A timeline shows the dates its evidence states

**Status**: Pending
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

## Execution plan (filled by /task-1-plan)
