# T72 — ELK layered research-plan diagram

**Status**: Done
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
| 2026-12-21 | planned | Pending | Planned | execution plan written | |
| 2026-12-21 | completed | Planned | Done | ELK layout + own renderer; Vue Flow removed; geometry + browser tests green | |

## Requirements

- [x] Lazy-import `elkjs` on first diagram; run ELK layered layout on the main thread;
      render the relation list immediately and fill the figure when layout resolves;
      generic layout-and-render module plus a thin plan adapter.
- [x] Static figure fits its card; no drag/pan/zoom; top-down by default, switching to
      left-right only when top-down would exceed card width by a large margin and
      left-right is shorter; no rank wrapping (horizontal scroll/modal instead).
- [x] Hidden measurement layer reads real node and label sizes and passes exact sizes
      to ELK; edge labels measured as one line and placed by ELK (not nudged); parallel
      relations render separate routed arrows with own labels; cycles and self-loops
      drawn by ELK; boxes fit text, nothing clipped.
- [x] Hover dims unrelated elements and shows an HTML tooltip with concept `sense` or
      relation `why` in app tokens; expand icon opens a larger modal dialog with the
      same diagram (fit or horizontal scroll); inline minimum readable scale ~0.8 with
      horizontal scroll below it.
- [x] Remove `@xyflow/vue`, `ResearchPlanGraph.vue`, `PlanEdge.vue`; replace hand-rolled
      layout in `plan-graph.ts`; update `ResearchPlanCard.vue`; keep `relationWords`,
      `PlanConcept`/`PlanRelation` types and `hasResolvableEdges`; EPL-2.0 allowed for
      the unmodified layout library.
- [x] Vitest geometry tests with real ELK in Node over stored plan fixtures: no edge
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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-21
**Codebase snapshot:** `3782843e` on `v0b-F06-T71-admin-branding`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F06
**Task:** T72
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: replace Vue Flow and the hand-rolled layout in `plan-graph.ts` with a generic
ELK (`elkjs` 0.12.x, EPL-2.0, lazy-loaded on the main thread) layout-and-render module
plus a thin plan adapter. The plan figure stays static (no drag/pan/zoom), top-down by
default and left-right only when top-down would exceed card width by a large margin
and left-right is shorter; no rank wrapping. Hidden measurement layer reads real node
and label sizes into ELK; edge labels are measured as one line, reserved by ELK with
`inline` label placement, and rendered on ELK's label rects. Parallel relations are
separate routed arrows with own labels. Cycles and self-loops are drawn by ELK.
Hover dims unrelated elements and shows an HTML tooltip with `sense` or `why`; expand
icon opens a modal dialog with the same diagram. Inline scales down to 0.8 min then
scrolls horizontally; modal fits or scrolls.

Binding choices (intent open questions settled here):
- Minimum readable scale: `MIN_SCALE = 0.8`; below that, keep 0.8 and scroll x.
- ELK spacing: `layered.spacing.nodeNode = 28`, `layered.spacing.nodeNodeBetweenLayers = 44`,
  `layered.spacing.edgeNode = 16`, `layered.spacing.edgeEdge = 12`,
  `layered.spacing.edgeLabel = 6`; `layered.edgeLabels.placement = CENTER`,
  `elk.edgeLabels.inline = true`, `elk.layered.considerModelOrder.strategy = NODES_AND_EDGES`,
  `elk.edgeRouting = ORTHOGONAL`.
- Backward/cycle edges: arrow direction from ELK only; no extra dash style.
- Unresolvable/empty relations: draw nothing (`hasResolvableEdges` stays the gate).
- Modal uses existing `frontend/src/components/ui/dialog` primitives.
- Measurement: hidden layer rendered in `ResearchPlanGraph`/`PlanDiagram` replicates
  node and label classes; `getBoundingClientRect` in browser; in jsdom fall back to
  deterministic estimates so component tests work.
- Generic module: `frontend/src/lib/diagram-layout.ts` (ELK graph build, layout, output
  types) and `frontend/src/components/PlanDiagram.vue` (generic renderer). Plan adapter
  lives in `frontend/src/lib/plan-graph.ts` (keeps `PlanConcept`, `PlanRelation`,
  `relationWords`, `hasResolvableEdges`, `wrapText`, `segmentHitsBox`).

