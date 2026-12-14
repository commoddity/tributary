# T95 — The two views, proved against a survey that did not change

**Status**: Pending
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T94
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: one question, three methods, three renderings — works side by side, periods on an axis,
and a survey that looks exactly as it did before the feature.

This is the feature's holistic proof. It runs the walk F12's T74 already built, and asserts on
what a reader sees rather than on what the payload holds: the columns, the axis, the stated
dates, the unchanged survey, and the exports byte-identical for all three.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Holistic proof of F18 | |

## Requirements

- [ ] One question under each of the three methods renders its own view, proved on the real
      search layer with scripted models.
- [ ] `compare-sources` shows a column per work with each disagreement naming its pair.
- [ ] `build-a-timeline` shows the periods in the plan's order with the dates their evidence
      states, and names the period that states none.
- [ ] `literature-review` renders as it did before this feature, proved by comparing against a
      fixture captured from the current `main`.
- [ ] Every citation in every view opens the same popover its prose counterpart does.
- [ ] Markdown, the print page and the EPUB are byte-identical to `main` for all three methods.
- [ ] A browser spec walks the two views end to end with the auth gate stubbed, per `vue.mdc`.

## Verification

- `make verify-all` green.
- The three-method walk passes; disabling a view makes its assertion fail, which is what makes
  the proof non-vacuous.
- The exports are compared to a fixture, not merely checked for a 200.

## Notes

- Reuse T74's fixture (`backend/research/shape_proof_integration_test.go`) rather than seeding a
  second corpus: ingest dedupes on the content hash, and a second walk proves the same sentence
  twice.
- The survey's "unchanged" claim needs a fixture captured before the view work lands, or it
  proves only that today's code agrees with today's code. **Reality note after T93:** capture that
  fixture from `5867c24`, the commit before the comparison view, so the claim is about the survey
  and not about itself.
- **Reality note after T94:** both views ship. `reportView` returns `'comparison'`,
  `'timeline'` or `'prose'`, and `ResearchReportMessage.vue` renders `ComparisonView` for the
  first and `TimelineView` for the second. This task proves the three shapes end to end; it does
  not build a fourth or re-test the columns and the spine, which their own component suites
  cover.
- **Reality note after T93:** the comparison's assertions exist as component tests
  (`ComparisonView.test.ts`, `ResearchReportMessage.test.ts`). This task's job is the walk and the
  browser spec, not a second unit test of the columns.
- Disabling a view to prove the walk is non-vacuous means removing its call in
  `ResearchReportMessage.vue`, as T93's own check did.

## Execution plan (filled by /task-1-plan)
