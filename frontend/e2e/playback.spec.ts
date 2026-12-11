import { readFileSync } from 'node:fs'

import { expect, test, type Page, type Route } from '@playwright/test'

const toneWav = readFileSync(new URL('./media/tone.wav', import.meta.url))
const toneWebm = readFileSync(new URL('./media/tone.webm', import.meta.url))

async function fulfillMedia(route: Route, body: Buffer, contentType: string) {
  const range = route.request().headers().range
  if (range) {
    const match = /^bytes=(\d+)-(\d*)$/.exec(range)
    if (!match) {
      await route.fulfill({ status: 416, body: '' })
      return
    }
    const start = Number(match[1])
    const end = match[2] === '' ? body.length - 1 : Number(match[2])
    const slice = body.subarray(start, end + 1)
    await route.fulfill({
      status: 206,
      contentType,
      headers: {
        'accept-ranges': 'bytes',
        'content-range': `bytes ${start}-${end}/${body.length}`,
        'content-length': String(slice.length),
      },
      body: slice,
    })
    return
  }
  await route.fulfill({
    status: 200,
    contentType,
    headers: {
      'accept-ranges': 'bytes',
      'content-length': String(body.length),
    },
    body,
  })
}

const stubHtml = `<!DOCTYPE html>
<script>
  window.__cmds = []
  window.addEventListener('message', (event) => {
    window.__cmds.push(String(event.data))
    parent.postMessage(JSON.stringify({ event: 'onReady', id: 1 }), '*')
  })
</script>
`

const forbiddenHosts = new Set(['youtube.com', 'www.youtube.com', 'googlevideo.com'])

test.use({ viewport: { width: 800, height: 600 } })

type DocumentBody = {
  id: number
  title: string
  kind: string
  authors: string[]
  source: { id: string; name: string }
  published_at: string
  language: string
  canonical_url: string
  media_url: string
}

type CitationBody = {
  n: number
  quote: string
  title: string
  source: string
  kind: string
  document_id: number
  chunk_id: number
  locator: {
    section_path?: string[]
    char_start?: number
    char_end?: number
    start_ms?: number
  }
}

function baseDocument(kind: string, mediaURL: string, canonicalURL: string): DocumentBody {
  return {
    id: 42,
    title: 'River Notes',
    kind,
    authors: [],
    source: { id: 'pg-1', name: 'Public Domain Shelf' },
    published_at: '1912-01-01T00:00:00Z',
    language: 'en',
    canonical_url: canonicalURL,
    media_url: mediaURL,
  }
}

function citedText(): { text: string; charStart: number; charEnd: number } {
  const text = `${Array.from({ length: 80 }, () => 'padding line of text').join('\n')}\nCITED token here\n`
  const charStart = text.indexOf('CITED')
  return { text, charStart, charEnd: charStart + 'CITED'.length }
}

function sse(events: { event: string; data: string }[]): string {
  return events.map((frame) => `event: ${frame.event}\ndata: ${frame.data}\n\n`).join('')
}

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
}

/**
 * fulfillOIDC answers the three auth-server calls the sign-in flow makes, so a
 * browser proof can reach the chat without a real identity provider.
 *
 * The access token is a well-formed unsigned JWT: the e2e API stubs never
 * verify it, and the app only checks that it exists and carries an expiry. The
 * id_token must echo the nonce from the authorize request — the app rejects a
 * callback whose nonce does not match, which is the replay guard.
 */
