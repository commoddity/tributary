import {
  estimateNodeSize,
  estimatedLabelWidth,
  layoutDiagram,
  wrapLines,
  type DiagramDirection,
  type DiagramEdgeInput,
  type DiagramLayout,
  type DiagramNodeInput,
} from './diagram-layout'

export type PlanConcept = {
  id?: string
  term: string
  kind?: string
  period?: string
  sense?: string
  /** A few words for the node, when the plan gave one apart from `sense`. */
  gloss?: string
}
export type PlanRelation = {
  from: string
  to: string
  relation: string
  sentence?: string
  /** One sentence on what the relation means, shown under its bullet. */
  why?: string
}

export type PlanNodeData = {
  term: string
  /** The short line under the term, sized to fit the box. */
  gloss: string
  /** The full definition for the hover tooltip. */
  sense: string
}

export type PlanDiagramNode = {
  id: string
  x: number
  y: number
  width: number
  height: number
  data: PlanNodeData
}

export type PlanDiagramEdge = {
  id: string
  source: string
  target: string
  label: string
  relation: string
  why: string
  points: Array<{ x: number; y: number }>
  labelRect: { x: number; y: number; width: number; height: number } | null
}

export type PlanDiagram = {
  nodes: PlanDiagramNode[]
  edges: PlanDiagramEdge[]
  width: number
  height: number
  direction: DiagramDirection
}

export function wrapText(text: string, max: number): string[] {
  return wrapLines(text, max)
}

export function hasResolvableEdges(concepts: PlanConcept[], relations: PlanRelation[]): boolean {
  if (relations.length === 0) return false
  const ids = new Set(concepts.map((c) => c.id).filter((id): id is string => !!id && id !== ''))
  return relations.some((r) => ids.has(r.from) && ids.has(r.to))
}

export type PlanLayoutOptions = {
  maxWidth?: number
  measureNode?: (term: string, gloss: string) => { width: number; height: number }
  measureLabel?: (label: string) => { width: number; height: number }
  layout?: typeof layoutDiagram
}

const TOP_DOWN_WIDTH_MARGIN = 1.5

type PreparedConcept = {
  id: string
  term: string
  gloss: string
  sense: string
}

function prepareConcepts(concepts: PlanConcept[]): PreparedConcept[] {
  const seen = new Set<string>()
  return concepts.map((concept, index) => {
    let id = concept.id && concept.id !== '' ? concept.id : `auto-${index + 1}`
    if (seen.has(id)) {
      let suffix = 2
      while (seen.has(`${id}-${suffix}`)) {
        suffix++
      }
      id = `${id}-${suffix}`
    }
    seen.add(id)
    return {
      id,
      term: (concept.term ?? '').trim(),
      gloss: (concept.gloss ?? '').trim() || (concept.sense ?? '').trim(),
      sense: (concept.sense ?? '').trim(),
    }
  })
}

