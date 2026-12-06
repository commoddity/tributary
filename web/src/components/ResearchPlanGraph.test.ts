// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanGraph from './ResearchPlanGraph.vue'
import { buildGraph, NODE_HEIGHT, segmentHitsBox } from '@/lib/plan-graph'

// Vue Flow measures its container and its nodes with a ResizeObserver, which
// jsdom does not implement.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const concepts = [
  { id: 'c1', term: 'colonial extraction', kind: 'concept' },
  { id: 'c2', term: 'colonial economy', kind: 'concept' },
  { id: 'c3', term: 'post-independence dependence', kind: 'concept' },
]
const relations = [
  { from: 'c1', to: 'c2', relation: 'transforms_into' },
  { from: 'c2', to: 'c3', relation: 'reproduces' },
]

describe('ResearchPlanGraph', () => {
  it('renders one box per concept', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    expect(wrapper.findAll('.vue-flow__node')).toHaveLength(3)
    expect(wrapper.text()).toContain('colonial extraction')
    wrapper.unmount()
  })

  it('gives every node a source and a target handle', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    // An edge attaches to a handle. Nodes without them render and every edge
    // silently disappears, which looks like a broken graph rather than a
    // missing part.
    expect(wrapper.findAll('.vue-flow__handle')).toHaveLength(6)
    wrapper.unmount()
  })

  // Vue Flow draws an edge only once both endpoint nodes have measured
  // non-zero dimensions, and jsdom lays nothing out. The edge data is asserted
  // where it is built instead; the browser test covers the drawing.
  it('emits one edge per relation, labelled in words', () => {
    const graph = buildGraph(concepts, relations)
    expect(graph.edges).toHaveLength(2)
    expect(graph.edges.map((e) => e.label)).toEqual(['transforms into', 'reproduces'])
    // Snake case is a schema detail; the reader gets the phrase.
    expect(graph.edges.every((e) => !e.label.includes('_'))).toBe(true)
  })

  it('sizes its container to its content, so nothing is clipped', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    const container = wrapper.get('.plan-flow').element as HTMLElement
    const height = Number.parseInt(container.style.height, 10)
    expect(height).toBeGreaterThan(0)
    // The figure grows with its nodes rather than cropping them; the canvas is
    // not pannable, so there is no scrolling in either direction.
    const graph = buildGraph(concepts, relations)
    expect(height).toBe(graph.height)
    expect(graph.nodes.every((node) => node.height >= NODE_HEIGHT)).toBe(true)
    wrapper.unmount()
  })

  // A work, an author, or a concept the plan never related is not part of the
  // argument the diagram exists to show. Drawing them as dashed orphans filled
  // the picture with boxes that meant nothing and pushed the real nodes off the
  // bottom.
  it('draws only the concepts a relation connects', () => {
    const wrapper = mount(ResearchPlanGraph, {
      props: { concepts: [...concepts, { id: 'c4', term: 'Walter Rodney', kind: 'actor' }], relations },
    })
    expect(wrapper.findAll('.vue-flow__node')).toHaveLength(3)
    expect(wrapper.text()).not.toContain('Walter Rodney')
    wrapper.unmount()
  })

  // A plan stored before the payload carried concept ids has relations naming
  // ids and concepts with none. Drawing that would be a pile of disconnected
  // boxes presented as a graph, which reads as a broken diagram rather than as
  // missing data.
  it('draws nothing when no relation can resolve', () => {
    const wrapper = mount(ResearchPlanGraph, {
      props: {
        concepts: concepts.map(({ term, kind }) => ({ term, kind })),
        relations,
      },
    })
    expect(wrapper.find('[data-testid="research-plan-graph"]').exists()).toBe(false)
    wrapper.unmount()
  })
})

