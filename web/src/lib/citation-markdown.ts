import { citeHref } from './citation-context'

const fencePattern = /^\s*```/
const markerPattern = /\[(\d+)\]/g

/**
 * Turns [n] markers into markdown links the answer renderer swaps for chips.
 * Fenced code is left alone. One markdown pass means markers stay inline
 * instead of splitting the answer into separate blocks.
 */
export function linkCitationMarkers(content: string): string {
  const lines = content.split('\n')
  let inFence = false
  const out = lines.map((line) => {
    if (fencePattern.test(line)) {
      inFence = !inFence
      return line
    }
    if (inFence) {
      return line
    }
    return line.replace(markerPattern, (_match, digits: string) => `[${digits}](${citeHref(Number(digits))})`)
  })
  return out.join('\n')
}
