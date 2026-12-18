# Clear research-plan diagram with a real layered layout

**Status**: Idea sketch (not scheduled, not numbered)

## What

Replace the plan diagram's hand-rolled layout and Vue Flow canvas with a real
layered layout engine (ELK, `elkjs`) that owns node placement, crossing
minimisation, edge routing and edge-label placement, rendered by our own
SVG/HTML component in the app's style. The diagram must satisfy one hard rule:
**it is clear and reads top-down (or left-right) without arrows crossing nodes
or labels colliding.**

## Why

Vue Flow is an interaction canvas, not a layout engine. Today `buildGraph` in
`frontend/src/lib/plan-graph.ts` hand-rolls rank assignment, barycentre ordering,
channel routing and label nudging, then hands the result to Vue Flow. The
rendered result still mangles: arrows cross, labels land on lines and boxes,
and long routes detach from their nodes (see the screenshot in the chat).

The research settled that a layered layout engine (Sugiyama: cycle breaking,
layer assignment, crossing minimisation, node placement, edge routing) is the
right tool, and that ELK's layered algorithm is the only one that provides all
of it — including orthogonal routing with obstacle avoidance and label space
reserved during layout — in one library. Vue Flow's own docs list dagre/ELK as
third-party layout add-ons and note edge routing is limited. Mermaid v13 now
bundles ELK as its default and renders clear flows, but generating SVG through
Mermaid gives up the app's styling and interactivity; a direct ELK layout plus
our own renderer keeps the tokens, tooltips, tests and a reusable module.

## Research summary

| Option | Layout + routing | Notes |
| --- | --- | --- |
| **ELK (`elkjs`) + own SVG/HTML** | Layered layout, orthogonal routing, ports, label reservation, self-loops and multi-edges | **Chosen.** EPL-2.0 OR GPL-3.0; ships TS types; ~438 KB gz full, ~53 KB gz worker-only, lazy-loaded |
| dagre + own routing | Layered layout only; no routing, label boxes reserved | MIT; still requires us to own routing/labels |
| Mermaid v13 self-hosted | ELK default; clear flows | MIT; restyling generated SVG to app tokens is brittle; previously rejected (see below) |
| Graphviz WASM | `dot`; clear, very fast | EPL-2.0; dated styling |
| D2.js | ELK/dagre | ~5.8 MB gz; too heavy in browser |
| Cytoscape.js + elk/dagre, AntV X6, Grafloria | Layered + partial routing | Viable but heavier; Grafloria is brand new |

Best practices adopted: reserve space for labels during layout (never nudge
afterwards); give parallel edges their own routes; spread ports along node
sides; prefer orthogonal routing; deterministic output.

## What exists today

- `frontend/src/components/ResearchPlanGraph.vue` — Vue Flow component
  (`@xyflow/vue`), renders `buildGraph` output; node/edge renderers are
  `PlanNode` (inside the component) and `PlanEdge.vue`.
- `frontend/src/lib/plan-graph.ts` — hand-rolled depth ranking, barycentre
  ordering, column placement, gutter channels, label placement heuristics.
- `frontend/src/components/ResearchPlanCard.vue` — renders `ResearchPlanGraph`
  under "How the ideas connect" plus the list of relations.
- Tests: `frontend/src/components/ResearchPlanGraph.test.ts` (Vue Flow selectors),
  `frontend/e2e/plan-diagram.spec.ts` and `plan-diagram-7.spec.ts`
  (`.vue-flow__*` selectors and screenshots).
- `planning/FUTURE.md` "Layered graph layout and user-edited diagrams" defers a
  real layered layout engine and says the library must be MIT/Apache-2.0.
  `planning/completed/mvp/learnings/F07.md` records the earlier plan-diagram
  layout fix; the current idea supersedes that direction.

## Confirmed decisions

Interactivity and presentation

- **Static figure** that fits its card; no drag/pan/zoom. Top-down by default.
- **Hover**: hovering a node or edge dims unrelated elements and shows an HTML
  tooltip near it with the concept's full `sense` (or the relation's `why`),
  styled with app tokens.
- **Expand to modal**: a small expand icon on the figure corner is always
  available and opens a larger dialog with the same diagram. Inline, the
  diagram scales down only to a minimum readable scale (about 0.8); below that
  it stays at minimum scale and scrolls horizontally, with the expand button
  prominent. In the modal it fits the dialog and scrolls horizontally if still
  too wide.
