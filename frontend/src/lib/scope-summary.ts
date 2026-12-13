import { kindLabel } from './kind-label'
import { methodLabel } from './method-label'

/** ScopeChoice is the saved answer to the research setup, in the shape the summary names. */
export type ScopeChoice = {
  method: string
  /** selectedKinds are the kinds the reader kept on. */
  selectedKinds: string[]
  /** offerableKinds are the kinds the library actually holds, so the default can be named. */
  offerableKinds: string[]
  includeNews: boolean
  works: string[]
}

/** scopeSummary names in one line what a question will read, omitting every default. */
export function scopeSummary(choice: ScopeChoice): string {
  const parts: string[] = []
  if (choice.method !== '') {
    parts.push(methodLabel(choice.method))
  }
  const held = choice.selectedKinds.filter((kind) => choice.offerableKinds.includes(kind))
  if (choice.offerableKinds.length > 0 && held.length !== choice.offerableKinds.length) {
    const labels = held.map(kindLabel)
    if (labels.length === 0) {
      parts.push('No media types')
    } else if (labels.length === 1) {
      parts.push(`${labels[0]} only`)
    } else {
      parts.push(labels.join(', '))
    }
  }
  if (!choice.includeNews) {
    parts.push('News excluded')
  }
  if (choice.works.length === 1) {
    parts.push('1 work')
  } else if (choice.works.length > 1) {
    parts.push(`${choice.works.length} works`)
  }
  return parts.join(', ')
}
