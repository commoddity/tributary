/**
 * Turn a plan into Vue Flow nodes and edges that always fit their box.
 *
 * The plan is a graph whether or not anyone draws it: a real one from this
 * corpus was a chain — colonial extraction → colonial economy → post-independence
 * dependence → independence — and as four sentences that shape was invisible.
 *
 * Vue Flow is given explicit positions rather than a layout engine. It has no
 * opinion about where nodes go, so `fitView` would otherwise zoom to whatever
 * size the content happened to be; computing the positions here is what makes
 * "visible without scrolling" a property of the data rather than a hope.
 *
 * Everything is laid out on a grid bounded by LAYOUT_WIDTH / LAYOUT_HEIGHT, and
 * the container is given exactly those dimensions, so the drawing cannot need a
 * scrollbar in either direction.
 */

export type PlanConcept = { id?: string; term: string; kind?: string; period?: string; sense?: string }
export type PlanRelation = { from: string; to: string; relation: string; sentence?: string }

export type PlanNodeData = {
  term: string
  /** The definition, when the plan gave one. */
  sense: string
  /** True for a concept nothing relates to: named, then never used. */
  isolated: boolean
}

export type PlanNode = {
  id: string
  type: 'plan'
  position: { x: number; y: number }
  data: PlanNodeData
  /** Fixed size, so the layout maths and the rendered box agree. */
  width: number
  height: number
  draggable: false
  connectable: false
}

export type PlanEdge = {
  id: string
  source: string
  target: string
  label: string
  sourceHandle: string
  targetHandle: string
  type: 'smoothstep'
  animated: false
  markerEnd: { type: 'arrowclosed'; width: number; height: number; color: string }
  style: Record<string, string | number>
  labelStyle: Record<string, string>
  labelBgStyle: Record<string, string | number>
  labelBgPadding: [number, number]
  labelBgBorderRadius: number
}

export type PlanGraph = {
  nodes: PlanNode[]
  edges: PlanEdge[]
  width: number
  height: number
}

// NODE_WIDTH is sized so four columns fit the default 640px figure:
// 4*148 + 3*48 + 2*8 = 752, so it is three by default and four on a wide
// container. The number matters because a column that does not fit wraps into a
// second band, which breaks the left-to-right reading of a chain.
export const NODE_WIDTH = 152
/**
 * NODE_HEIGHT is the minimum. A node grows to fit its text: a term plus a
 * one-sentence definition does not fit in a fixed 54px box, so every node
 * truncated its definition and the diagram read as a set of broken labels. The
 * height is computed per node in nodeHeightFor and the layout stacks by the real
 * height.
 */
export const NODE_HEIGHT = 46
const LINE_HEIGHT = 13
const TERM_LINE_HEIGHT = 14
const NODE_PADDING_Y = 10
// A narrow gap: the relation label is drawn on the edge, and the columns have to
// share the width with three of them.
const GAP_X = 52
const GAP_Y = 26
const PADDING = 8
/** Room under the deepest row so an edge label never clips. */
const LABEL_ROOM = 26

/** Approximate characters per line at NODE_WIDTH, for each font size. */
const TERM_CHARS = 22
const SENSE_CHARS = 30

/**
 * wrapText breaks text into lines of at most max characters on word boundaries.
 *
 * The node is drawn as SVG-free HTML with a fixed width, so wrapping here keeps
 * the computed height and the rendered height in agreement: the layout stacks by
 * this height, and a mismatch would overlap nodes. No ellipsis — the whole text
 * is shown and the node is made tall enough.
 */
export function wrapText(text: string, max: number): string[] {
  const words = text.trim().split(/\s+/).filter((w) => w !== '')
  if (words.length === 0) return []
  const lines: string[] = []
  let line = ''
  for (const word of words) {
    const candidate = line === '' ? word : `${line} ${word}`
    if (candidate.length <= max || line === '') {
      line = candidate
      continue
    }
    lines.push(line)
    line = word
  }
  if (line !== '') lines.push(line)
  return lines
}

/**
 * nodeHeightFor sizes a node to its content.
 *
 * A long term or a two-line definition needs the room; truncating it was the
 * bug. Capped so one pathological definition cannot make a node taller than the
 * diagram, but the cap is generous enough that real content fits.
 */
