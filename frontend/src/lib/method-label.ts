
/** methodLabel turns a slug into the phrase a reader expects. */
export function methodLabel(name: string): string {
  const words = name
    .trim()
    .split(/[-_\s]+/)
    .filter((word) => word !== '')
  if (words.length === 0) {
    return name
  }
  return words
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}

/**
 * METHOD_HUES gives each method its token suffix, the one hue it wears wherever it
 * appears: the dock's chip, the method control, the examples' own segments.
 */
export const METHOD_HUES: Record<string, string> = {
  'literature-review': 'survey',
  'compare-sources': 'compare',
  'build-a-timeline': 'timeline',
  'simple-retrieval': 'retrieval',
}

/** methodTint is a method's filled colour, or undefined for a method with no hue of its
 * own: an unknown method reads as the neutral control rather than inventing a fourth. */
export function methodTint(name: string): Record<string, string> | undefined {
  const hue = METHOD_HUES[name]
  if (hue === undefined) return undefined
  return {
    background: `var(--method-${hue})`,
    'border-color': `var(--method-${hue}-border)`,
    color: `var(--method-${hue}-text)`,
  }
}

/**
 * METHOD_ORDER is the sequence the four shipped methods are offered in. The
 * server lists them alphabetically, which puts the default last.
 */
export const METHOD_ORDER = ['simple-retrieval', 'literature-review', 'compare-sources', 'build-a-timeline']

/** orderMethods puts the shipped methods in reading order, then any others by name. */
export function orderMethods<T extends { name: string }>(methods: T[]): T[] {
  const rank = (name: string) => {
    const at = METHOD_ORDER.indexOf(name)
    return at >= 0 ? at : METHOD_ORDER.length
  }
  return [...methods].sort((a, b) => rank(a.name) - rank(b.name) || a.name.localeCompare(b.name))
}

/** METHOD_EXPLAINER is the hardcoded line above the dropdown, always visible. */
export const METHOD_EXPLAINER =
  'The method decides which passages the research looks for and what shape the report takes.'

export const METHOD_HINT = 'What each method does'
