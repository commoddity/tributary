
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

/** METHOD_EXPLAINER is the hardcoded line above the dropdown, always visible. */
export const METHOD_EXPLAINER =
  'The method decides which passages the research looks for and what shape the report takes.'

export const METHOD_HINT = 'What each method does'
