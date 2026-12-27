// @vitest-environment node

import { describe, expect, it } from 'vitest'

import { buildPlanDiagram, type PlanConcept, type PlanRelation } from '@/lib/plan-graph'

const concepts: PlanConcept[] = [
  { id: 'c1', term: 'resource extraction', kind: 'concept' },
  { id: 'c2', term: 'export economy', kind: 'concept' },
  { id: 'c3', term: 'post-transfer dependence', kind: 'concept' },
]
const relations: PlanRelation[] = [
  { from: 'c1', to: 'c2', relation: 'transforms_into' },
  { from: 'c2', to: 'c3', relation: 'reproduces' },
]

function boxesOf(nodes: Array<{ x: number; y: number; width: number; height: number }>) {
  return nodes.map((n) => ({ left: n.x, right: n.x + n.width, top: n.y, bottom: n.y + n.height }))
}

function segmentHitsBox(
  a: { x: number; y: number },
  b: { x: number; y: number },
  box: { left: number; right: number; top: number; bottom: number },
): boolean {
  const left = Math.max(Math.min(a.x, b.x), box.left)
  const right = Math.min(Math.max(a.x, b.x), box.right)
  if (left > right) return false
  if (a.x === b.x) {
    const top = Math.min(a.y, b.y)
    const bottom = Math.max(a.y, b.y)
    return top <= box.bottom && bottom >= box.top
  }
  const at = (x: number) => a.y + ((b.y - a.y) * (x - a.x)) / (b.x - a.x)
  const y1 = at(left)
  const y2 = at(right)
  const top = Math.min(y1, y2)
  const bottom = Math.max(y1, y2)
  return top <= box.bottom && bottom >= box.top
}

function rectsOverlap(
  a: { left: number; right: number; top: number; bottom: number },
  b: { left: number; right: number; top: number; bottom: number },
): boolean {
  return a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top
}

function assertCleanGeometry(diagram: Awaited<ReturnType<typeof buildPlanDiagram>>) {
  const boxes = boxesOf(diagram.nodes)
  for (let i = 0; i < boxes.length; i++) {
    for (let j = i + 1; j < boxes.length; j++) {
      expect(rectsOverlap(boxes[i]!, boxes[j]!), `nodes ${i} and ${j} overlap`).toBe(false)
    }
  }
  for (const edge of diagram.edges) {
    for (let i = 0; i < diagram.nodes.length; i++) {
      const node = diagram.nodes[i]!
      if (node.id === edge.source || node.id === edge.target) continue
      for (let p = 0; p + 1 < edge.points.length; p++) {
        expect(segmentHitsBox(edge.points[p]!, edge.points[p + 1]!, boxes[i]!), `edge ${edge.id} crosses node ${node.id}`).toBe(false)
      }
    }
  }
  const labels = diagram.edges
    .filter((e) => e.label !== '' && e.labelRect)
    .map((e) => ({
      left: e.labelRect!.x,
      right: e.labelRect!.x + e.labelRect!.width,
      top: e.labelRect!.y,
      bottom: e.labelRect!.y + e.labelRect!.height,
      id: e.id,
    }))
  for (const label of labels) {
    for (const box of boxes) {
      expect(rectsOverlap(label, box), `label ${label.id} overlaps a node`).toBe(false)
    }
  }
  for (let i = 0; i < labels.length; i++) {
    for (let j = i + 1; j < labels.length; j++) {
      expect(rectsOverlap(labels[i]!, labels[j]!), `labels ${labels[i]!.id} and ${labels[j]!.id} overlap`).toBe(false)
    }
  }
}

