/**
 * Turn a plan into Vue Flow nodes and edges that always fit their box.
 *
 * The plan is a graph whether or not anyone draws it: a real one from this
 * corpus was a chain — colonial extraction → colonial economy → post-independence
 * dependence → independence — and as four sentences that shape was invisible.
 *
 * The drawing is top-down, not left-to-right. A relation is a claim that one
 * thing produces another, and reading top-down follows that: the causes sit
 * above what they produce. It also gives each rank a full row of the card's
 * width to spread across, which is what keeps the long connector labels off the
 * node borders that a narrow column forced them onto.
 *
 * Vue Flow is given explicit positions rather than a layout engine. It has no
 * opinion about where nodes go, so `fitView` would otherwise zoom to whatever
 * size the content happened to be; computing the positions here is what makes
 * "visible without scrolling" a property of the data rather than a hope.
 *
 * Everything is laid out inside LAYOUT bounds, and the container is given
 * exactly those dimensions, so the drawing cannot need a scrollbar in either
 * direction.
 */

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
  type: 'default'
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

// NODE_WIDTH is sized so three fit the default 640px figure with room for the
// gaps: 3*152 + 2*44 + 2*8 = 560. A fourth fits on a wide container; when a rank
// is wider than that it wraps into an extra row rather than shrinking the text.
export const NODE_WIDTH = 152
/**
 * NODE_HEIGHT is the minimum. A node grows to fit its text: a term plus a short
 * definition does not fit in a fixed 54px box, so every node truncated its
 * definition and the diagram read as a set of broken labels. The height is
 * computed per node in nodeHeightFor and the rank stacks by the real height.
 */
export const NODE_HEIGHT = 44
const LINE_HEIGHT = 12
const TERM_LINE_HEIGHT = 14
const NODE_PADDING_Y = 9
/** Horizontal space between two nodes in one rank. */
const GAP_X = 44
/**
 * Vertical space between ranks. Wider than GAP_X because the relation label is
 * drawn on the edge between them: a pill on a 20px gap sits on the node borders
 * and reads as part of the box above it.
 */
const RANK_GAP = 46
/** Space between the rows of a rank that wrapped. */
const ROW_GAP = 12
const PADDING = 8

/** Approximate characters per line at NODE_WIDTH, for each font size. */
const TERM_CHARS = 21
const GLOSS_CHARS = 29

/**
 * wrapText breaks text into lines of at most max characters on word boundaries.
 *
 * The node is drawn as HTML with a fixed width, so wrapping here keeps the
 * computed height and the rendered height in agreement: the layout stacks by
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

/** MAX_NODE_HEIGHT bounds one node so a stray definition cannot dominate. */
const MAX_NODE_HEIGHT = 88

/**
 * nodeHeightFor sizes a node to its content.
 *
 * A long term or a three-line gloss needs the room; truncating it was the bug.
 * Capped so one pathological gloss cannot make a node taller than the diagram,
 * but the cap is generous enough that real content fits — the gloss is a few
 * words by contract, not a paragraph.
 */
export function nodeHeightFor(term: string, gloss: string): number {
  const termLines = wrapText(term, TERM_CHARS).length
  const glossLines = gloss === '' ? 0 : wrapText(gloss, GLOSS_CHARS).length
  const raw = NODE_PADDING_Y + termLines * TERM_LINE_HEIGHT + glossLines * LINE_HEIGHT
  return Math.max(NODE_HEIGHT, Math.min(MAX_NODE_HEIGHT, raw))
}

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

type Link = { from: string; to: string }

/**
 * depthOf assigns each concept a rank by its distance from a root.
 *
 * A root is a node nothing points at, so walking out from the roots makes a
 * chain read downwards. A node with no relations is not part of the argument at
 * all and is not drawn.
 */
