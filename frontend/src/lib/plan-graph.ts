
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
  type: 'default' | 'labelled'
  animated: false
  markerEnd: { type: 'arrowclosed'; width: number; height: number; color: string }
  style: Record<string, string | number>
  labelStyle: Record<string, string>
  labelBgStyle: Record<string, string | number>
  labelBgPadding: [number, number]
  labelBgBorderRadius: number
  data?: {
    labelX?: number
    labelY?: number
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
export const NODE_HEIGHT = 44
const LINE_HEIGHT = 12
const TERM_LINE_HEIGHT = 14
const NODE_PADDING_Y = 9
/** Horizontal space between two nodes in one rank. */
const GAP_X = 44
const RANK_GAP = 46
/** Space between the rows of a rank that wrapped. */
const ROW_GAP = 12
const PADDING = 8

/** Approximate characters per line at NODE_WIDTH, for each font size. */
const TERM_CHARS = 21
const GLOSS_CHARS = 29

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

export function nodeHeightFor(term: string, gloss: string): number {
  const termLines = wrapText(term, TERM_CHARS).length
  const glossLines = gloss === '' ? 0 : wrapText(gloss, GLOSS_CHARS).length
  const raw = NODE_PADDING_Y + termLines * TERM_LINE_HEIGHT + glossLines * LINE_HEIGHT
  return Math.max(NODE_HEIGHT, Math.min(MAX_NODE_HEIGHT, raw))
}

export function hasResolvableEdges(concepts: PlanConcept[], relations: PlanRelation[]): boolean {
  if (relations.length === 0) return false
  const ids = new Set(concepts.map((c) => c.id).filter((id): id is string => !!id && id !== ''))
  return relations.some((r) => ids.has(r.from) && ids.has(r.to))
}

type Link = { from: string; to: string }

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
  // No rank exceeds the idea count, so this bound ends the walk where a cycle would repeat.
  const rankLimit = ids.length
  while (queue.length > 0) {
    const { id, d } = queue.shift()!
    const known = depth.get(id)
    if (known !== undefined && known >= d) continue
    depth.set(id, d)
    if (d + 1 >= rankLimit) continue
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
    scored.sort((a, b) => (a.key === b.key ? a.at - b.at : a.key - b.key))
    return scored.map((item) => item.id)
  }

  const indexOf = (rank: string[]): Map<string, number> => {
    const index = new Map<string, number>()
    rank.forEach((id, at) => index.set(id, at))
    return index
  }

  const ordered = ranks.map((rank) => rank.slice())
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
  const columnOf = new Map<string, number>()
  for (let row = 0; row < rowCount; row++) {
    // Counts, not a set: a parent's column is only "taken" for the purpose of
    // pushing a sibling, and the check needs to know how many children already
    // took it.
    const used = new Map<number, number>()
    for (const id of members[row] ?? []) {
      const parents = (predsOf.get(id) ?? []).filter((parent) => columnOf.has(parent))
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
      const xs = rowIDs.map((id) => {
        const column = columnOf.get(id) ?? 0
        return PADDING + column * (NODE_WIDTH + GAP_X)
      })
      rowIDs.forEach((id, at) => {
        const node = byId.get(id)!
        const height = heights.get(id)!
        const x = xs[at]!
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

  const crossesABox = (fromID: string, toID: string, left: number, right: number) => {
    const from = boxOf.get(fromID)
    const to = boxOf.get(toID)
    const top = from ? from.bottom : 0
    const bottomY = to ? to.top : 0
    for (const [id, box] of boxOf) {
      if (id === fromID || id === toID) continue
      if (right < box.left || left > box.right) continue
      const overlapsCorridor = box.bottom > top && box.top < bottomY
      if (!overlapsCorridor) continue
      return true
    }
    return false
  }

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

  const nearestChannel = (
    left: number,
    right: number,
    from: { left: number; right: number },
    to: { left: number; right: number },
  ): number => {
    if (channels.length === 0) {
      return PADDING / 2
    }
    const want = (left + right) / 2
    let best = channels[0]!.x
    let bestDistance = Infinity
    for (const channel of channels) {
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
  const boxes = nodes
    .filter((node) => node.type === 'plan')
    .map((node) => ({
      left: node.position.x,
      right: node.position.x + node.width,
      top: node.position.y,
      bottom: node.position.y + node.height,
    }))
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

/** GUTTER_MIN_WIDTH is the narrowest strip a routed edge may travel down. */
const GUTTER_MIN_WIDTH = 14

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
    type: 'labelled',
    animated: false,
    data: at
      ? { labelX: at.x, labelY: at.y, ...(route ? { gutterX: route.gutterX, direction: route.direction } : {}) }
      : {},
    markerEnd: { type: 'arrowclosed', width: 16, height: 16, color: '#64748b' },
    style: { stroke: 'var(--plan-edge, #64748b)', strokeWidth: '1.4' },
    // The connector word is deliberately a different colour from the node text,
    // so "determines" reads as a relation and "inflation" reads as a thing.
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