Key files:
- `frontend/package.json` / `frontend/yarn.lock` (add `elkjs`, remove `@xyflow/vue`)
- `frontend/src/lib/diagram-layout.ts` (new)
- `frontend/src/lib/plan-graph.ts` (replace hand-rolled layout with ELK adapter)
- `frontend/src/components/PlanDiagram.vue` (new generic renderer)
- `frontend/src/components/ResearchPlanCard.vue` (use new component)
- delete `frontend/src/components/ResearchPlanGraph.vue`, `frontend/src/components/PlanEdge.vue`
- `frontend/src/components/ResearchPlanGraph.test.ts` (replace Vue Flow selectors; geometry tests with real ELK in Node)
- `frontend/e2e/plan-diagram.spec.ts`, `frontend/e2e/plan-diagram-7.spec.ts` (new markers/screenshots)
- `planning/FUTURE.md` (delete "Layered graph layout and user-edited diagrams" item)
- `docs/src/content/docs/concepts/web-app.md` (diagram description if needed)

Invariants:
- No comments inside function bodies/trailing; exported Go docs only; comment policy
  (`make lint-comments`).
- `yarn --cwd frontend typecheck` must pass with `-p tsconfig.app.json`.
- CSP unchanged: no external resources; SVG inline in app tokens.
- Tests never call paid APIs; ELK is local deterministic.
- Keep `data-testid="research-plan-graph"` and stable hooks for e2e; add new markers
  (e.g. `data-diagram-node`, `data-diagram-edge`).
- Lazy-import `elkjs/lib/elk.bundled.js` (or worker-only `elk-api`? Use bundled main-thread
  `elkjs/lib/elk.bundled.js` lazy dynamic import so Node tests and browser share code).
- `make verify` green per commit.

### Tests to add
- `frontend/src/components/ResearchPlanGraph.test.ts` (rename/replace assertions):
  - geometry with real ELK over fixtures (chain, wide fan, cycle, parallel edges,
    seven-idea plan): no node box overlaps another; no edge segment hits a non-endpoint
    node box; each edge label rect overlaps no node box and no other label rect; bounded
    edge crossings.
  - direction rule: chain/short plan uses DOWN; very wide top-down fan with short
    left-right uses RIGHT only when top-down exceeds wide margin and RIGHT is shorter.
  - parallel relations produce separate edges with own labels; cycles and self-loops
    drawn; unresolvable relations draw nothing.
  - component render after ELK resolves (mock/fast ELK): nodes, edges, edge labels,
    tooltip on hover with sense/why, expand button opens dialog, modal renders same
    diagram, hover dims unrelated elements.
- `frontend/src/lib/branding` unaffected.
- E2E `plan-diagram.spec.ts` / `plan-diagram-7.spec.ts`: replace `.vue-flow__*` with new
  markers; keep screenshots; check nodes/edges visible and no console Vue warnings.
- Consider `frontend/src/lib/diagram-layout.test.ts` for ELK wrapper edge cases.

### Steps
1. **Slice 1 — dependency swap and generic ELK layout module.**
   a. Add failing tests in `frontend/src/lib/diagram-layout.test.ts` for generic ELK
      layout: node positions/width/height returned, orthogonal edge sections/label rects,
      parallel edges routed separately → verify: fails on missing module.
   b. Add `elkjs` (already added), add `frontend/src/lib/diagram-layout.ts` with
      `layoutDiagram(input)` using `elkjs/lib/elk.bundled.js`; deterministic options and
      direction parameter (`DOWN`/`RIGHT`); output `{ nodes, edges, width, height }` where
      edges carry `points`, `labelRect`, `id`, `source`, `target`, `label`.
   c. Commit S1 → verify: typecheck + unit tests green; subject regex.
2. **Slice 2 — plan adapter and ELK math.**
   a. Rewrite `frontend/src/lib/plan-graph.ts` layout export (`planGraphToDiagram` /
      `buildGraph` replacement) preserving `PlanConcept`, `PlanRelation`, `relationWords`,
      `hasResolvableEdges`, `wrapText`, `segmentHitsBox`; tests in
      `ResearchPlanGraph.test.ts` adapted to ELK output, geometry tests using real ELK.
      Direction rule implemented in adapter.
   b. Commit S2 → verify: new geometry tests pass.
