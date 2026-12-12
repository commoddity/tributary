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

describe('transcript fades', () => {
  it('has a rule for each edge of the transcript', () => {
    expect(oneRule('.plan-scroll-fade-down')).toContain('linear-gradient(to bottom')
    expect(oneRule('.plan-scroll-fade-up')).toContain('linear-gradient(to top')
  })

  /**
   * A blur turns the fade into a haze.
   *
   * Symptom the reader reported: text fading out at the bottom added a whitening effect.
   * Cause: `backdrop-filter: blur()` over near-white text on a dark page spreads the white
   * pixels outward, so the band reads grey instead of the page's own colour. The gradient
   * alone composites to `--background`, which is the fade that was asked for.
   */
  it('fades to the page colour without a blur or a mask', () => {
    for (const selector of ['.plan-scroll-fade-down', '.plan-scroll-fade-up']) {
      const rule = oneRule(selector)
      expect(rule).not.toContain('backdrop-filter')
      expect(rule).not.toContain('mask-image')
      // Both gradients end at the page's own colour, never a white or grey value.
      expect(rule).toContain('var(--background)')
    }
  })
})

/**
 * The feathered rule is a gradient too, so it is checked here for the same reason: its whole
 * point is how it composites, and jsdom would report none of it.
 */
describe('feathered rule', () => {
  it('fades out at both ends instead of stopping at a hard edge', () => {
    const rule = flat('.feathered-rule')
    expect(rule).toContain('linear-gradient(')
    expect(rule).toContain('to right,')
    // Transparent at each end, the border colour in the middle.
    expect(rule).toContain('transparent 0')
    expect(rule).toContain('transparent 100%')
    expect(rule).toContain('var(--border)')
  })

  /**
   * The fade length is bounded, not a percentage of the row.
   *
   * A percentage made the fade a quarter of the width at 72rem, which reads as a blur rather
   * than a rule; a fixed length looks the same on any column. `min()` keeps it from exceeding
   * a narrow container, where a fixed 4rem on each side would invert the gradient.
   */
  it('bounds the fade so it cannot exceed a narrow container', () => {
    const rule = flat('.feathered-rule')
    expect(rule).toContain('min(4rem, 15%)')
    expect(rule).toContain('calc(100% - min(4rem, 15%))')
  })
})
