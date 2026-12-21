# T72 — ELK layered research-plan diagram

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T69
**Next**: T73
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the research-plan diagram is laid out by ELK (`elkjs`) and rendered by our own
SVG/HTML component in the app's style; Vue Flow and the hand-rolled layout are removed.
The diagram reads top-down (or left-right when shorter) with no arrows crossing nodes
or labels colliding.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] Lazy-import `elkjs` on first diagram; run ELK layered layout on the main thread;
      render the relation list immediately and fill the figure when layout resolves;
      generic layout-and-render module plus a thin plan adapter.
- [ ] Static figure fits its card; no drag/pan/zoom; top-down by default, switching to
      left-right only when top-down would exceed card width by a large margin and
      left-right is shorter; no rank wrapping (horizontal scroll/modal instead).
- [ ] Hidden measurement layer reads real node and label sizes and passes exact sizes
      to ELK; edge labels measured as one line and placed by ELK (not nudged); parallel
      relations render separate routed arrows with own labels; cycles and self-loops
      drawn by ELK; boxes fit text, nothing clipped.
- [ ] Hover dims unrelated elements and shows an HTML tooltip with concept `sense` or
      relation `why` in app tokens; expand icon opens a larger modal dialog with the
      same diagram (fit or horizontal scroll); inline minimum readable scale ~0.8 with
      horizontal scroll below it.
- [ ] Remove `@xyflow/vue`, `ResearchPlanGraph.vue`, `PlanEdge.vue`; replace hand-rolled
      layout in `plan-graph.ts`; update `ResearchPlanCard.vue`; keep `relationWords`,
      `PlanConcept`/`PlanRelation` types and `hasResolvableEdges`; EPL-2.0 allowed for
      the unmodified layout library.
- [ ] Vitest geometry tests with real ELK in Node over stored plan fixtures: no edge
      segment through a node box, no label overlaps a node or another label, boxes do
      not overlap, edge crossings bounded; replace Vue Flow selectors in
      `ResearchPlanGraph.test.ts` and the two e2e specs; browser screenshot checks;
      delete the superseded `planning/FUTURE.md` "Layered graph layout and user-edited
      diagrams" item; `make verify` green.

## Verification

- `make verify` green; geometry tests and browser screenshots pass on real plans.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F10 intent; original idea content is preserved in the intent and this stub.
- Open questions to settle in execution planning: minimum readable scale threshold;
  exact ELK spacing constants tuned on real plans; backward-cycle edge treatment
  (dashed vs arrow only); empty/unresolvable relation plan draws nothing; modal dialog
  primitives and keyboard focus behavior.
- `frontend/src/lib/plan-graph.ts` hand-rolls ranking/barycentre/routing today.
