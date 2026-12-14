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
  { id: 'c1', term: 'resource extraction', kind: 'concept' },
  { id: 'c2', term: 'export economy', kind: 'concept' },
  { id: 'c3', term: 'post-transfer dependence', kind: 'concept' },
]
const relations = [
  { from: 'c1', to: 'c2', relation: 'transforms_into' },
  { from: 'c2', to: 'c3', relation: 'reproduces' },
]

describe('ResearchPlanGraph', () => {
  it('renders one box per concept', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    expect(wrapper.findAll('.vue-flow__node')).toHaveLength(3)
    expect(wrapper.text()).toContain('resource extraction')
    wrapper.unmount()
  })

  it('gives every node a source and a target handle', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    expect(wrapper.findAll('.vue-flow__handle')).toHaveLength(6)
    wrapper.unmount()
  })

  it('registers its renderers without letting Vue make them reactive', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    expect(wrapper.findAll('.vue-flow__node')).toHaveLength(3)
    expect(wrapper.vm.$.setupState.edgeTypes.labelled.__v_skip).toBe(true)
    expect(wrapper.vm.$.setupState.nodeTypes.plan.__v_skip).toBe(true)
    wrapper.unmount()
  })

  it('emits one edge per relation, labelled in words', () => {
    const graph = buildGraph(concepts, relations)
    expect(graph.edges).toHaveLength(2)
    expect(graph.edges.map((e) => e.label)).toEqual(['transforms into', 'reproduces'])
    expect(graph.edges.every((e) => !e.label.includes('_'))).toBe(true)
  })

  it('sizes its container to its content, so nothing is clipped', () => {
    const wrapper = mount(ResearchPlanGraph, { props: { concepts, relations } })
    const container = wrapper.get('.plan-flow').element as HTMLElement
    const height = Number.parseInt(container.style.height, 10)
    expect(height).toBeGreaterThan(0)
    const graph = buildGraph(concepts, relations)
    expect(height).toBe(graph.height)
    expect(graph.nodes.every((node) => node.height >= NODE_HEIGHT)).toBe(true)
    wrapper.unmount()
  })

  it('draws only the concepts a relation connects', () => {
    const wrapper = mount(ResearchPlanGraph, {
      props: { concepts: [...concepts, { id: 'c4', term: 'A. Writer', kind: 'actor' }], relations },
    })
    expect(wrapper.findAll('.vue-flow__node')).toHaveLength(3)
    expect(wrapper.text()).not.toContain('A. Writer')
    wrapper.unmount()
  })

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
      { id: 'root', term: 'market economy' },
      { id: 'a', term: 'extraction' },
      { id: 'b', term: 'dependence' },
      { id: 'c', term: 'structural weakness' },
      { id: 'd', term: 'external dependency' },
    ]
    const fan = [
      { from: 'root', to: 'a', relation: 'determines' },
      { from: 'root', to: 'b', relation: 'determines' },
      { from: 'root', to: 'c', relation: 'determines' },
      { from: 'root', to: 'd', relation: 'determines' },
    ]
    const graph = buildGraph(wide, fan, { maxWidth: 420 })
    const xs = graph.nodes.filter((n) => n.id !== 'root').map((n) => n.position.x)
    expect(new Set(xs).size).toBeLessThanOrEqual(3)
    for (const node of graph.nodes) {
      expect(node.width).toBe(152)
      expect(node.position.x + node.width).toBeLessThanOrEqual(420)
    }
  })

  it('grows a node to fit its definition rather than clipping it', () => {
    const short = buildGraph(
      [{ id: 'a', term: 'market economy', sense: 'an economic system' }, { id: 'b', term: 'expansionism', sense: 'expansion' }],
      [{ from: 'a', to: 'b', relation: 'expresses' }],
    )
    const long = buildGraph(
      [
        { id: 'a', term: 'market economy', sense: 'an economic system whose expansion produces dependency elsewhere and reorganises it' },
        { id: 'b', term: 'expansionism', sense: 'expansion' },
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
        { id: 'a', term: 'resource extraction', sense: 'a long definition that would not fit a box', gloss: 'draining surplus' },
        { id: 'b', term: 'structural weakness', sense: 'x' },
      ],
      [{ from: 'a', to: 'b', relation: 'reproduces' }],
    )
    expect(graph.nodes.find((n) => n.id === 'a')!.data.gloss).toBe('draining surplus')
  })

  it('does not draw a concept no relation touches', () => {
    const graph = buildGraph([...concepts, { id: 'c4', term: 'A. Writer' }], relations)
    expect(graph.nodes.find((n) => n.id === 'c4')).toBeUndefined()
    expect(graph.nodes.map((n) => n.id).sort()).toEqual(['c1', 'c2', 'c3'])
  })

  it('collapses two relations with the same ends into one arrow', () => {
    const doubled = [
      ...relations,
      { from: 'c1', to: 'c2', relation: 'presupposes' },
    ]
    const graph = buildGraph(concepts, doubled)
    expect(graph.edges).toHaveLength(2)
    expect(graph.edges.find((e) => e.source === 'c1')!.label).toBe('transforms into / presupposes')
  })

  it('places a shared target between the nodes that point at it', () => {
    const shared = [
      { id: 'left', term: 'resource extraction' },
      { id: 'right', term: 'regional merchant class' },
      { id: 'end', term: 'post-transfer dependence' },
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
  const six = [
    { id: 'surplus_drain', term: 'surplus drain', gloss: 'value leaving Africa' },
    { id: 'sovereignty transfer', term: 'sovereignty transfer', gloss: 'formal power transfer' },
    { id: 'class_formation', term: 'class formation', gloss: 'elite brokerage' },
    { id: 'colonial_extraction', term: 'resource extraction', gloss: 'drain under colonial rule' },
    { id: 'external dependency', term: 'external dependency', gloss: 'sovereignty without economic control' },
    { id: 'post_independence_dependence', term: 'post-transfer dependence', gloss: 'external control after sovereignty' },
    { id: 'structural weakness', term: 'structural weakness', gloss: 'produced structural weakness' },
  ]
  const sixRelations = [
    { from: 'surplus_drain', to: 'colonial_extraction', relation: 'expresses' },
    { from: 'sovereignty transfer', to: 'external dependency', relation: 'transforms_into' },
    { from: 'class_formation', to: 'post_independence_dependence', relation: 'mediates' },
    { from: 'external dependency', to: 'post_independence_dependence', relation: 'expresses' },
    { from: 'colonial_extraction', to: 'structural weakness', relation: 'determines' },
    { from: 'post_independence_dependence', to: 'structural weakness', relation: 'reproduces' },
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
      const span = Math.abs((to!.position.y ?? 0) - (from!.position.y ?? 0))
      const gap = Math.max(from!.height, to!.height) + 60
      expect(span).toBeLessThan(gap * 2)
    }
  })

  it('routes a skipping relation without inventing a node for it', () => {
    const graph = buildGraph(six, sixRelations)
    expect(graph.nodes.filter((n) => n.type === 'waypoint')).toHaveLength(0)
    const reaches = (from: string, to: string) => {
      const seen = new Set<string>()
      const walk = (id: string): boolean => {
        if (id === to) return true
        if (seen.has(id)) return false
        seen.add(id)
        return graph.edges.filter((e) => e.source === id).some((e) => walk(e.target))
      }
      return walk(from)
    }
    expect(reaches('class_formation', 'post_independence_dependence')).toBe(true)
    expect(reaches('colonial_extraction', 'structural weakness')).toBe(true)
  })

  it('keeps the relation label on the hop a reader meets first', () => {
    const graph = buildGraph(six, sixRelations)
    const labelled = graph.edges.filter((e) => e.label !== '')
    expect(labelled.map((e) => e.label).sort()).toEqual(
      ['determines', 'expresses', 'expresses', 'mediates', 'reproduces', 'transforms into'].sort(),
    )
  })
})