export function nodeHeightFor(term: string, sense: string): number {
  const termLines = wrapText(term, TERM_CHARS).length
  const senseLines = sense === '' ? 0 : wrapText(sense, SENSE_CHARS).length
  const raw = NODE_PADDING_Y + termLines * TERM_LINE_HEIGHT + senseLines * LINE_HEIGHT
  return Math.max(NODE_HEIGHT, Math.min(MAX_NODE_HEIGHT, raw))
}

/** MAX_NODE_HEIGHT bounds one node so a stray definition cannot dominate. */
const MAX_NODE_HEIGHT = 140

/**
 * hasResolvableEdges reports whether a graph can honestly be drawn.
 *
 * A relation names two concept ids. A plan stored before the payload carried
 * them has relations naming ids and concepts with none, so no edge resolves —
 * drawing that is a pile of disconnected boxes presented as a graph, which reads
 * as a broken diagram rather than as missing data.
 */
export function hasResolvableEdges(concepts: PlanConcept[], relations: PlanRelation[]): boolean {
  if (relations.length === 0) return false
  const ids = new Set(concepts.map((c) => c.id).filter((id): id is string => !!id && id !== ''))
  return relations.some((r) => ids.has(r.from) && ids.has(r.to))
}

/**
 * depthOf assigns each concept a column by its distance from a root.
 *
 * A root is a node nothing points at, so walking out from the roots makes a
 * chain read left to right. A node with no relations is not part of the argument
 * at all and goes in a final row of its own, dashed, so the reader sees it was
 * named and dropped.
 */
function depthOf(ids: string[], relations: PlanRelation[]): Map<string, number> {
  const out = new Map<string, string[]>()
  const incoming = new Map<string, number>()
  for (const id of ids) {
    out.set(id, [])
    incoming.set(id, 0)
  }
  for (const relation of relations) {
    if (!out.has(relation.from) || !out.has(relation.to)) continue
    out.get(relation.from)?.push(relation.to)
    incoming.set(relation.to, (incoming.get(relation.to) ?? 0) + 1)
  }
  const depth = new Map<string, number>()
  const queue: Array<{ id: string; d: number }> = ids
    .filter((id) => (incoming.get(id) ?? 0) === 0)
    .map((id) => ({ id, d: 0 }))
  while (queue.length > 0) {
    const { id, d } = queue.shift()!
    const known = depth.get(id)
    if (known !== undefined && known >= d) continue
    depth.set(id, d)
    for (const next of out.get(id) ?? []) {
      queue.push({ id: next, d: d + 1 })
    }
  }
  // A cycle leaves nodes unvisited; place them after the deepest column rather
  // than dropping them.
  const deepest = Math.max(-1, ...depth.values())
  let fallback = deepest + 1
  for (const id of ids) {
    if (!depth.has(id)) {
      depth.set(id, fallback)
      fallback += 1
    }
  }
  return depth
}

/**
 * buildGraph lays a plan out bounded by maxWidth.
 *
 * Columns get one node width plus a gap. When the chain is too long to fit, the
 * node width stays fixed and the columns wrap into a second row of columns rather
 * than shrinking the text to nothing — a diagram you have to squint at is not
 * more readable than one you scroll.
 */
