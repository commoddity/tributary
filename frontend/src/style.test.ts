import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

/**
 * The transcript fades are a compositing effect, not layout, so jsdom cannot compute
 * them and a rendered assertion would prove nothing. They are checked at the source.
 */
const css = readFileSync(fileURLToPath(new URL('./style.css', import.meta.url)), 'utf8')

/** oneRule returns the declarations of a single-selector rule, or empty. */
function oneRule(selector: string): string {
  const start = css.indexOf(`${selector} {`)
  if (start < 0) return ''
  const end = css.indexOf('}', start)
  return css.slice(start, end)
}

/** flat collapses a rule's whitespace, so a multi-line declaration can be matched. */
function flat(selector: string): string {
  return oneRule(selector).replace(/\s+/g, ' ')
}

/** ruleStartingAt returns the block whose selector list begins with `marker`, which a rule
 * with several comma-separated selectors cannot be found by with `oneRule`. */
function ruleStartingAt(marker: string): string {
  const start = css.indexOf(marker)
  if (start < 0) return ''
  const end = css.indexOf('}', start)
  return css.slice(start, end)
}

describe('transcript fades', () => {
  it('has a rule for each edge of the transcript', () => {
    expect(oneRule('.plan-scroll-fade-down')).toContain('linear-gradient(to bottom')
    expect(oneRule('.plan-scroll-fade-up')).toContain('linear-gradient(to top')
  })

  it('fades to the page colour without a blur or a mask', () => {
    for (const selector of ['.plan-scroll-fade-down', '.plan-scroll-fade-up']) {
      const rule = oneRule(selector)
      expect(rule).not.toContain('backdrop-filter')
      expect(rule).not.toContain('mask-image')
      expect(rule).toContain('var(--background)')
    }
  })
})

/**
 * The feathered rule is a gradient too, so it is checked here for the same reason: its whole
 * point is how it composites, and jsdom would report none of it.
 */
describe('feathered rule', () => {  it('fades out at both ends instead of stopping at a hard edge', () => {
    const rule = flat('.feathered-rule')
    expect(rule).toContain('linear-gradient(')
    expect(rule).toContain('to right,')
    expect(rule).toContain('transparent 0')
    expect(rule).toContain('transparent 100%')
    expect(rule).toContain('var(--border)')
  })

  it('bounds the fade so it cannot exceed a narrow container', () => {
    const rule = flat('.feathered-rule')
    expect(rule).toContain('min(4rem, 15%)')
    expect(rule).toContain('calc(100% - min(4rem, 15%))')
  })
})

/**
 * Enforced in CSS rather than by convention: a `font-display` utility outranks an element
 * selector, which is how the wordmark face reached the Stop button.
 */
describe('buttons never carry the display face', () => {
  const rule = ruleStartingAt('button,\n  button *,').replace(/\s+/g, ' ')

  it('sets a button and everything inside it in the body face', () => {
    expect(rule).toContain('font-family: var(--font-sans)')
    expect(rule).toContain('!important')
  })

  it('covers the roles that render as buttons without being one', () => {
    for (const selector of ['[role=\'button\']', '[role=\'radio\']', '[role=\'tab\']']) {
      expect(css).toContain(selector)
    }
  })
})

describe('action colours', () => {
  it('has a deep stop colour distinct from the bright destructive one', () => {
    expect(css).toContain('--stop:')
    expect(css).toContain('--start:')
    expect(css).toContain('--color-stop: var(--stop)')
    expect(css).toContain('--color-start: var(--start)')
  })
})