async function fulfillOIDC(route: Route, url: URL) {
  if (url.pathname === '/.well-known/openid-configuration') {
    await route.fulfill(json({
      issuer: 'https://auth.example.test/',
      authorization_endpoint: 'https://auth.example.test/authorize',
      token_endpoint: 'https://auth.example.test/oauth/token',
      jwks_uri: 'https://auth.example.test/.well-known/jwks.json',
      end_session_endpoint: 'https://auth.example.test/logout',
    }))
    return
  }
  if (url.pathname === '/oauth/token') {
    await route.fulfill(json({
      access_token: e2eJWT({}),
      token_type: 'Bearer',
      expires_in: 3600,
      refresh_token: 'e2e-refresh',
      id_token: e2eJWT({ nonce: pendingNonce }),
    }))
    return
  }
  if (url.pathname === '/authorize') {
    pendingNonce = url.searchParams.get('nonce') ?? ''
    const state = url.searchParams.get('state') ?? ''
    const redirect = url.searchParams.get('redirect_uri') ?? ''
    const target = new URL(redirect)
    target.searchParams.set('code', 'e2e-code')
    target.searchParams.set('state', state)
    await route.fulfill({ status: 302, headers: { location: target.toString() }, body: '' })
    return
  }
  await route.fulfill(json({}))
}

/** The nonce the app sent, echoed back in the id_token. */
let pendingNonce = ''

/** e2eJWT builds an unsigned JWT with a far-future expiry. */
function e2eJWT(extra: Record<string, unknown>): string {
  const enc = (v: unknown) => Buffer.from(JSON.stringify(v)).toString('base64url')
  const exp = Math.floor(Date.now() / 1000) + 3600
  return `${enc({ alg: 'none', typ: 'JWT' })}.${enc({
    sub: 'auth0|e2e',
    aud: 'https://api.example.test',
    iss: 'https://auth.example.test/',
    exp,
    permissions: ['chat:use'],
    ...extra,
  })}.`
}

async function fulfillApi(route: Route, citation: CitationBody, document: DocumentBody, text: string) {
  const url = new URL(route.request().url())
  const path = url.pathname
  if (path === '/v1/auth/config') {
    // Without this the app renders "Sign-in is not configured" and never mounts
    // the chat, so every browser proof needs a session.
    await route.fulfill(json({
      issuer: 'https://auth.example.test/',
      client_id: 'tributary-web',
      audience: 'https://api.example.test',
      redirect_uri: 'http://127.0.0.1:4173/callback',
      logout_redirect_uri: 'http://127.0.0.1:4173/',
    }))
    return
  }
  if (path === '/v1/runtime') {
    await route.fulfill(json({
      chat: { mode: 'live', provider: 'stub', model: 'stub', ready: true },
    }))
    return
  }
  if (path === '/v1/facets') {
    await route.fulfill(json({
      topics: [],
      sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }],
      kinds: [{ kind: 'book', count: 1 }],
      dates: [],
      counts: { documents: 1 },
    }))
    return
  }
  if (path === '/v1/conversations') {
    await route.fulfill(json({
      conversations: [{ id: 'abc', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z' }],
    }))
    return
  }
  if (path === '/v1/chat') {
    // Unused by the UI since F07 removed the Chat mode, but left stubbed so a
    // stray call does not 404 into a confusing failure.
    await route.fulfill({
      status: 200,
      contentType: 'text/event-stream',
      body: sse([
        { event: 'token', data: '{"text":"See [1]."}' },
        { event: 'citation', data: JSON.stringify(citation) },
        { event: 'done', data: '{}' },
      ]),
    })
    return
  }
  // Research is the only path. A question creates a job whose thread already
  // holds a finished report, so the citation chip a playback test needs is on
  // the page.
  if (path === '/v1/research') {
    await route.fulfill(json({
      id: 'job-1', question: 'hello', state: 'done', method: 'literature-review',
      conversation_id: 'abc', plan_revision: 1, plan: {},
    }))
    return
  }
  if (path === '/v1/research/job-1/events') {
    await route.fulfill({
      status: 200,
      contentType: 'text/event-stream',
      body: sse([{ event: 'status', data: '{"state":"done"}' }, { event: 'done', data: '{}' }]),
    })
    return
  }
  if (path === '/v1/research/methods') {
    await route.fulfill(json({ methods: [{ name: 'literature-review' }] }))
    return
  }
  if (path === '/v1/conversations/abc') {
    await route.fulfill(json({
      id: 'abc', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-02T00:00:00Z',
      messages: [
        { id: 'm1', role: 'user', content: 'hello', created_at: '2026-01-01T00:00:00Z', kind: 'chat' },
        {
          id: 'm2', role: 'assistant', content: 'See [1].', created_at: '2026-01-01T00:00:01Z',
          kind: 'chat', citations: [citation],
        },
      ],
    }))
    return
  }
  if (path === '/v1/documents/42') {
    await route.fulfill(json(document))
    return
  }
  if (path === '/v1/documents/42/content') {
    await route.fulfill(json({
      document_id: 42,
      section: ['Part I'],
      offset: 0,
      text,
      truncated: false,
      deep_link: 'https://example.com/river',
    }))
    return
  }
  await route.fulfill(json({}))
}

/**
 * signIn completes the stubbed authorization-code flow, leaving the app on the
 * chat view with a token in memory. The access token lives only in memory, so
 * there is no shortcut: the redirect has to happen.
 */
async function signIn(page: Page) {
  const button = page.getByRole('button', { name: 'Sign in' })
  if (await button.isVisible().catch(() => false)) {
    await button.click()
    await page.waitForURL('**/?*', { timeout: 15000 }).catch(() => {})
  }
  // The composer's hint now names the thread's state, so it is not always the
  // empty-thread wording. Wait for the textarea itself: this helper is about
  // finishing sign-in, not about which hint the composer happens to show.
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15000 })
}

