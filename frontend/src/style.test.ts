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

function oklchHex(value: string): string {
  const match = /oklch\(([\d.]+)\s+([\d.]+)\s+([\d.]+)/.exec(value)
  if (!match) return ''
  const [L, C, H] = [Number(match[1]), Number(match[2]), Number(match[3])]
  const rad = (H * Math.PI) / 180
  const a = C * Math.cos(rad)
  const b = C * Math.sin(rad)
  const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3
  const m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3
  const s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3
  const linear = [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ]
  return `#${linear
    .map((c) => {
      const encoded = c <= 0.0031308 ? 12.92 * c : 1.055 * c ** (1 / 2.4) - 0.055
      return Math.round(Math.min(1, Math.max(0, encoded)) * 255)
        .toString(16)
        .padStart(2, '0')
    })
    .join('')}`
}

function luminance(hex: string): number {
  const channels = [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16) / 255)
  const linear = channels.map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2]
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (hi + 0.05) / (lo + 0.05)
}

function token(block: string, name: string): string {
  return new RegExp(`${name}:\\s*([^;]+);`).exec(block)?.[1]?.trim() ?? ''
}

describe('theme contrast', () => {
  const root = css.slice(css.indexOf(':root {'), css.indexOf('}', css.indexOf(':root {')))
  const darkStart = css.indexOf('.dark {')
  const dark = css.slice(darkStart, css.indexOf('}', darkStart))

  it('keeps body and muted text at AA on the light background', () => {
    const bg = oklchHex(token(root, '--background'))
    expect(contrast(oklchHex(token(root, '--foreground')), bg)).toBeGreaterThanOrEqual(4.5)
    expect(contrast(oklchHex(token(root, '--muted-foreground')), bg)).toBeGreaterThanOrEqual(4.5)
  })

  it('keeps body and muted text at AA on the dark background', () => {
    const bg = oklchHex(token(dark, '--background'))
    expect(contrast(oklchHex(token(dark, '--foreground')), bg)).toBeGreaterThanOrEqual(4.5)
    expect(contrast(oklchHex(token(dark, '--muted-foreground')), bg)).toBeGreaterThanOrEqual(4.5)
  })
})
