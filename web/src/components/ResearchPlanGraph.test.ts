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

  it('sizes its container so the graph cannot need scrolling', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    const container = wrapper.get('.plan-flow').element as HTMLElement
    const height = Number.parseInt(container.style.height, 10)
    expect(height).toBeGreaterThan(0)
    // Three columns in one row, so the height stays small: the container is
    // fixed and the canvas is not pannable.
    expect(height).toBeLessThan(NODE_HEIGHT * 4)
    wrapper.unmount()
  })

  it('draws a concept the plan named but never connected', () => {
    const wrapper = mount(ResearchPlanGraph, {
      props: { concepts: [...concepts, { id: 'c4', term: 'Walter Rodney', kind: 'actor' }], relations },
    })
    expect(wrapper.findAll('.vue-flow__node')).toHaveLength(4)
    expect(wrapper.text()).toContain('Walter Rodney')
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
  it('lays a chain out left to right in one row', () => {
    const graph = buildGraph(concepts, relations)
    const [a, b, c] = graph.nodes
    expect(a!.position.x).toBeLessThan(b!.position.x)
    expect(b!.position.x).toBeLessThan(c!.position.x)
    // One row means the y is shared, which is what makes the chain read.
    expect(a!.position.y).toBe(b!.position.y)
  })

  it('keeps the whole graph inside the width it was given', () => {
    const graph = buildGraph(concepts, relations, { maxWidth: 420 })
    for (const node of graph.nodes) {
      expect(node.position.x + node.width).toBeLessThanOrEqual(420)
    }
    expect(graph.width).toBeLessThanOrEqual(420)
  })

  it('marks an unconnected concept as isolated', () => {
    const graph = buildGraph([...concepts, { id: 'c4', term: 'Walter Rodney' }], relations)
    const orphan = graph.nodes.find((n) => n.id === 'c4')
    expect(orphan?.data.isolated).toBe(true)
  })
})