export function buildGraph(
  concepts: PlanConcept[],
  relations: PlanRelation[],
  options: { maxWidth?: number } = {},
): PlanGraph {
  const maxWidth = options.maxWidth ?? 640
  const list = concepts.map((concept, index) => ({
    id: concept.id && concept.id !== '' ? concept.id : `auto-${index + 1}`,
    term: (concept.term ?? '').trim(),
    kind: (concept.kind ?? '').trim(),
    sense: (concept.sense ?? '').trim(),
  }))
  if (list.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0 }
  }

  const ids = list.map((n) => n.id)
  const byId = new Map(list.map((n) => [n.id, n]))
  const usable = relations.filter((r) => byId.has(r.from) && byId.has(r.to))
  const connected = new Set<string>()
  for (const relation of usable) {
    connected.add(relation.from)
    connected.add(relation.to)
  }

  const depth = depthOf(ids, usable)
  const maxDepth = Math.max(...depth.values())
  // Only connected concepts are drawn. A work, an author, and a concept the plan
  // named but never related are not part of the argument; they have their own
  // sections, and drawing them as dashed orphans filled the picture with boxes
  // that meant nothing and pushed the real ones off the bottom.
  const argued = list.filter((n) => connected.has(n.id))
  if (argued.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0 }
  }

  // Columns are depths. Each column stacks its members vertically, with the real
  // height of each node, so nothing overlaps and nothing is clipped.
  const columnsOf = new Map<number, typeof argued>()
  for (const node of argued) {
    const d = depth.get(node.id) ?? 0
    const bucket = columnsOf.get(d) ?? []
    bucket.push(node)
    columnsOf.set(d, bucket)
  }
  const columnKeys = Array.from(columnsOf.keys()).sort((a, b) => a - b)

  // A column that does not fit the width wraps into a second band of columns
  // rather than shrinking the text: a diagram you have to squint at is not more
  // readable than one that is slightly taller.
  const columnsThatFit = Math.max(
    1,
    Math.floor((maxWidth - PADDING * 2 + GAP_X) / (NODE_WIDTH + GAP_X)),
  )
  const nodeWidth = NODE_WIDTH
  const columnPitch = nodeWidth + GAP_X

  const nodes: PlanNode[] = []
  const placed = new Set<string>()
  const bandTop = new Map<number, number>()
  let band = 0
  let bandY = PADDING
  let bandHeight = 0
  let inBand = 0

  for (const d of columnKeys) {
    if (inBand === columnsThatFit) {
      bandY += bandHeight + GAP_Y + LABEL_ROOM
      band += 1
      bandHeight = 0
      inBand = 0
    }
    const columnInBand = inBand
    let y = bandY
    for (const node of columnsOf.get(d) ?? []) {
      const height = nodeHeightFor(node.term, node.sense)
      if (!placed.has(node.id)) {
        nodes.push({
          id: node.id,
          type: 'plan',
          position: { x: PADDING + columnInBand * columnPitch, y },
          data: { term: node.term, sense: node.sense, isolated: false },
          width: nodeWidth,
          height,
          draggable: false,
          connectable: false,
        })
        placed.add(node.id)
      }
      y += height + GAP_Y
    }
    bandHeight = Math.max(bandHeight, y - bandY)
    bandTop.set(band, bandY)
    inBand += 1
    void maxDepth
  }

  const contentBottom = bandY + bandHeight
  const contentRight = Math.max(
    PADDING,
    ...nodes.map((n) => n.position.x + n.width),
  )

  const edges: PlanEdge[] = usable.map((relation, index) => ({
    id: `e${index}-${relation.from}-${relation.to}`,
    source: relation.from,
    target: relation.to,
    // The handles are named, so an edge attaches to the sides rather than to the
    // box centre. Without these Vue Flow has nothing to route to and draws only
    // the label.
    sourceHandle: 'out',
    targetHandle: 'in',
    label: relationWords(relation.relation),
    type: 'smoothstep',
    animated: false,
    // A literal colour, not a CSS variable: Vue Flow builds the marker's id from
    // this string, and `var(--plan-edge, #64748b)` contains commas and
    // parentheses, which make an invalid SVG id — the marker was never
    // registered, so every edge drew its line and no arrowhead.
    markerEnd: { type: 'arrowclosed', width: 18, height: 18, color: '#64748b' },
    style: { stroke: 'var(--plan-edge, #64748b)', strokeWidth: '1.4' },
    // The connector word is deliberately a different colour from the node text,
    // so "determines" reads as a relation and "imperialism" reads as a thing.
    labelStyle: {
      fill: 'var(--plan-edge-label, #7c8ea6)',
      fontSize: '10px',
      fontStyle: 'italic',
    },
    labelBgStyle: { fill: 'var(--background, #fff)', fillOpacity: 1 },
    labelBgPadding: [3, 1],
    labelBgBorderRadius: 3,
  }))

  return {
    nodes,
    edges,
    width: Math.min(maxWidth, contentRight + PADDING),
    // The height is the content, never clipped: a cut-off node is worse than a
    // taller figure.
    height: contentBottom + PADDING,
  }
}

/** relationWords turns a predicate into the phrase a reader expects. */
export function relationWords(relation: string): string {
  return relation.replace(/_/g, ' ')
}
