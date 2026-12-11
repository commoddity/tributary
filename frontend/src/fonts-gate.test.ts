import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

/**
 * The page appears in one step, and can never fail to appear.
 *
 * Every `font-display` value is a compromise on its own — measured on a cold cache,
 * `swap` re-laid the new-chat heading out 438px -> 387px while the reader watched. So
 * the page is held invisible until the faces are in hand, and these assertions pin the
 * three things that make that safe rather than another way to show nothing.
 */
const root = fileURLToPath(new URL('..', import.meta.url))
const html = readFileSync(`${root}index.html`, 'utf8')
const gate = readFileSync(`${root}public/fonts-gate.js`, 'utf8')

describe('the font gate', () => {
  it('starts closed in the markup, so it is shut before any stylesheet parses', () => {
    expect(html).toMatch(/<html[^>]*class="fonts-pending"/)
    expect(html).toContain('html.fonts-pending #app')
  })

  /**
   * A gate with no escape is a blank page. There are three independent escapes, and
   * the CSS one is the important one because it needs no JavaScript at all.
   */
  it('reveals on a timer even when no script runs', () => {
    const style = html.slice(html.indexOf('<style>'), html.indexOf('</style>'))
    expect(style).toContain('animation:')
    expect(style).toMatch(/fonts-gate-reveal/)
    // 3s, matching the script's own timeout.
    expect(style).toMatch(/3s forwards/)
  })

  it('reveals immediately when scripting is off', () => {
    expect(html).toContain('<noscript>')
    const noscript = html.slice(html.indexOf('<noscript>'), html.indexOf('</noscript>'))
    expect(noscript).toContain('opacity: 1')
  })

  /**
   * The reveal must wait for the app to paint something, not just for the fonts.
   * Removing the class onto an empty #app would trade a font flash for a blank frame.
   */
  it('waits for the app to render before revealing', () => {
    expect(gate).toContain('MutationObserver')
    expect(gate).toContain('childElementCount')
  })

  /**
   * `document.fonts.ready` resolves immediately when nothing has asked for a face, so
   * a gate built on it would open before the font request even started. `load()` is
   * the call that starts the request.
   *
   * Checked against the code with comments stripped: the comment above explains this
   * very trap, so a plain text search matches its own documentation.
   */
  it('requests the faces rather than waiting on fonts.ready', () => {
    const code = gate.replace(/\/\*[\s\S]*?\*\//g, '').replace(/^\s*\/\/.*$/gm, '')
    expect(code).toContain('document.fonts.load')
    expect(code).not.toContain('fonts.ready')
  })

  // A module is deferred, which would let the first paint happen before the gate runs.
  it('is a classic script, before the module', () => {
    const gateTag = html.indexOf('/fonts-gate.js')
    const moduleTag = html.indexOf('/src/main.ts')
    expect(gateTag).toBeGreaterThan(-1)
    expect(gateTag).toBeLessThan(moduleTag)
    const tag = html.slice(html.lastIndexOf('<script', gateTag), gateTag)
    expect(tag).not.toContain('type="module"')
  })
})
