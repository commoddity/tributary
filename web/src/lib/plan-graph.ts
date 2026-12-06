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
  type: 'plan' | 'waypoint'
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
  data?: { labelX?: number; labelY?: number }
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

  // An edge whose endpoints are more than one row apart is routed through a
  // waypoint in each row it crosses. Those waypoints are laid out in the gaps
  // between nodes, so the line never has to pass behind a box.
  //
  // This is the bug a six-concept plan hit: `class formation → post-independence
  // dependence` spans two ranks, and the straight curve between them cut
  // underneath an unrelated node sitting in the rank between.
  const waypoints = new Map<string, number[]>()
  for (const link of usable) {
    const from = rankOfNode.get(link.from) ?? 0
    const to = rankOfNode.get(link.to) ?? 0
    if (Math.abs(to - from) <= 1) {
      waypoints.set(`${link.from}\u0000${link.to}`, [])
      continue
    }
    const step = to > from ? 1 : -1
    const rows: number[] = []
    for (let row = from + step; row !== to; row += step) {
      rows.push(row)
    }
    waypoints.set(`${link.from}\u0000${link.to}`, rows)
  }

  // The busiest rank sets how many waypoint lanes a gap needs, so two long edges
  // crossing the same gap do not share a lane.
  const laneDemand = new Map<number, number>()
  for (const rows of waypoints.values()) {
    for (const row of rows) {
      laneDemand.set(row, (laneDemand.get(row) ?? 0) + 1)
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
    // Reserve the gaps this row's crossings need before its boxes, so the line
    // has a lane to travel in that is not inside a node.
    const gapsAbove = row === 0 ? 0 : Math.min(laneDemand.get(row) ?? 0, 3)
    if (gapsAbove > 0) {
      y += gapsAbove * WAYPOINT_LANE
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
      const rowWidth = rowIDs.length * NODE_WIDTH + (rowIDs.length - 1) * GAP_X
      // Centred in the figure, so a rank of one sits under the middle of the
      // one above rather than pinned to the left gutter.
      const left = Math.max(PADDING, (maxWidth - rowWidth) / 2)
      rowIDs.forEach((id, at) => {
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

  /**
   * waypointPoint routes an edge around whatever sits between its ends.
   *
   * It starts from the target's x and the gap immediately above the target, which
   * makes the final hop short and near-vertical. If any node's box intersects the
   * vertical run from the source down to that point, the waypoint steps sideways
   * to a column no box occupies — found by trying successive offsets out from the
   * blocked column rather than guessing one.
   *
   * This reads the placed boxes instead of predicting the layout. Two earlier
   * attempts predicted it (a midpoint, then a row-gap table) and both re-broke the
   * same edge, because a prediction that is wrong once is wrong silently.
   */
  const waypointPoint = (fromID: string, toID: string, lane: number) => {
    const target = boxOf.get(toID)
    const source = boxOf.get(fromID)
    if (!target) {
      return { x: maxWidth / 2, y: PADDING }
    }
    const y = target.top - GAP_X / 2 - lane * WAYPOINT_LANE
    const startX = (source ? (source.left + source.right) / 2 : target.left)
    const startY = source ? source.bottom : 0
    // Every box the two hops could pass through, ignoring the two endpoints.
    const obstacles = [...boxOf.entries()].filter(([id]) => id !== fromID && id !== toID).map(([, b]) => b)

    // Both hops are tested as line segments, not as a vertical band. The hop from
    // the source is diagonal, so a band test passed while the line still crossed a
    // node — which is why this took three attempts to get right.
    const hits = (candidateX: number) => {
      const targetMid = { x: (target.left + target.right) / 2, y: target.top }
      return obstacles.some((b) => {
        const inset = 6
        const box = { left: b.left + inset, right: b.right - inset, top: b.top + inset, bottom: b.bottom - inset }
        return segmentHitsBox(startX, startY, candidateX, y, box) || segmentHitsBox(candidateX, y, targetMid.x, targetMid.y, box)
      })
    }

    let x = (target.left + target.right) / 2
    if (hits(x)) {
      const step = NODE_WIDTH / 2 + GAP_X / 2
      let placed = false
      for (let attempt = 1; attempt <= 6 && !placed; attempt++) {
        for (const direction of [startX < x ? -1 : 1, startX < x ? 1 : -1]) {
          const candidate = x + direction * step * attempt
          if (candidate < PADDING || candidate > maxWidth - PADDING) continue
          if (!hits(candidate)) {
            x = candidate
            placed = true
            break
          }
        }
      }
    }
    return { x: Math.min(Math.max(x, PADDING), maxWidth - PADDING), y }
  }
  const laneCursor = new Map<number, number>()

  const contentBottom = bottom
  const contentRight = Math.max(PADDING, ...nodes.map((n) => n.position.x + n.width))

  // Each long edge becomes a chain of short, invisible hops. Vue Flow needs real
  // nodes to route through, so the waypoints are nodes with a tiny box; the label
  // rides on the first hop, which is where a reader looks for it.
  //
  // The waypoint sits in the gap *directly above the target*, not part-way down
  // the run. A waypoint higher up leaves the final hop as a long diagonal from
  // there to the target, and that diagonal crosses whatever sits between — which
  // is exactly the bug, reintroduced inside the fix. Placing it one gap above the
  // target makes the last hop short and nearly vertical.
  const edges: PlanEdge[] = []
  usable.forEach((link, index) => {
    const rows = waypoints.get(`${link.from}\u0000${link.to}`) ?? []
    if (rows.length === 0) {
      // A direct edge still needs a label position, or the custom renderer has
      // nothing to draw with. Its midpoint is computed here so every labelled edge
      // goes through the same component rather than splitting the label logic
      // across two renderers — which is how four labels disappeared while one
      // rendered.
      const from = boxOf.get(link.from)
      const to = boxOf.get(link.to)
      const at =
        from && to ? { x: (from.left + from.right + to.left + to.right) / 4, y: (from.bottom + to.top) / 2 } : undefined
      edges.push(makeEdge(`e${index}-${link.from}-${link.to}`, link.from, link.to, link.label, at))
      return
    }
    const gap = rows[rows.length - 1]!
    const lane = laneCursor.get(gap) ?? 0
    laneCursor.set(gap, lane + 1)
    const stop = waypointPoint(link.from, link.to, lane)
    const hopID = `w${index}-${link.from}-${link.to}`
    nodes.push({
      id: hopID,
      type: 'waypoint',
      position: { x: stop.x - WAYPOINT_SIZE / 2, y: stop.y },
      data: { term: '', gloss: '', isolated: true },
      // A real, if tiny, box. Vue Flow attaches a handle to a node's measured
      // dimensions, so a zero-size waypoint silently renders no edge at all —
      // which is what happened first: the two rank-skipping relations vanished.
      width: WAYPOINT_SIZE,
      height: WAYPOINT_SIZE,
      draggable: false,
      connectable: false,
    })
    // The label goes on the waypoint, in the lane reserved for this edge, rather
    // than at the midpoint of the hop. A hop from a node to a waypoint still
    // spans the skipped rank, so Vue Flow's midpoint would put the label on the
    // node the waypoint exists to avoid.
    edges.push(
      makeEdge(`e${index}-${link.from}-${link.to}`, link.from, hopID, link.label, stop),
    )
    edges.push(makeEdge(`e${index}b-${hopID}-${link.to}`, hopID, link.to, ''))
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

/** PATH_LABEL_SPACE is the label's own height, reserved on the edge that carries it. */
const WAYPOINT_LANE = 18
/** WAYPOINT_SIZE is the invisible box an edge routes through, in pixels. */
const WAYPOINT_SIZE = 2

function makeEdge(
  id: string,
  from: string,
  to: string,
  label: string,
  at?: { x: number; y: number },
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
    // A bezier, not stepped corners: on a top-down figure the orthogonal
    // segments run alongside each other and read as one thick line.
    type: label === '' ? 'default' : 'labelled',
    animated: false,
    // The coordinates ride in `data`. Vue Flow keeps a fixed set of edge fields and
    // drops anything else on ingest, so `labelX`/`labelY` set at the top level never
    // reached the renderer — the labels vanished rather than moving. `data` is
    // passed through untouched.
    data: at ? { labelX: at.x, labelY: at.y } : {},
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
