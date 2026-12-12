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

/** oklchHex converts a neutral `oklch(L 0 0)` to the sRGB hex the inline style uses. */
function oklchHex(value: string): string {
  const L = Number(/oklch\(([\d.]+)/.exec(value)?.[1])
  if (!Number.isFinite(L)) return ''
  // With a = b = 0 the CSS Color 4 matrices collapse: every channel is L³.
  const linear = L ** 3
  const encoded = linear <= 0.0031308 ? 12.92 * linear : 1.055 * linear ** (1 / 2.4) - 0.055
  const channel = Math.round(Math.min(1, Math.max(0, encoded)) * 255)
  return `#${channel.toString(16).padStart(2, '0').repeat(3)}`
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