export async function buildPlanDiagram(
  concepts: PlanConcept[],
  relations: PlanRelation[],
  options: PlanLayoutOptions = {},
): Promise<PlanDiagram> {
  const maxWidth = options.maxWidth ?? 640
  const prepared = prepareConcepts(concepts)
  if (prepared.length === 0 || relations.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0, direction: 'DOWN' }
  }
  const byId = new Map(prepared.map((c) => [c.id, c]))
  const usable = relations.filter((r) => byId.has(r.from) && byId.has(r.to))
  const connected = new Set<string>()
  for (const relation of usable) {
    connected.add(relation.from)
    connected.add(relation.to)
  }
  const argued = prepared.filter((c) => connected.has(c.id))
  if (argued.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0, direction: 'DOWN' }
  }

  const measureNode = options.measureNode ?? ((term, gloss) => estimateNodeSize(term, gloss))
  const measureLabel = options.measureLabel ?? ((label) => ({ width: estimatedLabelWidth(label), height: 14 }))
  const layout = options.layout ?? layoutDiagram

  const inputNodes = argued.map((concept) => {
    const size = measureNode(concept.term, concept.gloss)
    return { id: concept.id, width: size.width, height: size.height }
  })
  const inputEdges = usable.map((relation, index) => {
    const label = relationWords(relation.relation)
    const size = label === '' ? undefined : measureLabel(label)
    return {
      id: `e${index}`,
      source: relation.from,
      target: relation.to,
      label,
      labelWidth: size?.width,
      labelHeight: size?.height,
    }
  })

  let direction: DiagramDirection = 'DOWN'
  let result = await layout({ nodes: inputNodes, edges: inputEdges, direction: 'DOWN' })
  if (result.width > maxWidth * TOP_DOWN_WIDTH_MARGIN) {
    const sideways = await layout({ nodes: inputNodes, edges: inputEdges, direction: 'RIGHT' })
    if (sideways.width < result.width) {
      direction = 'RIGHT'
      result = sideways
    }
  }

  const nodeById = new Map(result.nodes.map((n) => [n.id, n]))
  const nodes: PlanDiagramNode[] = argued.map((concept) => {
    const placed = nodeById.get(concept.id)!
    return {
      id: concept.id,
      x: placed.x,
      y: placed.y,
      width: placed.width,
      height: placed.height,
      data: { term: concept.term, gloss: concept.gloss, sense: concept.sense },
    }
  })
  const edges: PlanDiagramEdge[] = result.edges.map((edge, index) => {
    const relation = usable[index]!
    return {
      id: edge.id,
      source: edge.source,
      target: edge.target,
      label: edge.label,
      relation: relation.relation,
      why: (relation.why ?? '').trim(),
      points: edge.points,
      labelRect: edge.labelRect,
    }
  })
  return {
    nodes,
    edges,
    width: result.width,
    height: result.height,
    direction,
  }
}

/** relationWords turns a predicate into the phrase a reader expects. */
export function relationWords(relation: string): string {
  return relation.replace(/_/g, ' ')
}

export function segmentHitsBox(
  x1: number,
  y1: number,
  x2: number,
  y2: number,
  box: { left: number; right: number; top: number; bottom: number },
): boolean {
  const [lo, hi] = x1 <= x2 ? [x1, x2] : [x2, x1]
  const left = Math.max(lo, box.left)
  const right = Math.min(hi, box.right)
  if (left > right) {
    return false
  }
  if (x1 === x2) {
    const [top, bottom] = y1 <= y2 ? [y1, y2] : [y2, y1]
    return top <= box.bottom && bottom >= box.top
  }
  const at = (x: number) => y1 + ((y2 - y1) * (x - x1)) / (x2 - x1)
  const yLeft = at(left)
  const yRight = at(right)
  const [top, bottom] = yLeft <= yRight ? [yLeft, yRight] : [yRight, yLeft]
  return top <= box.bottom && bottom >= box.top
}

export type { DiagramLayout }

export type PlanDiagramInputs = {
  nodes: Array<DiagramNodeInput & { title: string; gloss: string; detail: string }>
  edges: Array<Omit<DiagramEdgeInput, 'label'> & { label: string; detail: string }>
}

export function toPlanDiagramInputs(concepts: PlanConcept[], relations: PlanRelation[]): PlanDiagramInputs {
  const prepared = prepareConcepts(concepts)
  const byId = new Map(prepared.map((c) => [c.id, c]))
  const usable = relations.filter((r) => byId.has(r.from) && byId.has(r.to))
  const connected = new Set<string>()
  for (const relation of usable) {
    connected.add(relation.from)
    connected.add(relation.to)
  }
  const argued = prepared.filter((c) => connected.has(c.id))
  const nodes = argued.map((concept) => {
    const size = estimateNodeSize(concept.term, concept.gloss)
    return {
      id: concept.id,
      width: size.width,
      height: size.height,
      title: concept.term,
      gloss: concept.gloss,
      detail: concept.sense,
    }
  })
  const edges = usable.map((relation, index) => ({
    id: `e${index}`,
    source: relation.from,
    target: relation.to,
    label: relationWords(relation.relation),
    detail: (relation.why ?? '').trim(),
  }))
  return { nodes, edges }
}