describe('buildGraph', () => {
  it('gives each depth its own rank, so a chain reads downwards', () => {
    const graph = buildGraph(concepts, relations)
    const [a, b, c] = graph.nodes
    // Top-down, not left-to-right: the causes sit above what they produce, and
    // each rank gets the card's full width for its labels.
    expect(a!.position.y).toBeLessThan(b!.position.y)
    expect(b!.position.y).toBeLessThan(c!.position.y)
    expect(a!.position.x).toBe(b!.position.x)
  })

  it('keeps the whole graph inside the width it was given', () => {
    const graph = buildGraph(concepts, relations, { maxWidth: 420 })
    for (const node of graph.nodes) {
      expect(node.position.x + node.width).toBeLessThanOrEqual(420)
    }
    expect(graph.width).toBeLessThanOrEqual(420)
  })

  it('wraps a rank wider than the figure rather than shrinking the text', () => {
    const wide = [
      { id: 'root', term: 'capitalism' },
      { id: 'a', term: 'extraction' },
      { id: 'b', term: 'dependence' },
      { id: 'c', term: 'underdevelopment' },
      { id: 'd', term: 'neocolonialism' },
    ]
    const fan = [
      { from: 'root', to: 'a', relation: 'determines' },
      { from: 'root', to: 'b', relation: 'determines' },
      { from: 'root', to: 'c', relation: 'determines' },
      { from: 'root', to: 'd', relation: 'determines' },
    ]
    const graph = buildGraph(wide, fan, { maxWidth: 420 })
    // Three fit at 420px, so the fourth goes below the other three instead of
    // being squeezed to an unreadable width.
    const xs = graph.nodes.filter((n) => n.id !== 'root').map((n) => n.position.x)
    expect(new Set(xs).size).toBeLessThanOrEqual(3)
    for (const node of graph.nodes) {
      expect(node.width).toBe(152)
      expect(node.position.x + node.width).toBeLessThanOrEqual(420)
    }
  })

  // A fixed 54px box truncated every definition. The height is computed from
  // the text, and the layout stacks by it, so a long definition makes the node
  // taller instead of being cut off.
  it('grows a node to fit its definition rather than clipping it', () => {
    const short = buildGraph(
      [{ id: 'a', term: 'capitalism', sense: 'an economic system' }, { id: 'b', term: 'imperialism', sense: 'expansion' }],
      [{ from: 'a', to: 'b', relation: 'expresses' }],
    )
    const long = buildGraph(
      [
        { id: 'a', term: 'capitalism', sense: 'an economic system whose expansion produces dependency elsewhere and reorganises it' },
        { id: 'b', term: 'imperialism', sense: 'expansion' },
      ],
      [{ from: 'a', to: 'b', relation: 'expresses' }],
    )
    const shortA = short.nodes.find((n) => n.id === 'a')
    const longA = long.nodes.find((n) => n.id === 'a')
    expect(longA!.height).toBeGreaterThan(shortA!.height)
  })

  it('prefers the gloss to the sense for the node text', () => {
    const graph = buildGraph(
      [
        { id: 'a', term: 'colonial extraction', sense: 'a long definition that would not fit a box', gloss: 'draining surplus' },
        { id: 'b', term: 'underdevelopment', sense: 'x' },
      ],
      [{ from: 'a', to: 'b', relation: 'reproduces' }],
    )
    // The diagram must not simply restate the bullet it sits under.
    expect(graph.nodes.find((n) => n.id === 'a')!.data.gloss).toBe('draining surplus')
  })

  it('does not draw a concept no relation touches', () => {
    const graph = buildGraph([...concepts, { id: 'c4', term: 'Walter Rodney' }], relations)
    expect(graph.nodes.find((n) => n.id === 'c4')).toBeUndefined()
    // And the drawn nodes are exactly the connected ones.
    expect(graph.nodes.map((n) => n.id).sort()).toEqual(['c1', 'c2', 'c3'])
  })

  it('collapses two relations with the same ends into one arrow', () => {
    const doubled = [
      ...relations,
      { from: 'c1', to: 'c2', relation: 'presupposes' },
    ]
    const graph = buildGraph(concepts, doubled)
    // The same line drawn twice with two labels on top read as one relation
    // rendered badly, not as two claims.
    expect(graph.edges).toHaveLength(2)
    expect(graph.edges.find((e) => e.source === 'c1')!.label).toBe('transforms into / presupposes')
  })

  it('places a shared target between the nodes that point at it', () => {
    // Two roots feeding one idea: the barycentre pass should not leave the
    // target over one side, which is what makes the crossing in a fan.
    const shared = [
      { id: 'left', term: 'colonial extraction' },
      { id: 'right', term: 'comprador bourgeoisie' },
      { id: 'end', term: 'post-independence dependence' },
    ]
    const fan = [
      { from: 'left', to: 'end', relation: 'mediates' },
      { from: 'right', to: 'end', relation: 'mediates' },
    ]
    const graph = buildGraph(shared, fan)
    const end = graph.nodes.find((n) => n.id === 'end')!
    const left = graph.nodes.find((n) => n.id === 'left')!
    const right = graph.nodes.find((n) => n.id === 'right')!
    const midpoint = (left.position.x + right.position.x) / 2
    expect(Math.abs(end.position.x - midpoint)).toBeLessThan(left.width)
  })
})

