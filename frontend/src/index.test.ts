import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const html = readFileSync(fileURLToPath(new URL('../index.html', import.meta.url)), 'utf8')
const css = readFileSync(fileURLToPath(new URL('./style.css', import.meta.url)), 'utf8')

/** oneRule returns the declarations of a single-selector rule, or empty. */
function oneRule(selector: string): string {
  const start = css.indexOf(`${selector} {`)
  if (start < 0) return ''
  return css.slice(start, css.indexOf('}', start))
}

/** tokenValue reads a custom property's value, e.g. `--background`. */
function tokenValue(block: string, name: string): string {
  const match = new RegExp(`${name}:\\s*([^;]+);`).exec(block)
  return match?.[1]?.trim() ?? ''
}

/** oklchHex converts an `oklch(L C H)` token to the sRGB hex the inline style uses. */
function oklchHex(value: string): string {
  const match = /oklch\(([\d.]+)\s+([\d.]+)\s+([\d.]+)/.exec(value)
  if (!match) return ''
  const L = Number(match[1])
  const C = Number(match[2])
  const H = Number(match[3])
  if (!Number.isFinite(L) || !Number.isFinite(C) || !Number.isFinite(H)) return ''
  const rad = (H * Math.PI) / 180
  const a = C * Math.cos(rad)
  const b = C * Math.sin(rad)
  const l_ = L + 0.3963377774 * a + 0.2158037573 * b
  const m_ = L - 0.1055613458 * a - 0.0638541728 * b
  const s_ = L - 0.0894841775 * a - 1.291485548 * b
  const l = l_ ** 3
  const m = m_ ** 3
  const s = s_ ** 3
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

describe('first paint', () => {
  const root = oneRule(':root')
  const dark = (() => {
    const start = css.indexOf('.dark {')
    return css.slice(start, start + 600)
  })()

  it('paints the page background before any stylesheet loads', () => {
    expect(html).toContain('background-color')
    expect(html).toContain('html.dark')
    expect(html).toMatch(/@media \(prefers-color-scheme: dark\)/)
  })

  it('sets the theme class before the paint that reads it', () => {
    const script = html.indexOf('/theme.js')
    const style = html.indexOf('html.dark')
    expect(script).toBeGreaterThan(-1)
    expect(script).toBeLessThan(style)
    const tag = html.slice(html.lastIndexOf('<script', script), script)
    expect(tag).not.toContain('type="module"')
  })

  it('matches the light background token', () => {
    const want = oklchHex(tokenValue(root, '--background'))
    expect(want).not.toBe('')
    expect(html.toLowerCase()).toContain(want)
  })

  it('matches the dark background token', () => {
    const want = oklchHex(tokenValue(dark, '--background'))
    expect(want).not.toBe('')
    const inline = html.slice(html.indexOf('prefers-color-scheme: dark'))
    expect(inline.toLowerCase()).toContain(want)
  })

  it('declares the colour scheme so the browser canvas matches', () => {
    expect(html).toContain('color-scheme: light dark')
    expect(html).toContain('name="color-scheme"')
  })
})
