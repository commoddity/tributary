/**
 * Presentation for the research methods.
 *
 * A method's name is a slug because the loader keys files by it (`compare-sources`
 * is `compare-sources.md`), and it reached the page unchanged: a reader was asked
 * to choose between "literature-review" and "build-a-timeline", which read as
 * identifiers rather than as things you would want done.
 *
 * The two strings a method carries are different questions and are shown apart:
 * `description` is what the method does, `when_to_use` is why you would pick it
 * over the others.
 */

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

/**
 * METHOD_REWORK is the consequence of changing the method, shown under the
 * explanation.
 *
 * It is separate from the explanation because it answers a different question:
 * the first line says what a method is, this says what pressing it costs. A
 * reader who does not know the plan is rebuilt may not try, or may be surprised
 * when the questions change under them.
 */
export const METHOD_REWORK =
  'Switching methods reworks the plan: the questions are rewritten for the new method, so read them again before you start.'

/** METHOD_HINT labels the tooltip trigger. It is a link, so it stays short. */
export const METHOD_HINT = 'What each method does'