async function openSource(page: Page, citation: CitationBody, document: DocumentBody, text: string) {
  const forbidden: string[] = []
  const seen: string[] = []
  await page.route('**/*', async (route) => {
    const url = new URL(route.request().url())
    seen.push(url.href)
    const host = url.hostname
    if (forbiddenHosts.has(host)) {
      forbidden.push(url.href)
      await route.abort()
      return
    }
    if (host === 'auth.example.test') {
      await fulfillOIDC(route, url)
      return
    }
    if (host !== '127.0.0.1' && host !== 'www.youtube-nocookie.com') {
      forbidden.push(url.href)
      await route.abort()
      return
    }
    if (host === 'www.youtube-nocookie.com') {
      await route.fulfill({ status: 200, contentType: 'text/html', body: stubHtml })
      return
    }
    if (url.pathname === '/e2e/tone.wav') {
      await fulfillMedia(route, toneWav, 'audio/wav')
      return
    }
    if (url.pathname === '/e2e/tone.webm') {
      await fulfillMedia(route, toneWebm, 'video/webm')
      return
    }
    if (url.pathname.startsWith('/v1/')) {
      await fulfillApi(route, citation, document, text)
      return
    }
    await route.continue()
  })
  await page.goto('/')
  await signIn(page)
  // Anchored on structure, not copy: the placeholder differs between the start screen and a
  // thread, so a spec keyed to one of them breaks the moment either wording changes.
  await page.locator('textarea[name="message"]').fill('hello')
  // On a new chat the submit is the start screen's own button, which reads "Start research".
  await page.getByTestId('start-research').click()
  // The chip reads as a bare number; its accessible name still carries the work,
  // so a screen-reader user knows what [1] points at before opening it. The pane
  // is behind the popover's explicit "Show in context" action.
  // The passage request starts when the popover opens. Register the waiter
  // first: on a slow runner the card is positioned while it is still short,
  // then the chapter arrives and the action row drops below this 800×600
  // viewport. A click in that window fails even with `force`, because `force`
  // does not skip the viewport check.
  const passage = page.waitForResponse(
    (res) => res.url().includes('/v1/documents/') && res.url().includes('/content') && res.ok(),
  )
  await page.getByRole('button', { name: /Citation \[1\]/ }).click()
  await passage
  // `force` here is deliberate, and the one place in these specs it is used.
  //
  // The popover's actions row animates in with a zoom, and the transform on its
  // subtree means the button's box keeps changing fractionally, so Playwright's
  // "stable" check never settles and the click times out — it does not fail, it
  // hangs, which is why this took a trace to see.
  //
  // The assertions around it keep the click honest: the popover must already be
  // open (its close button is focused above), the action must be visible,
  // enabled, and inside the viewport before the click, and the panel is asserted
  // afterwards. What `force` skips is only the stability wait.
  const action = page.getByRole('button', { name: 'Show in context' })
  await expect(action).toBeVisible()
  await expect(action).toBeEnabled()
  await expect(action).toBeInViewport()
  await action.click({ force: true })
  await expect(page.locator('aside[aria-label="Source"]')).toBeVisible()
  return { forbidden, seen }
}

