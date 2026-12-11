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