describe('buildPlanDiagram', () => {
  it('gives a chain one rank per step, reading downwards', async () => {
    const diagram = await buildPlanDiagram(concepts, relations)
    const [a, b, c] = ['c1', 'c2', 'c3'].map((id) => diagram.nodes.find((n) => n.id === id)!)
    expect(a!.y).toBeLessThan(b!.y)
    expect(b!.y).toBeLessThan(c!.y)
    expect(diagram.edges).toHaveLength(2)
    expect(diagram.edges.map((e) => e.label)).toEqual(['transforms into', 'reproduces'])
    assertCleanGeometry(diagram)
  })

  it('keeps every node and edge label clear of each other', async () => {
    const diagram = await buildPlanDiagram(concepts, relations)
    assertCleanGeometry(diagram)
  })

  it('draws only concepts that a relation connects', async () => {
    const diagram = await buildPlanDiagram([...concepts, { id: 'c4', term: 'A. Writer' }], relations)
    expect(diagram.nodes.map((n) => n.id).sort()).toEqual(['c1', 'c2', 'c3'])
  })

  it('draws nothing when no relation resolves', async () => {
    const diagram = await buildPlanDiagram(concepts.map(({ term, kind }) => ({ term, kind })), relations)
    expect(diagram.nodes).toHaveLength(0)
    expect(diagram.edges).toHaveLength(0)
  })

  it('grows a node to fit its gloss instead of clipping it', async () => {
    const short = await buildPlanDiagram(
      [{ id: 'a', term: 'market economy', sense: 'an economic system' }, { id: 'b', term: 'expansionism', sense: 'expansion' }],
      [{ from: 'a', to: 'b', relation: 'expresses' }],
    )
    const long = await buildPlanDiagram(
      [
        { id: 'a', term: 'market economy', sense: 'an economic system whose expansion produces dependency elsewhere and reorganises it' },
        { id: 'b', term: 'expansionism', sense: 'expansion' },
      ],
      [{ from: 'a', to: 'b', relation: 'expresses' }],
    )
    expect(long.nodes.find((n) => n.id === 'a')!.height).toBeGreaterThan(short.nodes.find((n) => n.id === 'a')!.height)
  })

  it('prefers the gloss to the sense for the node text', async () => {
    const diagram = await buildPlanDiagram(
      [
        { id: 'a', term: 'resource extraction', sense: 'a long definition that would not fit a box', gloss: 'draining surplus' },
        { id: 'b', term: 'structural weakness', sense: 'x' },
      ],
      [{ from: 'a', to: 'b', relation: 'reproduces' }],
    )
    expect(diagram.nodes.find((n) => n.id === 'a')!.data.gloss).toBe('draining surplus')
    expect(diagram.nodes.find((n) => n.id === 'a')!.data.sense).toBe('a long definition that would not fit a box')
  })

  it('keeps parallel relations as separate arrows with their own labels', async () => {
    const doubled = [...relations, { from: 'c1', to: 'c2', relation: 'presupposes' }]
    const diagram = await buildPlanDiagram(concepts, doubled)
    expect(diagram.edges).toHaveLength(3)
    expect(diagram.edges.map((e) => e.label).sort()).toEqual(['presupposes', 'reproduces', 'transforms into'])
    assertCleanGeometry(diagram)
  })

  it('switches to left-right when top-down is far too wide and left-right is shorter', async () => {
    const wide: PlanConcept[] = [
      { id: 'root', term: 'market economy' },
      ...Array.from({ length: 8 }, (_, i) => ({ id: `leaf-${i}`, term: `branch ${i}` })),
    ]
    const fan: PlanRelation[] = wide.slice(1).map((leaf) => ({
      from: 'root',
      to: leaf.id!,
      relation: 'determines',
    }))
    const diagram = await buildPlanDiagram(wide, fan, { maxWidth: 420 })
    expect(diagram.direction).toBe('RIGHT')
    assertCleanGeometry(diagram)
  })

  it('keeps top-down for a narrow plan', async () => {
    const diagram = await buildPlanDiagram(concepts, relations, { maxWidth: 640 })
    expect(diagram.direction).toBe('DOWN')
  })
})

