import { readFileSync, existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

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
    // Every face the start screen draws with is on the critical path. The italic is
    // included because the first paragraph is wrapped in <em>: leaving it out is what
    // let that paragraph re-wrap from 95px to 68px after the page was already visible.
    expect(preloaded).toContain('/fonts/aboreto-latin-400-normal.woff2')
    expect(preloaded).toContain('/fonts/chivo-latin-wght-normal.woff2')
    expect(preloaded).toContain('/fonts/chivo-latin-wght-italic.woff2')
    // And nothing is declared that is not preloaded: a face outside the preload can
    // still arrive after first paint and move text.
    for (const src of declared) {
      expect(preloaded, `${src} is declared but not preloaded`).toContain(src)
    }
  })
})
