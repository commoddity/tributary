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
  /**
   * `labelled` is our own edge renderer, used for every edge that carries a
   * connector word.
   *
   * Vue Flow draws a default edge's label at the midpoint of its path and ignores
   * explicit coordinates in practice — a label placed at (418, 294) rendered at
   * (407, 230), inside a node. Rather than keep guessing at sizes and nudging
   * numbers the renderer discards, the label is drawn by a component that reads
   * these coordinates directly.
   */
  type: 'default' | 'labelled'
  animated: false
  markerEnd: { type: 'arrowclosed'; width: number; height: number; color: string }
  style: Record<string, string | number>
  labelStyle: Record<string, string>
  labelBgStyle: Record<string, string | number>
  labelBgPadding: [number, number]
  labelBgBorderRadius: number
  /**
   * Where the connector word is drawn, carried in `data`.
   *
   * Not `labelX`/`labelY` at the top level: Vue Flow strips unknown edge fields, so
   * they never reached the custom edge and the labels did not render at all.
   */
  data?: {
    labelX?: number
    labelY?: number
    /**
     * Set when the edge leaves into a side gutter instead of dropping straight.
     *
     * The renderer needs the channel's x and which way the edge exits, because a
     * gutter route is three segments — out, down, back in — and computing that in
     * the renderer keeps the layout free of SVG path strings.
     */
    gutterX?: number
    direction?: 'left' | 'right'
  }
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

  // Layout runs over rows, not ranks, so a rank that wrapped and an edge that
  // skips a rank are both handled by the same mechanism.
  const rowOfRank = new Map<number, number>()
  let rowCount = 0
  for (const key of rankKeys) {
    rowOfRank.set(key, rowCount)
    rowCount += Math.max(1, Math.ceil((byRank.get(key) ?? []).length / fitsPerRow))
  }
  const rankOfNode = new Map<string, number>()
  argued.forEach((node) => rankOfNode.set(node.id, rowOfRank.get(depth.get(node.id) ?? 0) ?? 0))

  // Each row's members, in the order the barycentre pass decided.
  const members: string[][] = Array.from({ length: rowCount }, () => [])
  ranks.forEach((rank, at) => {
    const row = rowOfRank.get(rankKeys[at]!)!
    rank.forEach((id) => members[row]!.push(id))
  })

  // Every edge is drawn as ONE hop by the renderer, and an edge that would pass
  // through a box is instead routed out to a side gutter: a vertical channel in
  // the figure's margin that holds no nodes.
  //
  // This replaces a chain of invisible waypoints in the gaps between ranks. That
  // scheme kept failing for the same reason every time: a waypoint is a node, its
  // lane has to be predicted before the boxes are placed, and a rank that wrapped
  // moved a box into the predicted lane. Predicting where a box will be and then
  // drawing around the prediction is the bug; a gutter is outside every column, so
  // it cannot be occupied whatever the ranks do.
  const gutters = new Map<string, number>()
  for (const link of usable) {
    gutters.set(`${link.from}\u0000${link.to}`, 0)
  }

  // predsOf is the same relation index the ordering pass uses, kept here so a
  // row can be placed under the rows above it.
  const predsOf = new Map<string, string[]>()
  for (const link of usable) {
    predsOf.set(link.to, [...(predsOf.get(link.to) ?? []), link.from])
  }

  // columnOf gives every node a column, in rank order.
  //
  // A node prefers its first parent's column so the edge between them is vertical.
  // A column already taken in that row pushes it sideways one place, which turns
  // what would have been two long diagonals into one short hop. Roots take the
  // leftmost free column.
  //
  // Rows are visited in order because a child can only follow a parent that has
  // already been placed. A cycle cannot break this: a node whose parents are all
  // unplaced (or none) falls back to the leftmost free column.
  const columnOf = new Map<string, number>()
  for (let row = 0; row < rowCount; row++) {
    // Counts, not a set: a parent's column is only "taken" for the purpose of
    // pushing a sibling, and the check needs to know how many children already
    // took it.
    const used = new Map<number, number>()
    for (const id of members[row] ?? []) {
      const parents = (predsOf.get(id) ?? []).filter((parent) => columnOf.has(parent))
      // A parent's column is the preference, so the edge is vertical. Clamped to
      // the row width: a parent far to the right would otherwise push this node
      // past the figure, and the row would need a scrollbar.
      //
      // A second child of the same parent takes the next column instead of
      // doubling up. Two children sharing a column forces both of their edges to
      // leave the same point, which is one of the two remaining crossings; giving
      // the second its own column turns its edge into a single clean hop.
      let column = 0
      if (parents.length > 0) {
        const shared = parents.filter((parent) => (used.get(columnOf.get(parent)!) ?? 0) > 0).length
        column = Math.min(columnOf.get(parents[0]!)! + (shared > 0 ? 1 : 0), fitsPerRow - 1)
      }
      if (used.has(column)) {
        const taken = new Set(used.keys())
        column = nearestFreeColumn(column, taken, fitsPerRow)
      }
      used.set(column, (used.get(column) ?? 0) + 1)
      columnOf.set(id, column)
    }
  }

  const nodes: PlanNode[] = []
  const pointOf = new Map<string, { x: number; y: number }>()
  /** boxOf records each concept's placed box, so an edge can be routed around one. */
  const boxOf = new Map<string, { left: number; right: number; top: number; bottom: number }>()

  let y = PADDING
  let bottom = PADDING
  for (let row = 0; row < rowCount; row++) {
    const rowMembers = members[row]!
    if (rowMembers.length === 0) {
      continue
    }
    const heights = new Map<string, number>()
    for (const id of rowMembers) {
      const node = byId.get(id)!
      heights.set(id, nodeHeightFor(node.term, node.gloss))
    }
    // Rows of this rank, each at most fitsPerRow nodes wide.
    for (let start = 0; start < rowMembers.length; start += fitsPerRow) {
      const rowIDs = rowMembers.slice(start, start + fitsPerRow)
      const rowHeight = Math.max(...rowIDs.map((id) => heights.get(id)!))
      // Each node takes the column of the things that point at it.
      //
      // Index slots are what made the figure unreadable. A node's x depended on how
      // many nodes shared its rank instead of on where its parent sat, so a parent
      // and its only child could land three columns apart: one real plan drew
      // `national_bourgeoisie -> neocolonialism` across 294px, which then had to be
      // routed out to the margin and read as a disconnected box.
      //
      // A column is a small integer, so an edge is vertical when the column matches
      // and a single hop when it does not. Nothing spans the width of the figure.
      const xs = rowIDs.map((id) => {
        // `column` is a visual column, already bounded by the row width in
        // columnOf, so this is a straight multiplication and two nodes never share
        // an x.
        const column = columnOf.get(id) ?? 0
        return PADDING + column * (NODE_WIDTH + GAP_X)
      })
      rowIDs.forEach((id, at) => {
        const node = byId.get(id)!
        const height = heights.get(id)!
        const x = xs[at]!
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
        pointOf.set(id, { x: x + NODE_WIDTH / 2, y: top + height })
        boxOf.set(id, { left: x, right: x + NODE_WIDTH, top, bottom: top + height })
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

  /**
   * crossesABox reports whether a straight drop would pass through a box.
   *
   * Checked against the placed boxes, not a prediction: that is the mistake the
   * waypoint scheme kept making. Only the two endpoints are excused — leaving a
   * box's own bottom and entering its own top is the edge doing its job.
   */
  const crossesABox = (fromID: string, toID: string, left: number, right: number) => {
    const from = boxOf.get(fromID)
    const to = boxOf.get(toID)
    const top = from ? from.bottom : 0
    const bottomY = to ? to.top : 0
    for (const [id, box] of boxOf) {
      if (id === fromID || id === toID) continue
      // The band the route occupies horizontally.
      if (right < box.left || left > box.right) continue
      // Only a box strictly between the two ranks is in the way. A node in the
      // SOURCE or TARGET row is not: the route leaves one bottom and enters the
      // other top, and passes over the corridor between them, where no box sits.
      // Testing rows rather than a y-span is what makes a one-column hop legal —
      // the old band test flagged it, so every offset edge took a detour to the
      // margin and read as detached from the graph.
      const overlapsCorridor = box.bottom > top && box.top < bottomY
      if (!overlapsCorridor) continue
      return true
    }
    return false
  }

  /**
   * channels is every vertical strip that holds no box, widest first.
   *
   * Derived from the placed boxes rather than predicted: the columns are wherever
   * the ranks put them, and a rank that wrapped leaves a different set of gaps.
   * A strip narrower than a lane is not usable, so it is dropped rather than
   * producing a route that grazes two boxes.
   */
  const channels: Array<{ x: number; width: number }> = (() => {
    const spans = [...boxOf.values()]
      .map((b) => ({ left: b.left, right: b.right }))
      .sort((a, b) => a.left - b.left)
    const out: Array<{ x: number; width: number }> = []
    let cursor = PADDING
    for (const span of spans) {
      if (span.left - cursor >= GUTTER_MIN_WIDTH) {
        out.push({ x: (cursor + span.left) / 2, width: span.left - cursor })
      }
      cursor = Math.max(cursor, span.right)
    }
    if (maxWidth - cursor >= GUTTER_MIN_WIDTH) {
      out.push({ x: (cursor + maxWidth) / 2, width: maxWidth - cursor })
    }
    return out
  })()

  /**
   * nearestChannel picks the empty strip closest to the two boxes' own columns.
   *
   * Closest, not widest: the point of routing is to keep the line beside the
   * claims it joins. A wide strip on the far side of the figure would be a
   * cleaner line and a worse diagram.
   */
  const nearestChannel = (
    left: number,
    right: number,
    from: { left: number; right: number },
    to: { left: number; right: number },
  ): number => {
    if (channels.length === 0) {
      // No usable strip: fall back to the margin, which is outside every column.
      return PADDING / 2
    }
    const want = (left + right) / 2
    let best = channels[0]!.x
    let bestDistance = Infinity
    for (const channel of channels) {
      // Inside the two boxes' own span is the ideal, because the detour is then
      // bounded by the claims it joins.
      const within = channel.x > Math.min(from.left, to.left) && channel.x < Math.max(from.right, to.right)
      const distance = Math.abs(channel.x - want) - (within ? 40 : 0)
      if (distance < bestDistance) {
        bestDistance = distance
        best = channel.x
      }
    }
    return best
  }

  const edges: PlanEdge[] = []
  usable.forEach((link, index) => {
    const from = boxOf.get(link.from)
    const to = boxOf.get(link.to)
    if (!from || !to) {
      return
    }
    const startX = (from.left + from.right) / 2
    const endX = (to.left + to.right) / 2
    const left = Math.min(startX, endX)
    const right = Math.max(startX, endX)

    // A straight drop is the common case and the easiest to read.
    if (!crossesABox(link.from, link.to, left, right)) {
      edges.push(makeEdge(
        `e${index}-${link.from}-${link.to}`,
        link.from,
        link.to,
        link.label,
        { x: (startX + endX) / 2, y: (from.bottom + to.top) / 2 + corridorOffset(index) },
      ))
      return
    }

    // Otherwise the edge travels down a channel between two columns. A channel is
    // the strip of canvas between the right edge of one column and the left edge
    // of the next, which holds no box at any rank — so a vertical run down it can
    // never cross a node, whatever the ranks did with their wrapping.
    //
    // The first attempt at this used the figure's margins, and the detours
    // circled the whole diagram: a reader saw a line loop down the outside and
    // come back, which is harder to follow than the crossing it replaced. A
    // channel next to the two boxes is short and local.
    const channelX = nearestChannel(left, right, from, to)
    edges.push(makeEdge(
      `e${index}-${link.from}-${link.to}`,
      link.from,
      link.to,
      link.label,
      { x: channelX, y: (from.bottom + to.top) / 2 },
      { gutterX: channelX, direction: channelX < startX ? 'left' : 'right' },
    ))
  })

  // Safety net: a label may not sit inside a node.
  //
  // The lane placement above is correct for a waypointed edge, but "correct for
  // the case I reasoned about" is how the label ended up hidden the first time.
  // This checks the drawn position against every box and nudges a label sideways
  // until it clears, so a layout that is wrong for a shape nobody anticipated
  // fails visibly rather than silently.
  const boxes = nodes
    .filter((node) => node.type === 'plan')
    .map((node) => ({
      left: node.position.x,
      right: node.position.x + node.width,
      top: node.position.y,
      bottom: node.position.y + node.height,
    }))
  // Measured against the render, not guessed. The label box is 12px tall at
  // 10px font plus 2px vertical padding, and about 90px wide for a long
  // connector word. An earlier 34×6 estimate under-reported the overlap, so the
  // guard passed a label the browser drew on top of a node.
  const LABEL_HALF_W = 48
  const LABEL_HALF_H = 8
  /** A margin, because the estimate is not the render and a 6px overlap is still visible. */
  const CLEARANCE = 4
  for (const edge of edges) {
    if (edge.label === '' || !edge.data) continue
    const startX = edge.data.labelX
    const startY = edge.data.labelY
    if (startX === undefined || startY === undefined) continue
    const overlaps = (x: number, y: number) =>
      boxes.some(
        (b) =>
          x + LABEL_HALF_W + CLEARANCE > b.left &&
          x - LABEL_HALF_W - CLEARANCE < b.right &&
          y + LABEL_HALF_H + CLEARANCE > b.top &&
          y - LABEL_HALF_H - CLEARANCE < b.bottom,
      )
    if (!overlaps(startX, startY)) continue
    // Sideways first, since a lane is horizontal and moving along it keeps the
    // label near the edge it belongs to. Then up and down, because a node whose
    // rendered height exceeds the estimated one reaches into the lane itself —
    // and a horizontal move cannot escape a vertical collision.
    const shift: Array<{ dx: number; dy: number }> = [
      { dx: 44, dy: 0 },
      { dx: -44, dy: 0 },
      { dx: 88, dy: 0 },
      { dx: -88, dy: 0 },
      { dx: 0, dy: -18 },
      { dx: 0, dy: -36 },
      { dx: 44, dy: -18 },
      { dx: -44, dy: -18 },
    ]
    for (const { dx, dy } of shift) {
      const x = Math.min(Math.max(startX + dx, PADDING), maxWidth - PADDING)
      const y = startY + dy
      if (!overlaps(x, y)) {
        edge.data.labelX = x
        edge.data.labelY = y
        break
      }
    }
  }

  return {
    nodes,
    edges,
    width: Math.min(maxWidth, contentRight + PADDING),
    // The height is the content, never clipped: a cut-off node is worse than a
    // taller figure.
    height: contentBottom + PADDING,
  }
}

/**
 * GUTTER_LANE is the width of one reserved channel in the margin.
 *
 * A routed edge travels down a gutter, so two routed edges need two channels or
 * their verticals overlap and read as one line. The lanes stack inward from the
 * margin, and the figure's padding is what keeps them off the boxes.
 */
const GUTTER_LANE = 6
/** GUTTER_MIN_WIDTH is the narrowest strip a routed edge may travel down. */
const GUTTER_MIN_WIDTH = 14

/**
 * nearestFreeColumn is the closest column to `want` that this row has not used.
 *
 * Right first, then left: reading order means an added node is easier to follow
 * when it appears after the one it was pushed out of.
 */
function nearestFreeColumn(want: number, used: Set<number>, limit: number): number {
  for (let step = 1; step < limit + 1; step++) {
    if (want + step < limit && !used.has(want + step)) return want + step
    if (want - step >= 0 && !used.has(want - step)) return want - step
  }
  // Every column in this band is taken. Reusing one overlaps two nodes, which is
  // worse than a wide edge, so the caller's row-splitting should have prevented
  // this; returning `want` keeps the layout inside the figure rather than throwing.
  return want
}

/** CORRIDOR_LABEL_STEP is how far each successive label in a corridor shifts. */
const CORRIDOR_LABEL_STEP = 15

/**
 * corridorOffset staggers the labels that share one gap.
 *
 * It alternates above and below the run rather than stacking downwards: the gap
 * is bounded, and a one-directional offset would walk the fourth label into the
 * rank below. Alternating keeps every label within one step of its own edge.
 */
function corridorOffset(index: number): number {
  const slot = Math.ceil(index / 2)
  return index % 2 === 0 ? slot * CORRIDOR_LABEL_STEP : -slot * CORRIDOR_LABEL_STEP
}

function makeEdge(
  id: string,
  from: string,
  to: string,
  label: string,
  at?: { x: number; y: number },
  route?: { gutterX: number; direction: 'left' | 'right' },
): PlanEdge {
  return {
    id,
    source: from,
    target: to,
    // The handles are named, so an edge attaches to the bottom of one box and
    // the top of the next. Without these Vue Flow has nothing to route to and
    // draws only the label.
    sourceHandle: 'out',
    targetHandle: 'in',
    label,
    // Every edge is drawn by our own renderer. The default Vue Flow edge is a
    // bezier, which is what made the figure unreadable: two boxes in adjacent
    // ranks are rarely aligned, so the curve bows sideways through the boxes
    // sharing the corridor, and three of them in one gap read as a tangle.
    type: 'labelled',
    animated: false,
    // The coordinates ride in `data`. Vue Flow keeps a fixed set of edge fields and
    // drops anything else on ingest, so `labelX`/`labelY` set at the top level never
    // reached the renderer — the labels vanished rather than moving. `data` is
    // passed through untouched.
    data: at
      ? { labelX: at.x, labelY: at.y, ...(route ? { gutterX: route.gutterX, direction: route.direction } : {}) }
      : {},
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
  }
}

/** relationWords turns a predicate into the phrase a reader expects. */
export function relationWords(relation: string): string {
  return relation.replace(/_/g, ' ')
}

/**
 * segmentHitsBox reports whether a line segment passes through a rectangle.
 *
 * A slab test: the segment's x range must overlap the box's, and for the overlap
 * the segment's y must fall inside the box at some point. Written plainly rather
 * than as a clipped Liang–Barsky because the clipped version silently rejected a
 * crossing it should have found, and a geometry helper that is wrong is worse than
 * no helper at all.
 */
export function segmentHitsBox(
  x1: number,
  y1: number,
  x2: number,
  y2: number,
  box: { left: number; right: number; top: number; bottom: number },
): boolean {
  // Clip the segment to the box's x slab, then check y inside that window.
  const [lo, hi] = x1 <= x2 ? [x1, x2] : [x2, x1]
  const left = Math.max(lo, box.left)
  const right = Math.min(hi, box.right)
  if (left > right) {
    return false
  }
  if (x1 === x2) {
    // Vertical: the whole line is at x1, so check the y range overlaps.
    const [top, bottom] = y1 <= y2 ? [y1, y2] : [y2, y1]
    return top <= box.bottom && bottom >= box.top
  }
  const at = (x: number) => y1 + ((y2 - y1) * (x - x1)) / (x2 - x1)
  const yLeft = at(left)
  const yRight = at(right)
  const [top, bottom] = yLeft <= yRight ? [yLeft, yRight] : [yRight, yLeft]
  return top <= box.bottom && bottom >= box.top
}