describe('rank-skipping edges', () => {
  // The plan that broke the diagram. `class formation` sits in the root rank and
  // `post-independence dependence` two ranks below it, so the straight curve
  // between them passed underneath the node in the rank it skipped. The same
  // happened to `colonial extraction → underdevelopment`.
  const six = [
    { id: 'surplus_drain', term: 'surplus drain', gloss: 'value leaving Africa' },
    { id: 'decolonization', term: 'decolonization', gloss: 'formal power transfer' },
    { id: 'class_formation', term: 'class formation', gloss: 'elite brokerage' },
    { id: 'colonial_extraction', term: 'colonial extraction', gloss: 'drain under colonial rule' },
    { id: 'neocolonialism', term: 'neocolonialism', gloss: 'sovereignty without economic control' },
    { id: 'post_independence_dependence', term: 'post-independence dependence', gloss: 'external control after sovereignty' },
    { id: 'underdevelopment', term: 'underdevelopment', gloss: 'produced structural weakness' },
  ]
  const sixRelations = [
    { from: 'surplus_drain', to: 'colonial_extraction', relation: 'expresses' },
    { from: 'decolonization', to: 'neocolonialism', relation: 'transforms_into' },
    { from: 'class_formation', to: 'post_independence_dependence', relation: 'mediates' },
    { from: 'neocolonialism', to: 'post_independence_dependence', relation: 'expresses' },
    { from: 'colonial_extraction', to: 'underdevelopment', relation: 'determines' },
    { from: 'post_independence_dependence', to: 'underdevelopment', relation: 'reproduces' },
  ]

  it('never draws an edge that spans more than one row', () => {
    const graph = buildGraph(six, sixRelations)
    const rowOf = new Map<string, number>()
    for (const node of graph.nodes) {
      rowOf.set(node.id, Math.round(node.position.y))
    }
    for (const edge of graph.edges) {
      const from = graph.nodes.find((n) => n.id === edge.source)
      const to = graph.nodes.find((n) => n.id === edge.target)
      expect(from).toBeDefined()
      expect(to).toBeDefined()
      // A segment that crosses more than one row is the bug: it has to pass the
      // row between, and that is where it went behind a node.
      const span = Math.abs((to!.position.y ?? 0) - (from!.position.y ?? 0))
      const gap = Math.max(from!.height, to!.height) + 60
      expect(span).toBeLessThan(gap * 2)
    }
  })

  it('routes a skipping relation through an invisible waypoint', () => {
    const graph = buildGraph(six, sixRelations)
    const waypoints = graph.nodes.filter((n) => n.type === 'waypoint')
    // Two relations skip a rank here, so at least two waypoints exist.
    expect(waypoints.length).toBeGreaterThanOrEqual(2)
    // They draw nothing visible but must have a real box: Vue Flow attaches a
    // handle to a node's measured size, and a zero-size waypoint rendered no edge
    // at all — which is how the two skipping relations vanished the first time.
    for (const waypoint of waypoints) {
      expect(waypoint.width).toBeGreaterThan(0)
      expect(waypoint.height).toBeGreaterThan(0)
      expect(waypoint.data.term).toBe('')
    }
  })

  it('keeps the relation label on the hop a reader meets first', () => {
    const graph = buildGraph(six, sixRelations)
    const labelled = graph.edges.filter((e) => e.label !== '')
    // Every relation still shows its words exactly once, even though it is drawn
    // as two hops.
    expect(labelled.map((e) => e.label).sort()).toEqual(
      ['determines', 'expresses', 'expresses', 'mediates', 'reproduces', 'transforms into'].sort(),
    )
  })
})