describe('a plan whose arrows form a cycle', () => {
  const cyclic = [
    { id: 'mass_party_authoritarianism', term: 'mass-party authoritarian rule' },
    { id: 'security_apparatus_authoritarianism', term: 'security-apparatus authoritarian rule' },
    { id: 'coercive_repression', term: 'coercive repression' },
  ]
  const cyclicRelations = [
    { from: 'mass_party_authoritarianism', to: 'security_apparatus_authoritarianism', relation: 'contradicts' },
    { from: 'security_apparatus_authoritarianism', to: 'coercive_repression', relation: 'presupposes' },
    { from: 'coercive_repression', to: 'security_apparatus_authoritarianism', relation: 'reproduces' },
  ]

  it('lays out instead of looping forever', () => {
    const graph = buildGraph(cyclic, cyclicRelations)
    expect(graph.nodes).toHaveLength(3)
    expect(graph.edges).toHaveLength(3)
    expect(graph.height).toBeGreaterThan(0)
  })

  it('still ranks a chain by depth around the cycle', () => {
    const graph = buildGraph(cyclic, cyclicRelations)
    const at = (id: string) => graph.nodes.find((n) => n.id === id)!
    expect(at('mass_party_authoritarianism').position.y).toBeLessThan(
      at('security_apparatus_authoritarianism').position.y,
    )
    expect(at('security_apparatus_authoritarianism').position.y).toBeLessThan(
      at('coercive_repression').position.y,
    )
  })

  it('lays out a loop nothing outside it points at', () => {
    const ring = [
      { id: 'a', term: 'surplus drain' },
      { id: 'b', term: 'dependency' },
      { id: 'c', term: 'underdevelopment' },
    ]
    const ringRelations = [
      { from: 'a', to: 'b', relation: 'determines' },
      { from: 'b', to: 'c', relation: 'reproduces' },
      { from: 'c', to: 'a', relation: 'presupposes' },
    ]
    const graph = buildGraph(ring, ringRelations)
    expect(graph.nodes).toHaveLength(3)
    expect(new Set(graph.nodes.map((n) => n.position.y)).size).toBeGreaterThan(1)
  })

  it('draws an arrow an idea draws to itself without hanging', () => {
    const selfLoop = [{ id: 'a', term: 'expansionism' }, { id: 'b', term: 'dependency' }]
    const graph = buildGraph(selfLoop, [
      { from: 'a', to: 'a', relation: 'reproduces' },
      { from: 'a', to: 'b', relation: 'determines' },
      { from: 'b', to: 'a', relation: 'presupposes' },
    ])
    expect(graph.edges).toHaveLength(3)
    expect(graph.nodes).toHaveLength(2)
  })

  it('keeps a two-way pair apart rather than stacking it', () => {
    const pair = buildGraph(
      [{ id: 'a', term: 'expansionism' }, { id: 'b', term: 'dependency' }],
      [
        { from: 'a', to: 'b', relation: 'determines' },
        { from: 'b', to: 'a', relation: 'presupposes' },
      ],
    )
    const [first, second] = pair.nodes
    expect(first!.position.y).not.toBe(second!.position.y)
    expect(pair.edges).toHaveLength(2)
  })
})

