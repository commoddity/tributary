export type DiagramDirection = 'DOWN' | 'RIGHT'

export type DiagramNodeInput = {
  id: string
  width: number
  height: number
}

export type DiagramEdgeInput = {
  id: string
  source: string
  target: string
  label?: string
  labelWidth?: number
  labelHeight?: number
}

export type DiagramInput = {
  nodes: DiagramNodeInput[]
  edges: DiagramEdgeInput[]
  direction?: DiagramDirection
}

export type DiagramPoint = { x: number; y: number }

export type DiagramRect = { x: number; y: number; width: number; height: number }

export type DiagramNode = {
  id: string
  x: number
  y: number
  width: number
  height: number
}

export type DiagramEdge = {
  id: string
  source: string
  target: string
  label: string
  points: DiagramPoint[]
  labelRect: DiagramRect | null
}

export type DiagramLayout = {
  nodes: DiagramNode[]
  edges: DiagramEdge[]
  width: number
  height: number
}

const SPACING = {
  'elk.algorithm': 'layered',
  'elk.edgeRouting': 'ORTHOGONAL',
  'elk.layered.spacing.nodeNodeBetweenLayers': '44',
  'elk.layered.spacing.nodeNode': '28',
  'elk.spacing.edgeNode': '16',
  'elk.spacing.edgeEdge': '12',
  'elk.spacing.edgeLabel': '6',
  'elk.edgeLabels.inline': 'true',
  'elk.layered.edgeLabels.placement': 'CENTER',
  'elk.layered.considerModelOrder.strategy': 'NODES_AND_EDGES',
} as const

type ElkPoint = { x?: number; y?: number }

type ElkSection = {
  startPoint?: ElkPoint
  bendPoints?: ElkPoint[]
  endPoint?: ElkPoint
}

type ElkLabel = {
  id?: string
  text?: string
  x?: number
  y?: number
  width?: number
  height?: number
}

type ElkEdge = {
  id: string
  sources: string[]
  targets: string[]
  sections?: ElkSection[]
  labels?: ElkLabel[]
}

type ElkNode = {
  id: string
  x?: number
  y?: number
  width?: number
  height?: number
  children?: ElkNode[]
  edges?: ElkEdge[]
}

type ElkModule = {
  layout: (graph: unknown) => Promise<ElkNode>
}

let elkPromise: Promise<ElkModule> | null = null

async function getElk(): Promise<ElkModule> {
  if (!elkPromise) {
    elkPromise = import('elkjs/lib/elk.bundled.js').then((mod) => {
      const Ctor = (mod as unknown as { default: new () => ElkModule }).default
      return new Ctor()
    })
  }
  return elkPromise
}

export async function layoutDiagram(input: DiagramInput): Promise<DiagramLayout> {
  if (input.nodes.length === 0) {
    return { nodes: [], edges: [], width: 0, height: 0 }
  }
  const elk = await getElk()
  const graph = {
    id: 'root',
    layoutOptions: {
      ...SPACING,
      'elk.direction': input.direction ?? 'DOWN',
      'elk.padding': '[top=8,left=8,bottom=8,right=8]',
    },
    children: input.nodes.map((node) => ({
      id: node.id,
      width: node.width,
      height: node.height,
    })),
    edges: input.edges.map((edge) => ({
      id: edge.id,
      sources: [edge.source],
      targets: [edge.target],
      labels: edge.label
        ? [{
            id: `${edge.id}-label`,
            text: edge.label,
            width: edge.labelWidth ?? estimatedLabelWidth(edge.label),
            height: edge.labelHeight ?? 14,
          }]
        : [],
    })),
  }
  const laid = await elk.layout(graph)
  const nodes: DiagramNode[] = (laid.children ?? []).map((child) => ({
    id: child.id,
    x: child.x ?? 0,
    y: child.y ?? 0,
    width: child.width ?? 0,
    height: child.height ?? 0,
  }))
  const edges: DiagramEdge[] = (laid.edges ?? []).map((edge) => {
    const points: DiagramPoint[] = []
    for (const section of edge.sections ?? []) {
      if (section.startPoint) {
        points.push({ x: section.startPoint.x ?? 0, y: section.startPoint.y ?? 0 })
      }
      for (const bend of section.bendPoints ?? []) {
        points.push({ x: bend.x ?? 0, y: bend.y ?? 0 })
      }
      if (section.endPoint) {
        points.push({ x: section.endPoint.x ?? 0, y: section.endPoint.y ?? 0 })
      }
    }
    const label = edge.labels?.[0]
    const labelRect = label
      ? {
          x: label.x ?? 0,
          y: label.y ?? 0,
          width: label.width ?? estimatedLabelWidth(label.text ?? ''),
          height: label.height ?? 14,
        }
      : null
    return {
      id: edge.id,
      source: edge.sources[0] ?? '',
      target: edge.targets[0] ?? '',
      label: label?.text ?? '',
      points,
      labelRect,
    }
  })
  return {
    nodes,
    edges,
    width: laid.width ?? Math.max(0, ...nodes.map((n) => n.x + n.width)),
    height: laid.height ?? Math.max(0, ...nodes.map((n) => n.y + n.height)),
  }
}

export function estimatedLabelWidth(label: string): number {
  return Math.max(16, Math.round(label.length * 5.4) + 8)
}

export function estimateNodeSize(term: string, gloss: string): { width: number; height: number } {
  const width = 152
  const lineHeight = 12
  const termLine = 14
  const padding = 18
  const termLines = wrapLines(term, 21).length
  const glossLines = gloss === '' ? 0 : wrapLines(gloss, 29).length
  const raw = padding + termLines * termLine + glossLines * lineHeight
  return { width, height: Math.max(44, Math.min(88, raw)) }
}

export function wrapLines(text: string, max: number): string[] {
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

export type GenericDiagramNode = {
  id: string
  title: string
  gloss: string
  detail: string
  width: number
  height: number
}

export type GenericDiagramEdge = {
  id: string
  source: string
  target: string
  label: string
  detail: string
}

export type GenericDiagramInput = {
  nodes: GenericDiagramNode[]
  edges: GenericDiagramEdge[]
  direction?: DiagramDirection
}