3. **Slice 3 — `PlanDiagram.vue` renderer, tooltips, modal, hover; wire card; remove Vue Flow.**
   a. Add failing component tests (replace Vue Flow selectors in `ResearchPlanGraph.test.ts`)
      for nodes/edges/labels, hover tooltip (sense/why), dim unrelated, expand modal.
   b. Implement `frontend/src/components/PlanDiagram.vue` with hidden measurement layer,
      SVG orthogonal edges/arrow markers and label rects, HTML node boxes, hover state,
      tooltip (`data-testid="diagram-tooltip"`), expand button (`data-testid="diagram-expand"`),
      Dialog modal (`data-testid="diagram-modal"`), min scale 0.8 + horizontal scroll.
      Update `ResearchPlanCard.vue`; delete `ResearchPlanGraph.vue`, `PlanEdge.vue`;
      remove `@xyflow/vue` from package.json/lock (`yarn remove @xyflow/vue`).
   c. Commit S3 → verify: component tests + typecheck + `yarn build` green.
4. **Slice 4 — e2e, screenshots, FUTURE cleanup, docs.**
   a. Update `frontend/e2e/plan-diagram.spec.ts` and `plan-diagram-7.spec.ts` selectors
      and assertions; add browser screenshot checks (inline + modal) using stubbed plan
      fixture in a new `frontend/e2e/plan-diagram-static.spec.ts` if needed so it runs in
      default e2e without live DB; verify with Playwright.
   b. Delete superseded `planning/FUTURE.md` item; update web-app docs; run `make verify`.
   c. Commit S4 → verify: `make verify` green, e2e static spec green.
5. Close-out via `/task-3-complete`.

### Commit subjects
1. `V0B F06 T72 S1 Lay out diagrams with ELK in a generic module.`
2. `V0B F06 T72 S2 Map plan concepts and relations onto the ELK layout.`
3. `V0B F06 T72 S3 Render plan diagrams with our own SVG and modal view.`
4. `V0B F06 T72 S4 Prove the ELK plan diagram in browser tests.`
5. `V0B F06 T72 S5 Record close-out for the ELK plan diagram.`

### Verify commands
- `make verify`
- `yarn --cwd frontend vitest run`
- `yarn --cwd frontend typecheck`
- `yarn --cwd frontend playwright test e2e/plan-diagram-static.spec.ts`
- `yarn --cwd frontend playwright test e2e/plan-diagram.spec.ts e2e/plan-diagram-7.spec.ts` (live/stubbed per config)

### Risks / pitfalls
- ELK bundled import in Vitest/jsdom needs Node compatibility; run ELK geometry tests in
  node environment (`// @vitest-environment node`) and component tests with ELK mocked or
  awaited.
- jsdom has no layout (`getBoundingClientRect` = 0); hidden measurement must fall back to
  estimates in jsdom, real measure in browser.
- Removing `@xyflow/vue` can leave stale imports in tests; grep after removal.
- Keep comment policy clean.
- `elkjs` adds ~1.5MB raw; lazy dynamic import in component keeps initial bundle unchanged.
- Label rects from ELK include label position/size; verify format (`labels[0].x/y/width/height`).
- Plan node text fitting: measurement must use same font/classes as render.

### Pause points
- none

### Out of scope
- Printable report readability (T73), F06 proof task (T74), other UI work.

## Learnings

- ELK (`elkjs` 0.12, bundled `elk.bundled.js`) runs on the main thread and yields orthogonal routing with inline edge labels via `elk.edgeLabels.inline = 'true'` and `layered.edgeLabels.placement = 'CENTER'`; lazy dynamic import keeps the main chunk small.
- JSDOM returns zero for `getBoundingClientRect`; the hidden measurement layer falls back to deterministic estimates in tests, while real browser layout uses actual measured boxes.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| S1 | V0B F06 T72 S1 Lay out diagrams with ELK in a generic module. | 811a6961 |
| S2 | V0B F06 T72 S2 Map plan concepts and relations onto the ELK layout. | f5c112f0 |
| S3 | V0B F06 T72 S3 Render plan diagrams with our own SVG and modal view. | cf925fb1 |
| S4 | V0B F06 T72 S4 Prove the ELK plan diagram in browser tests. | 1f72ba9c |
| S5 | V0B F06 T72 S5 Record close-out for the ELK plan diagram. | — |

## Manual test

- Run `yarn --cwd frontend playwright test e2e/plan-diagram-static.spec.ts` and inspect `/tmp/plan-diagram-static.png` and `/tmp/plan-diagram-modal.png`.
- In the app, open a thread with a research plan; verify the diagram reads top-down, edge labels do not collide, hovering dims unrelated nodes and shows the sense/why tooltip, and the expand button opens the modal diagram.
