// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanGraph from './ResearchPlanGraph.vue'
import { buildGraph, NODE_HEIGHT } from '@/lib/plan-graph'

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
