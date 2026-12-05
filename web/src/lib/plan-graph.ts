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

export const NODE_WIDTH = 150
export const NODE_HEIGHT = 54
const GAP_X = 74
const GAP_Y = 30
const PADDING = 8
/** Room under the deepest row so an edge label never clips. */
const LABEL_ROOM = 26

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
  options: { maxWidth?: number; maxHeight?: number } = {},
): PlanGraph {
  const maxWidth = options.maxWidth ?? 640
  const maxHeight = options.maxHeight ?? 420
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
  const isolated = list.filter((n) => !connected.has(n.id))
  const argued = list.filter((n) => connected.has(n.id))

  // How many columns fit across the widest a node is allowed to be.
  const columnsThatFit = Math.max(1, Math.floor((maxWidth - PADDING * 2 + GAP_X) / (NODE_WIDTH + GAP_X)))
  // The chain's own length is what matters: if it fits, keep one row so the
  // left-to-right reading is never broken.
  const chainColumns = maxDepth + 1
  const columnsPerRow = Math.min(columnsThatFit, Math.max(chainColumns, 1))

  const rows = new Map<number, string[]>()
  for (const node of argued) {
    const d = depth.get(node.id) ?? 0
    const row = Math.floor(d / columnsPerRow)
    const bucket = rows.get(row) ?? []
    bucket.push(node.id)
    rows.set(row, bucket)
  }

  // Position each node by its depth, stacking nodes that share a depth.
  //
  // Depth alone does not give a position: two roots are both depth 0, and giving
  // them the same x and y drew them on top of each other. Each column therefore
  // tracks how many boxes it already holds.
  const columnCount = new Map<number, number>()
  const nodes: PlanNode[] = []
  let y = PADDING
  const rowKeys = Array.from(rows.keys()).sort((a, b) => a - b)
  for (const row of rowKeys) {
    const members = rows.get(row) ?? []
    // Within a row, order by depth so a chain still reads left to right.
    members.sort((a, b) => (depth.get(a) ?? 0) - (depth.get(b) ?? 0))
    let stack = 0
    let lastDepth = -1
    for (const id of members) {
      const node = byId.get(id)
      if (!node) continue
      const d = depth.get(id) ?? 0
      const column = d % columnsPerRow
      // A second node at the same depth goes below the first, not on top of it.
      if (d === lastDepth) {
        stack += 1
      } else {
        stack = 0
        lastDepth = d
      }
      columnCount.set(column, (columnCount.get(column) ?? 0) + 1)
      nodes.push({
        id,
        type: 'plan',
        position: {
          x: PADDING + column * (NODE_WIDTH + GAP_X),
          y: y + stack * (NODE_HEIGHT + GAP_Y),
        },
        data: { term: node.term, sense: node.sense, isolated: false },
        width: NODE_WIDTH,
        height: NODE_HEIGHT,
        draggable: false,
        connectable: false,
      })
    }
    const tallest = Math.max(1, ...Array.from(columnCount.values()))
    void tallest
    // The row is as tall as its fullest column, so the next row never overlaps.
    const perColumn = new Map<number, number>()
    for (const id of members) {
      const d = depth.get(id) ?? 0
      const column = d % columnsPerRow
      perColumn.set(column, (perColumn.get(column) ?? 0) + 1)
    }
    const deepest = Math.max(1, ...Array.from(perColumn.values()))
    y += deepest * (NODE_HEIGHT + GAP_Y) + LABEL_ROOM
  }

  // The isolated concepts go in one dashed row below, so they read as "named
  // but unused" rather than as a second argument.
  if (isolated.length > 0) {
    const perRow = Math.max(1, Math.floor((maxWidth - PADDING * 2 + GAP_X) / (NODE_WIDTH + GAP_X)))
    isolated.forEach((node, index) => {
      const column = index % perRow
      const row = Math.floor(index / perRow)
      nodes.push({
        id: node.id,
        type: 'plan',
        position: {
          x: PADDING + column * (NODE_WIDTH + GAP_X),
          y: y + row * (NODE_HEIGHT + GAP_Y),
        },
        data: { term: node.term, sense: node.sense, isolated: true },
        width: NODE_WIDTH,
        height: NODE_HEIGHT,
        draggable: false,
        connectable: false,
      })
    })
    y += Math.ceil(isolated.length / perRow) * (NODE_HEIGHT + GAP_Y)
  }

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
    width: Math.min(maxWidth, Math.max(...nodes.map((n) => n.position.x + n.width)) + PADDING * 2),
    height: Math.min(maxHeight, y + PADDING),
  }
}

/** relationWords turns a predicate into the phrase a reader expects. */
export function relationWords(relation: string): string {
  return relation.replace(/_/g, ' ')
}
