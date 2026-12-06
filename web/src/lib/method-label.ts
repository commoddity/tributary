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

/**
 * methodHint is the tooltip's second line: why this method rather than another.
 *
 * It falls back to the description when the operator's file gives no
 * `when_to_use`, because one useful sentence beats an empty tooltip. Returns an
 * empty string only when the method carries neither, and the caller then shows
 * no tooltip at all rather than an empty one.
 */
export function methodHint(method: { description?: string; when_to_use?: string }): string {
  const when = (method.when_to_use ?? '').trim()
  if (when !== '') {
    return when
  }
  return (method.description ?? '').trim()
}

/** METHOD_CHANGER explains the control itself, shown once above the list. */
export const METHOD_CHANGER =
  'The method decides how the research is argued: which passages it goes looking for and what shape the report takes. Change it if the current plan asks the wrong kind of question — for example a survey where you wanted two sources set against each other.'