function depthOf(ids: string[], links: Link[]): Map<string, number> {
  const out = new Map<string, string[]>()
  const incoming = new Map<string, number>()
  for (const id of ids) {
    out.set(id, [])
    incoming.set(id, 0)
  }
  for (const link of links) {
    out.get(link.from)?.push(link.to)
    incoming.set(link.to, (incoming.get(link.to) ?? 0) + 1)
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
  // A cycle leaves nodes unvisited; place them after the deepest rank rather
  // than dropping them.
  let fallback = Math.max(-1, ...depth.values()) + 1
  for (const id of ids) {
    if (!depth.has(id)) {
      depth.set(id, fallback)
      fallback += 1
    }
  }
  return depth
}

/**
 * orderRanks sorts each rank by where its neighbours sit in the adjacent one.
 *
 * This is the barycentre heuristic: a node is drawn as close as possible to the
 * things it is connected to, which is what stops a long relation from having to
 * cross the rest of the figure. Three sweeps — down, up, down — because each
 * pass can only see one neighbour rank, and a plan's edges run both ways
 * (a node may be pulled by its source and its target at once).
 *
 * A node with no neighbours keeps its current index rather than sorting to the
 * front, so unconnected ideas stay where the plan put them.
 */
function orderRanks(ranks: string[][], links: Link[]): string[][] {
  const preds = new Map<string, string[]>()
  const succs = new Map<string, string[]>()
  for (const link of links) {
    preds.set(link.to, [...(preds.get(link.to) ?? []), link.from])
    succs.set(link.from, [...(succs.get(link.from) ?? []), link.to])
  }

  const barycentre = (
    id: string,
    index: Map<string, number>,
    neighbours: Map<string, string[]>,
    self: number,
  ): number => {
    const near = neighbours.get(id) ?? []
    if (near.length === 0) return self
    let total = 0
    let counted = 0
    for (const other of near) {
      const at = index.get(other)
      if (at === undefined) continue
      total += at
      counted += 1
    }
    return counted === 0 ? self : total / counted
  }

  const sweep = (rank: string[], index: Map<string, number>, neighbours: Map<string, string[]>): string[] => {
    const scored = rank.map((id, at) => ({ id, at, key: barycentre(id, index, neighbours, at) }))
    // Ties keep plan order, which is the only order the plan itself expressed,
    // so a re-sort of an already-good rank does not shuffle it.
    scored.sort((a, b) => (a.key === b.key ? a.at - b.at : a.key - b.key))
    return scored.map((item) => item.id)
  }

  const indexOf = (rank: string[]): Map<string, number> => {
    const index = new Map<string, number>()
    rank.forEach((id, at) => index.set(id, at))
    return index
  }

  let ordered = ranks.map((rank) => rank.slice())
  for (let pass = 0; pass < 3; pass++) {
    // Down: each rank is placed relative to the one above it.
    for (let r = 1; r < ordered.length; r++) {
      ordered[r] = sweep(ordered[r]!, indexOf(ordered[r - 1]!), preds)
    }
    // Up: and then relative to the one below, which is what a converging
    // argument needs.
    for (let r = ordered.length - 2; r >= 0; r--) {
      ordered[r] = sweep(ordered[r]!, indexOf(ordered[r + 1]!), succs)
    }
  }
  return ordered
}

/**
 * collapseEdges turns relations into drawable links.
 *
 * Two relations with the same two ends are one arrow. A real plan produced
 * `colonial extraction reproduces underdevelopment` twice because two concepts
 * shared a term, and the figure drew the same line twice with two labels on top
 * of each other — which read as one relation rendered badly, not as two claims.
 * The distinct predicates are joined, so the words are still on the page.
 */
function collapseEdges(links: PlanRelation[]): Array<Link & { label: string }> {
  const order: string[] = []
  const byPair = new Map<string, { from: string; to: string; words: string[] }>()
  for (const link of links) {
    const key = `${link.from}\u0000${link.to}`
    let entry = byPair.get(key)
    if (!entry) {
      entry = { from: link.from, to: link.to, words: [] }
      byPair.set(key, entry)
      order.push(key)
    }
    const word = relationWords(link.relation)
    if (word !== '' && !entry.words.includes(word)) {
      entry.words.push(word)
    }
  }
  return order.map((key) => {
    const entry = byPair.get(key)!
    return { from: entry.from, to: entry.to, label: entry.words.join(' / ') }
  })
}

/**
 * buildGraph lays a plan out top-down inside maxWidth.
 *
 * Ranks get a row each. When one rank holds more nodes than fit across the
 * width, it wraps into further rows inside the same rank rather than shrinking
 * the text — a diagram you have to squint at is not more readable than one that
 * is a little taller.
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
    // The gloss is what goes in the box. It is a few words by contract, so it
    // fits where the full sense did not, and it is deliberately not the same
    // sentence the bullets show — a reader who has read the list learns
    // something from the diagram rather than re-reading it.
    gloss: (concept.gloss ?? '').trim() || (concept.sense ?? '').trim(),
  }))
  if (list.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0 }
  }

  const ids = list.map((n) => n.id)
  const byId = new Map(list.map((n) => [n.id, n]))
  const usable = collapseEdges(relations.filter((r) => byId.has(r.from) && byId.has(r.to)))
  const connected = new Set<string>()
  for (const link of usable) {
    connected.add(link.from)
    connected.add(link.to)
  }

  const depth = depthOf(ids, usable)
  // Only connected concepts are drawn. A work, an author, and a concept the plan
  // named but never related are not part of the argument; they have their own
  // sections, and drawing them as dashed orphans filled the picture with boxes
  // that meant nothing and pushed the real ones off the bottom.
  const argued = list.filter((n) => connected.has(n.id))
  if (argued.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0 }
  }

  const byRank = new Map<number, string[]>()
  for (const node of argued) {
    const rank = depth.get(node.id) ?? 0
    const bucket = byRank.get(rank) ?? []
    bucket.push(node.id)
    byRank.set(rank, bucket)
  }
  const rankKeys = Array.from(byRank.keys()).sort((a, b) => a - b)
  const ranks = orderRanks(
    rankKeys.map((key) => byRank.get(key)!),
    usable,
  )

  const fitsPerRow = Math.max(
    1,
    Math.floor((maxWidth - PADDING * 2 + GAP_X) / (NODE_WIDTH + GAP_X)),
  )

  const nodes: PlanNode[] = []
  let y = PADDING
  let bottom = PADDING
  for (const rank of ranks) {
    const heights = new Map<string, number>()
    for (const id of rank) {
      const node = byId.get(id)!
      heights.set(id, nodeHeightFor(node.term, node.gloss))
    }
    // Rows of this rank, each at most fitsPerRow nodes wide.
    for (let start = 0; start < rank.length; start += fitsPerRow) {
      const row = rank.slice(start, start + fitsPerRow)
      const rowHeight = Math.max(...row.map((id) => heights.get(id)!))
      const rowWidth = row.length * NODE_WIDTH + (row.length - 1) * GAP_X
      // Centred in the figure, so a rank of one sits under the middle of the
      // one above rather than pinned to the left gutter.
      const left = Math.max(PADDING, (maxWidth - rowWidth) / 2)
      row.forEach((id, at) => {
        const node = byId.get(id)!
        const height = heights.get(id)!
        const x = left + at * (NODE_WIDTH + GAP_X)
        // A shorter node in a row of taller ones is centred against them, so the
        // row reads as a line rather than as ragged tops.
        const top = y + (rowHeight - height) / 2
        nodes.push({
          id,
          type: 'plan',
          position: { x, y: top },
          data: { term: node.term, gloss: node.gloss, isolated: false },
          width: NODE_WIDTH,
          height,
          draggable: false,
          connectable: false,
        })
      })
      bottom = Math.max(bottom, y + rowHeight)
      y += rowHeight + ROW_GAP
    }
    // The rank gap replaces the last row gap, so ranks are further apart than
    // the rows inside one rank. The extra ROW_GAP is already in y, so only the
    // difference is added.
    y += RANK_GAP - ROW_GAP
  }

  const contentBottom = bottom
  const contentRight = Math.max(PADDING, ...nodes.map((n) => n.position.x + n.width))

  const edges: PlanEdge[] = usable.map((link, index) => ({
    id: `e${index}-${link.from}-${link.to}`,
    source: link.from,
    target: link.to,
    // The handles are named, so an edge attaches to the bottom of one box and
    // the top of the next. Without these Vue Flow has nothing to route to and
    // draws only the label.
    sourceHandle: 'out',
    targetHandle: 'in',
    label: link.label,
    // A bezier, not stepped corners: on a top-down figure the orthogonal
    // segments run alongside each other and read as one thick line, which is
    // what made the previous drawing hard to follow.
    type: 'default',
    animated: false,
    // A literal colour, not a CSS variable: Vue Flow builds the marker's id from
    // this string, and `var(--plan-edge, #64748b)` contains commas and
    // parentheses, which make an invalid SVG id — the marker was never
    // registered, so every edge drew its line and no arrowhead.
    markerEnd: { type: 'arrowclosed', width: 16, height: 16, color: '#64748b' },
    style: { stroke: 'var(--plan-edge, #64748b)', strokeWidth: '1.4' },
    // The connector word is deliberately a different colour from the node text,
    // so "determines" reads as a relation and "imperialism" reads as a thing.
    labelStyle: {
      fill: 'var(--plan-edge-label, #7c8ea6)',
      fontSize: '10px',
      fontStyle: 'italic',
    },
    labelBgStyle: { fill: 'var(--plan-canvas, #fff)', fillOpacity: 1 },
    labelBgPadding: [4, 2],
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