- **No rank wrapping**: stacked rows are not broken into extra rows; fixed
  layout width is the card width with horizontal scroll or modal expansion.

Engine and layout

- **ELK layered** via lazy-imported `elkjs` on first diagram, run on the main
  thread (plans have at most 8 ideas); render the relation list immediately and
  fill the figure when layout resolves.
- **Direction rule**: run top-down (`elk.direction: DOWN`) by default; switch
  to left-right (`RIGHT`) only when the top-down result would exceed the card
  width by a large margin and left-right is shorter.
- **Edge labels**: measured as one line (never wrapped), size passed to ELK
  with inline placement (true); render ELK's returned label rects on a
  background pad. Do not place labels ourselves.
- **Node sizing**: render a hidden measurement layer in the component with the
  real classes and fonts, read `getBoundingClientRect`, and pass exact sizes to
  ELK so boxes fit text. No clipped or oversized boxes.
- **Parallel relations**: two relations between the same pair become separate
  routed arrows, each with its own label (no collapsing into "a / b").
- **Cycles and self-loops**: let ELK handle them (cycle breaking, self-loop
  routing); still draw every relation.

Licensing and cleanup

- **EPL-2.0 is allowed** for an unmodified layout library (ELK); general rule
  updated from MIT/Apache-only.
- **Remove Vue Flow**: drop `@xyflow/vue` from `frontend/package.json`, delete
  `ResearchPlanGraph.vue` and `PlanEdge.vue`, and replace the hand-rolled
  layout in `plan-graph.ts`. Keep the plan-specific data mapping (`relationWords`,
  PlanConcept/PlanRelation types) where still needed.
- **Shared module**: build a generic layout-and-render module — caller gives
  nodes (width, height, title, gloss) and edges (label), gets positioned nodes,
  routed edges and a renderer. Plan-specific mapping is a thin adapter on top.

Proof

- **Automated geometry tests** in vitest using real ELK in Node over stored
  plan fixtures: no edge segment passes through a node box, no edge label box
  overlaps a node box or another label, boxes do not overlap, and edge
  crossings are bounded. Plus browser screenshot checks on real plans.
- Replace Vue Flow selectors in `ResearchPlanGraph.test.ts` and the two e2e
  specs with the new component's markers; keep screenshot capture.

Docs

- Record this direction in this idea file and **delete the superseded
  `planning/FUTURE.md` deferred item** ("Layered graph layout and user-edited
  diagrams") as it is now being addressed here; completed learnings stay
  frozen.

## Sketch

1. New `frontend/src/lib/diagram-layout.ts` (or similar): builds the ELK graph,
   runs `elk.layout`, returns positioned nodes, edges with sections/points and
   label rects, plus overall width/height. Generic input/output types.
2. New `frontend/src/components/PlanDiagram.vue` (generic renderer, renamed as
   appropriate): hidden measurement layer → ELK layout → SVG for edges (orthogonal
   paths with arrow markers) and edge labels, HTML nodes for sharp text, hover
   dimming + tooltip, expand button and modal.
3. Plan adapter in `plan-graph.ts` (or `plan-diagram.ts`): maps
   concepts/relations to generic nodes/edges, resolves sources, direction choice,
   and keeps `hasResolvableEdges` / `relationWords`.
4. Update `ResearchPlanCard.vue` to use the new component.
5. Remove `@xyflow/vue`, `ResearchPlanGraph.vue`, `PlanEdge.vue`; update tests
   and e2e specs.
6. Verify geometry tests and screenshots, and update `planning/FUTURE.md`.

## Open questions

- Exact minimum readable scale threshold and whether it needs testing in the
  browser.
- Exact ELK spacing constants (`nodeNode`, `nodeNodeBetweenLayers`,
  `edgeNode`, `edgeEdge`, `edgeLabel` spacing) — tune against real plans and
  the screenshots.
- Whether a cycle's backward edge needs a distinct visual treatment (dashed)
  or ELK's arrow direction alone is enough.
- How to handle a plan where all relations are invalid/unresolvable: draw
  nothing as today.
- Exact modal dialog implementation (existing `Dialog` primitives) and keyboard
  focus behaviour.

## Related ideas

- [`styling-improvements.md`](styling-improvements.md) — app tokens and modal
  style.
- [`theme-palette.md`](theme-palette.md) — colours used by the diagram.
- [`print-export-and-report-panel.md`](print-export-and-report-panel.md) —
  printable/exported reports may eventually include the diagram.