describe('segmentHitsBox', () => {
  const box = { left: 342, right: 494, top: 116, bottom: 163 }

  it('finds a diagonal crossing', () => {
    // The hop from `class formation` down to a waypoint left of it, straight
    // through `neocolonialism`. This is the exact geometry that survived three
    // rounds of fixes because the intersection helper was wrong.
    expect(segmentHitsBox(516, 52, 319, 205, box)).toBe(true)
  })

  it('clears a line that misses the box', () => {
    expect(segmentHitsBox(600, 52, 600, 205, box)).toBe(false)
    expect(segmentHitsBox(316, 52, 322, 205, box)).toBe(false)
  })

  it('handles vertical and horizontal segments', () => {
    expect(segmentHitsBox(400, 10, 400, 300, box)).toBe(true)
    expect(segmentHitsBox(300, 140, 560, 140, box)).toBe(true)
    expect(segmentHitsBox(300, 200, 560, 200, box)).toBe(false)
  })
})

describe('edge labels', () => {
  // The label on `colonial extraction → underdevelopment` was drawn at the
  // midpoint of its path, which for a rank-skipping edge is inside the rank it
  // skips. The path had been routed around the obstruction; the label had not.
  const ranked = {
    concepts: [
      { id: 'decolonization', term: 'decolonization', gloss: 'formal power transfer' },
      { id: 'surplus_drain', term: 'surplus drain', gloss: 'value leaving Africa' },
      { id: 'colonial_extraction', term: 'colonial extraction', gloss: 'drain under colonial rule' },
      { id: 'neocolonialism', term: 'neocolonialism', gloss: 'sovereignty without control' },
      { id: 'post_dependence', term: 'post-independence dependence', gloss: 'control after sovereignty' },
      { id: 'underdevelopment', term: 'underdevelopment', gloss: 'produced weakness' },
    ],
    relations: [
      { from: 'decolonization', to: 'neocolonialism', relation: 'transforms_into' },
      { from: 'surplus_drain', to: 'colonial_extraction', relation: 'expresses' },
      { from: 'neocolonialism', to: 'post_dependence', relation: 'expresses' },
      { from: 'colonial_extraction', to: 'underdevelopment', relation: 'determines' },
      { from: 'post_dependence', to: 'underdevelopment', relation: 'reproduces' },
    ],
  }

  it('never places a label inside a node', () => {
    const graph = buildGraph(ranked.concepts, ranked.relations)
    // The label box is measured, not assumed: 12px tall at 10px font with 2px
    // vertical padding, and wide for a long connector. An earlier test used a
    // smaller box than the browser drew, so it passed while the render overlapped
    // a node by 6px.
    const HALF_W = 48
    const HALF_H = 8
    const boxes = graph.nodes
      .filter((n) => n.type === 'plan')
      .map((n) => ({
        left: n.position.x,
        right: n.position.x + n.width,
        top: n.position.y,
        bottom: n.position.y + n.height,
      }))
    for (const edge of graph.edges) {
      if (edge.label === '' || edge.labelX === undefined || edge.labelY === undefined) continue
      const x = edge.labelX
      const y = edge.labelY
      const inside = boxes.some(
        (b) => x + HALF_W > b.left && x - HALF_W < b.right && y + HALF_H > b.top && y - HALF_H < b.bottom,
      )
      expect(inside, `label "${edge.label}" at ${Math.round(x)},${Math.round(y)} is inside a node`).toBe(false)
    }
  })

  it('gives every labelled edge a position to draw its word at', () => {
    const graph = buildGraph(ranked.concepts, ranked.relations)
    const labelled = graph.edges.filter((e) => e.label !== '')
    expect(labelled.length).toBeGreaterThan(0)
    // Every labelled edge carries coordinates in `data`. Vue Flow strips unknown
    // top-level fields, so `data` is the only place they survive — an edge without
    // one would render its line and no word, which is what happened when only the
    // waypointed edge had them.
    for (const edge of labelled) {
      expect(edge.data?.labelX, `edge "${edge.label}" has no label position`).toBeTypeOf('number')
      expect(edge.data?.labelY, `edge "${edge.label}" has no label position`).toBeTypeOf('number')
      expect(edge.type).toBe('labelled')
    }
  })
})
