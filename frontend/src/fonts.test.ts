import { readFileSync, existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

/**
 * The font files in `public/fonts/` are copies of the ones `@fontsource` installs.
 *
 * They are copied rather than referenced because `index.html` needs a stable URL to
 * preload: a path inside `node_modules` is rewritten to a hashed build filename in
 * production, so a hard-coded preload would 404 there and the font would arrive after
 * the first paint again. `public/` copies keep the path identical in dev and prod.
 *
 * The cost of a copy is that it can drift from the package it came from. That is what
 * this test refuses: bump `@fontsource`, forget to re-copy, and the app silently keeps
 * drawing the old face.
 */
const root = fileURLToPath(new URL('..', import.meta.url))
const publicDir = `${root}public/fonts`
const appDir = `${root}node_modules/@fontsource/aboreto/files`
const chivoDir = `${root}node_modules/@fontsource-variable/chivo/files`

/** pairs is one public copy and the package file it must equal. */
const pairs = [
  { copy: 'aboreto-latin-400-normal.woff2', source: `${appDir}/aboreto-latin-400-normal.woff2` },
  { copy: 'chivo-latin-wght-normal.woff2', source: `${chivoDir}/chivo-latin-wght-normal.woff2` },
  { copy: 'chivo-latin-wght-italic.woff2', source: `${chivoDir}/chivo-latin-wght-italic.woff2` },
]

describe('font files', () => {
  for (const p of pairs) {
    it(`${p.copy} matches the installed package`, () => {
      const copy = `${publicDir}/${p.copy}`
      expect(existsSync(copy), `${copy} is missing; copy it from ${p.source}`).toBe(true)
      expect(existsSync(p.source), `${p.source} is missing; is @fontsource installed?`).toBe(true)
      expect(
        readFileSync(copy).equals(readFileSync(p.source)),
        `${p.copy} has drifted from ${p.source}. Re-copy it from the installed package.`,
      ).toBe(true)
    })
  }

  /**
   * A preload whose URL no `@font-face` mentions downloads a file nothing uses, and a
   * face whose file is not preloaded arrives after the first paint. Both are silent, so
   * the two are tied together here: every preloaded font must be declared, and every
   * declared font must be preloaded — except the italic, which the start screen does
   * not draw and which is deliberately left out to keep the critical path short.
   */
  it('preloads exactly the files the first screen draws with', () => {
    const html = readFileSync(`${root}index.html`, 'utf8')
    const css = readFileSync(`${root}src/fonts.css`, 'utf8')

    const preloaded = [...html.matchAll(/rel="preload"[\s\S]*?href="([^"]+\.woff2)"/g)]
      .map((m) => m[1])
    const declared = [...css.matchAll(/url\('([^']+\.woff2)'\)/g)].map((m) => m[1])

    expect(preloaded.length).toBeGreaterThan(0)
    for (const href of preloaded) {
      // A stable `public/` path, never a hashed build filename.
      expect(href.startsWith('/fonts/'), `${href} is not a stable /fonts/ path`).toBe(true)
      expect(declared, `${href} is preloaded but no @font-face uses it`).toContain(href)
    }
    // The two faces the start screen renders in must be on the critical path.
    expect(preloaded).toContain('/fonts/aboreto-latin-400-normal.woff2')
    expect(preloaded).toContain('/fonts/chivo-latin-wght-normal.woff2')
  })
})