test('highlight is in view', async ({ page }) => {
  const passage = citedText()
  const { forbidden } = await openSource(
    page,
    {
      n: 1,
      quote: 'quoted span',
      title: 'River Notes',
      source: 'pg-1',
      kind: 'book',
      document_id: 42,
      chunk_id: 9,
      locator: { section_path: ['Part I'], char_start: passage.charStart, char_end: passage.charEnd },
    },
    baseDocument('book', '', 'https://example.com/river'),
    passage.text,
  )
  const mark = page.locator('mark')
  await expect(mark).toHaveText('CITED')
  await expect(mark).toBeInViewport()
  expect(forbidden).toEqual([])
})

function nearOne(page: Page, selector: 'audio' | 'video') {
  return expect.poll(async () => {
    const current = await page.locator(selector).evaluate((el) => (el as HTMLMediaElement).currentTime)
    return Math.abs(current - 1)
  }).toBeLessThanOrEqual(0.05)
}

test('audio seeks to the cited second', async ({ page }) => {
  const { forbidden, seen } = await openSource(
    page,
    {
      n: 1,
      quote: 'quoted span',
      title: 'River Notes',
      source: 'pg-1',
      kind: 'podcast_episode',
      document_id: 42,
      chunk_id: 9,
      locator: { start_ms: 1000 },
    },
    baseDocument('podcast_episode', 'http://127.0.0.1:4173/e2e/tone.wav', 'https://example.com/river'),
    'alpha beta gamma',
  )
  await nearOne(page, 'audio')
  expect(seen.some((url) => url.includes('gutenberg.org'))).toBe(false)
  expect(forbidden).toEqual([])
})

test('video seeks to the cited second', async ({ page }) => {
  const { forbidden } = await openSource(
    page,
    {
      n: 1,
      quote: 'quoted span',
      title: 'River Notes',
      source: 'pg-1',
      kind: 'video',
      document_id: 42,
      chunk_id: 9,
      locator: { start_ms: 1000 },
    },
    baseDocument('video', 'http://127.0.0.1:4173/e2e/tone.webm', 'https://example.com/river'),
    'alpha beta gamma',
  )
  await nearOne(page, 'video')
  expect(forbidden).toEqual([])
})

test('youtube iframe seeks without a live call', async ({ page }) => {
  const { forbidden } = await openSource(
    page,
    {
      n: 1,
      quote: 'quoted span',
      title: 'River Notes',
      source: 'pg-1',
      kind: 'video',
      document_id: 42,
      chunk_id: 9,
      locator: { start_ms: 45000 },
    },
    baseDocument('video', 'https://www.youtube.com/watch?v=e2eProofVid', 'https://example.com/river'),
    'alpha beta gamma',
  )
  const frame = page.locator('iframe[title="Video"]')
  await expect(frame).toHaveAttribute('src', /https:\/\/www\.youtube-nocookie\.com\/embed\/e2eProofVid/)
  const src = await frame.getAttribute('src')
  expect(src).toContain('enablejsapi=1')
  expect(src).toContain('start=45')
  const player = page.frameLocator('iframe[title="Video"]')
  const commands = () => player.locator('html').evaluate(() => {
    return (window as unknown as { __cmds?: string[] }).__cmds ?? []
  })
  await expect.poll(commands).toEqual(expect.arrayContaining([expect.stringMatching(/"func":"seekTo"/)]))
  const cmds = await commands()
  expect(cmds.some((cmd) => cmd.includes('"func":"seekTo"') && cmd.includes('45'))).toBe(true)
  expect(await page.content()).not.toContain('iframe_api')
  expect(forbidden).toEqual([])
})