describe('segmentHitsBox', () => {
  const box = { left: 342, right: 494, top: 116, bottom: 163 }

  it('finds a diagonal crossing', () => {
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
  const ranked = {
    concepts: [
      { id: 'sovereignty transfer', term: 'sovereignty transfer', gloss: 'formal power transfer' },
      { id: 'surplus_drain', term: 'surplus drain', gloss: 'value leaving Africa' },
      { id: 'colonial_extraction', term: 'resource extraction', gloss: 'drain under colonial rule' },
      { id: 'external dependency', term: 'external dependency', gloss: 'sovereignty without control' },
      { id: 'post_dependence', term: 'post-transfer dependence', gloss: 'control after sovereignty' },
      { id: 'structural weakness', term: 'structural weakness', gloss: 'produced weakness' },
    ],
    relations: [
      { from: 'sovereignty transfer', to: 'external dependency', relation: 'transforms_into' },
      { from: 'surplus_drain', to: 'colonial_extraction', relation: 'expresses' },
      { from: 'external dependency', to: 'post_dependence', relation: 'expresses' },
      { from: 'colonial_extraction', to: 'structural weakness', relation: 'determines' },
      { from: 'post_dependence', to: 'structural weakness', relation: 'reproduces' },
    ],
  }

  it('never places a label inside a node', () => {
    const graph = buildGraph(ranked.concepts, ranked.relations)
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
    for (const edge of labelled) {
      expect(edge.data?.labelX, `edge "${edge.label}" has no label position`).toBeTypeOf('number')
      expect(edge.data?.labelY, `edge "${edge.label}" has no label position`).toBeTypeOf('number')
      expect(edge.type).toBe('labelled')
    }
  })
})

describe('edges never cross a node', () => {
  const tangled = [
    { id: 'a', term: 'regional merchant class', gloss: 'relay for dependence' },
    { id: 'b', term: 'state capital', gloss: 'lever against merchant capital' },
    { id: 'c', term: 'domestic trading class', gloss: 'vacillating reformist agent' },
    { id: 'd', term: 'dependent growth', gloss: 'the dependent outcome' },
    { id: 'e', term: 'transformed sovereignty', gloss: 'test of genuine independence' },
    { id: 'f', term: 'national-popular alliance', gloss: 'disciplining mechanism' },
    { id: 'g', term: 'Third World decolonisation', gloss: 'window for class realignment' },
  ]
  const tangledRelations = [
    { from: 'a', to: 'd', relation: 'reproduces' },
    { from: 'b', to: 'c', relation: 'determines' },
    { from: 'c', to: 'e', relation: 'mediates' },
    { from: 'f', to: 'c', relation: 'determines' },
    { from: 'g', to: 'c', relation: 'presupposes' },
    { from: 'g', to: 'e', relation: 'mediates' },
    { from: 'f', to: 'e', relation: 'determines' },
  ]

  it('is drawn by our own edge renderer, never a default bezier', () => {
    const graph = buildGraph(tangled, tangledRelations, { maxWidth: 640 })
    for (const edge of graph.edges) {
      expect(edge.type, edge.id).toBe('labelled')
    }
  })

  it('routes a crossing edge into a gutter outside every column', () => {
    const graph = buildGraph(tangled, tangledRelations, { maxWidth: 640 })
    const boxes = graph.nodes
      .filter((n) => n.type === 'plan')
      .map((n) => ({ left: n.position.x, right: n.position.x + n.width }))
    const routed = graph.edges.filter((e) => e.data?.gutterX !== undefined)
    expect(routed.length).toBeGreaterThan(0)
    for (const edge of routed) {
      const x = edge.data!.gutterX!
      for (const box of boxes) {
        expect(x < box.left || x > box.right, `gutter ${x} sits inside a box`).toBe(true)
      }
    }
  })

  it('leaves a straight drop alone when the columns allow one', () => {
    const graph = buildGraph(tangled, tangledRelations, { maxWidth: 640 })
    const straight = graph.edges.filter((e) => e.data?.gutterX === undefined)
    expect(straight.length).toBeGreaterThan(0)
  })

  it('does not stack two labels on the same point', () => {
    const graph = buildGraph(tangled, tangledRelations, { maxWidth: 640 })
    const placed = graph.edges
      .filter((e) => e.label !== '' && e.data?.labelX !== undefined)
      .map((e) => `${Math.round(e.data!.labelX!)}x${Math.round(e.data!.labelY!)}`)
    expect(new Set(placed).size).toBe(placed.length)
  })
})

describe('the seven-idea plan a reader photographed', () => {
  const ideas = [
    { id: 'nb', term: 'domestic trading class', gloss: 'contested local capitalist agent' },
    { id: 'imp', term: 'expansionism', gloss: 'external constraint on local capital' },
    { id: 'cb', term: 'regional merchant class', gloss: 'externally tied local capital' },
    { id: 'dd', term: 'dependent growth', gloss: 'growth without sovereignty' },
    { id: 'ait', term: 'transformed sovereignty', gloss: 'sovereignty project at stake' },
    { id: 'ca', term: 'broad alliance', gloss: 'coalition conditioning reliability' },
    { id: 'neo', term: 'external dependency', gloss: 'test of class reliability' },
    { id: 'ndr', term: 'national reform period', gloss: 'stage for class leadership' },
  ]
  const rels = [
    { from: 'imp', to: 'nb', relation: 'determines' },
    { from: 'nb', to: 'cb', relation: 'transforms_into' },
    { from: 'cb', to: 'dd', relation: 'reproduces' },
    { from: 'nb', to: 'neo', relation: 'reproduces' },
    { from: 'ndr', to: 'ca', relation: 'presupposes' },
    { from: 'ndr', to: 'ait', relation: 'transforms_into' },
  ]

  it('draws every relation, so no idea is left orphaned', () => {
    const graph = buildGraph(ideas, rels, { maxWidth: 640 })
    expect(graph.edges).toHaveLength(rels.length)
    const touched = new Set<string>()
    for (const edge of graph.edges) {
      touched.add(edge.source)
      touched.add(edge.target)
    }
    for (const idea of ideas) {
      expect(touched.has(idea.id), `${idea.id} is orphaned`).toBe(true)
    }
  })

  it('keeps most edges vertical rather than routing them across the figure', () => {
    const graph = buildGraph(ideas, rels, { maxWidth: 640 })
    const routed = graph.edges.filter((e) => e.data?.gutterX !== undefined)
    expect(routed.length).toBeLessThanOrEqual(2)
  })
})
