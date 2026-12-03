export type CitationSegment =
  | { kind: 'markdown'; text: string }
  | { kind: 'marker'; n: number }

const markerPattern = /\[(\d+)\]/g

export function splitCitationMarkers(content: string): CitationSegment[] {
  const lines = content.split('\n')
  const segments: CitationSegment[] = []
  let inFence = false

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i] ?? ''
    const newline = i < lines.length - 1 ? '\n' : ''
    if (line.trim().startsWith('```')) {
      inFence = !inFence
      appendMarkdown(segments, line + newline)
      continue
    }
    if (inFence) {
      appendMarkdown(segments, line + newline)
      continue
    }
    appendScanned(segments, line)
    appendMarkdown(segments, newline)
  }

  return segments.filter((segment) => segment.kind !== 'markdown' || segment.text !== '')
}

function appendScanned(segments: CitationSegment[], line: string) {
  markerPattern.lastIndex = 0
  let cursor = 0
  for (const match of line.matchAll(markerPattern)) {
    const index = match.index ?? 0
    appendMarkdown(segments, line.slice(cursor, index))
    const digits = match[1]
    if (digits !== undefined) {
      segments.push({ kind: 'marker', n: Number(digits) })
    }
    cursor = index + match[0].length
  }
  appendMarkdown(segments, line.slice(cursor))
}

function appendMarkdown(segments: CitationSegment[], text: string) {
  if (text === '') {
    return
  }
  const last = segments[segments.length - 1]
  if (last?.kind === 'markdown') {
    last.text += text
    return
  }
  segments.push({ kind: 'markdown', text })
}

export function citationLabel(n: number, title?: string): string {
  const trimmed = title?.trim() ?? ''
  if (trimmed === '') {
    return `[${n}]`
  }
  return `[${n}] ${trimmed}`
}
