
import { SHIPPED_METHODS, shippedMethod } from './methods'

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
export const METHOD_HUES: Record<string, string> = Object.fromEntries(
  SHIPPED_METHODS.map((method) => [method.name, method.hue]),
)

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
export const METHOD_ORDER = SHIPPED_METHODS.map((method) => method.name)

/** orderMethods puts the shipped methods in reading order, then any others by name. */
export function orderMethods<T extends { name: string }>(methods: T[]): T[] {
  const rank = (name: string) => {
    const at = METHOD_ORDER.indexOf(name)
    return at >= 0 ? at : METHOD_ORDER.length
  }
  return [...methods].sort((a, b) => rank(a.name) - rank(b.name) || a.name.localeCompare(b.name))
}

/** methodShowsPlan is false for simple retrieval, which answers without a plan
 * checkpoint and never draws a Research plan row or card. */
export function methodShowsPlan(method?: string): boolean {
  return shippedMethod(method)?.showsPlan ?? true
}

/** METHOD_EXPLAINER is the hardcoded line above the dropdown, always visible. */
export const METHOD_EXPLAINER =
  'The method decides which passages the research looks for and what shape the report takes.'

export const METHOD_HINT = 'What each method does'