describe('plan geometry on hard fixtures', () => {
  it('routes a cyclic plan with clean geometry', async () => {
    const cyclic: PlanConcept[] = [
      { id: 'mass_party_authoritarianism', term: 'mass-party authoritarian rule', gloss: 'party dominance' },
      { id: 'security_apparatus_authoritarianism', term: 'security-apparatus authoritarian rule', gloss: 'security rule' },
      { id: 'coercive_repression', term: 'coercive repression', gloss: 'state coercion' },
    ]
    const cyclicRelations: PlanRelation[] = [
      { from: 'mass_party_authoritarianism', to: 'security_apparatus_authoritarianism', relation: 'contradicts' },
      { from: 'security_apparatus_authoritarianism', to: 'coercive_repression', relation: 'presupposes' },
      { from: 'coercive_repression', to: 'security_apparatus_authoritarianism', relation: 'reproduces' },
    ]
    const diagram = await buildPlanDiagram(cyclic, cyclicRelations)
    expect(diagram.edges).toHaveLength(3)
    assertCleanGeometry(diagram)
  })

  it('draws a self-loop without overlapping boxes', async () => {
    const loop: PlanConcept[] = [
      { id: 'a', term: 'feedback loop', gloss: 'self reinforcing' },
      { id: 'b', term: 'instability', gloss: 'result' },
    ]
    const diagram = await buildPlanDiagram(loop, [
      { from: 'a', to: 'b', relation: 'produces' },
      { from: 'a', to: 'a', relation: 'reinforces' },
    ])
    expect(diagram.edges).toHaveLength(2)
    assertCleanGeometry(diagram)
  })

  it('lays out the seven-idea plan with every relation and clean geometry', async () => {
    const ideas: PlanConcept[] = [
      { id: 'nb', term: 'domestic trading class', gloss: 'contested local capitalist agent' },
      { id: 'imp', term: 'expansionism', gloss: 'external constraint on local capital' },
      { id: 'cb', term: 'regional merchant class', gloss: 'externally tied local capital' },
      { id: 'dd', term: 'dependent growth', gloss: 'growth without sovereignty' },
      { id: 'ait', term: 'transformed sovereignty', gloss: 'sovereignty project at stake' },
      { id: 'ca', term: 'broad alliance', gloss: 'coalition conditioning reliability' },
      { id: 'neo', term: 'external dependency', gloss: 'test of class reliability' },
      { id: 'ndr', term: 'national reform period', gloss: 'stage for class leadership' },
    ]
    const rels: PlanRelation[] = [
      { from: 'imp', to: 'nb', relation: 'determines' },
      { from: 'nb', to: 'cb', relation: 'transforms_into' },
      { from: 'cb', to: 'dd', relation: 'reproduces' },
      { from: 'nb', to: 'neo', relation: 'reproduces' },
      { from: 'ndr', to: 'ca', relation: 'presupposes' },
      { from: 'ndr', to: 'ait', relation: 'transforms_into' },
    ]
    const diagram = await buildPlanDiagram(ideas, rels, { maxWidth: 640 })
    expect(diagram.edges).toHaveLength(rels.length)
    const touched = new Set<string>()
    for (const edge of diagram.edges) {
      touched.add(edge.source)
      touched.add(edge.target)
    }
    for (const idea of ideas) {
      expect(touched.has(idea.id!), `${idea.id} is orphaned`).toBe(true)
    }
    assertCleanGeometry(diagram)
  })

  it('keeps labels disjoint on the tangled seven-node fixture', async () => {
    const tangled: PlanConcept[] = [
      { id: 'a', term: 'regional merchant class', gloss: 'relay for dependence' },
      { id: 'b', term: 'state capital', gloss: 'lever against merchant capital' },
      { id: 'c', term: 'domestic trading class', gloss: 'vacillating reformist agent' },
      { id: 'd', term: 'dependent growth', gloss: 'the dependent outcome' },
      { id: 'e', term: 'transformed sovereignty', gloss: 'test of genuine independence' },
      { id: 'f', term: 'national-popular alliance', gloss: 'disciplining mechanism' },
      { id: 'g', term: 'Third World decolonisation', gloss: 'window for class realignment' },
    ]
    const tangledRelations: PlanRelation[] = [
      { from: 'a', to: 'd', relation: 'reproduces' },
      { from: 'b', to: 'c', relation: 'determines' },
      { from: 'c', to: 'e', relation: 'mediates' },
      { from: 'f', to: 'c', relation: 'determines' },
      { from: 'g', to: 'c', relation: 'presupposes' },
      { from: 'g', to: 'e', relation: 'mediates' },
      { from: 'f', to: 'e', relation: 'determines' },
    ]
    const diagram = await buildPlanDiagram(tangled, tangledRelations, { maxWidth: 640 })
    assertCleanGeometry(diagram)
  })
})

describe('toPlanDiagramInputs', () => {
  it('gives every node a unique id, even when the plan repeats one', async () => {
    const { toPlanDiagramInputs } = await import('@/lib/plan-graph')
    const inputs = toPlanDiagramInputs(
      [
        { id: 'c1', term: 'extractivism', kind: 'concept' },
        { id: 'c1', term: 'extractivism', kind: 'concept' },
        { id: 'c3', term: 'sovereignty costs', kind: 'concept' },
      ],
      [
        { from: 'c1', to: 'c3', relation: 'causes' },
        { from: 'c1', to: 'c1', relation: 'expresses' },
      ],
    )
    const ids = inputs.nodes.map((node) => node.id)
    expect(new Set(ids).size).toBe(ids.length)
  })

  it('keeps every relation pointing at a node that exists', async () => {
    const { toPlanDiagramInputs } = await import('@/lib/plan-graph')
    const inputs = toPlanDiagramInputs(
      [
        { id: 'c1', term: 'extractivism', kind: 'concept' },
        { id: 'c1', term: 'extractivism', kind: 'concept' },
      ],
      [{ from: 'c1', to: 'c1', relation: 'expresses' }],
    )
    const ids = new Set(inputs.nodes.map((node) => node.id))
    for (const edge of inputs.edges) {
      expect(ids.has(edge.source)).toBe(true)
      expect(ids.has(edge.target)).toBe(true)
    }
  })
})
