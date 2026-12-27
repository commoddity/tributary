import { expect, test, type Locator, type Page, type Route } from '@playwright/test'

function json(body: unknown) {
  return { status: 200, contentType: 'application/json', body: JSON.stringify(body) }
}

/** OKLCH is what the theme tokens compute to, not rgb(), so lightness and chroma are read
 * directly. */
const OKLCH = /oklch\(([\d.]+)\s+([\d.]+)\s+([\d.]+)/
/** DEEP_MAX_LIGHTNESS keeps "deep" from being satisfied by a bright tint. */
const DEEP_MAX_LIGHTNESS = 0.55
/** COLOURED_MIN_CHROMA separates a colour from a grey of the same lightness. */
const COLOURED_MIN_CHROMA = 0.1
/** RED_HUE_MIN and RED_HUE_MAX bound the red arc. */
const RED_HUE_MIN = 15
const RED_HUE_MAX = 40

const questions = [
  'How does a one-party state absorb organised dissent before it becomes public opposition?',
  'What does the record show about party congresses and purges as instruments of internal discipline?',
  'Where do patronage and office-sharing sit against coercion in sustaining rival blocs?',
  'How did the Chinese Communist Party handle factions after 1949?',
  'What does democratic centralism permit in practice?',
  'Which cases show a succession crisis spilling into the street?',
  'What would falsify the account this plan argues for?',
]

const job = {
  id: 'job-1',
  state: 'harvesting',
  method: 'literature-review',
  question: 'How does a one-party state manage factions?',
  conversation_id: 'c1',
  plan: { sub_questions: questions.map((text, i) => ({ id: `q${i + 1}`, text })) },
}

async function fulfill(route: Route) {
  const path = new URL(route.request().url()).pathname
  switch (path) {
    case '/v1/auth/config':
      await route.fulfill(json({
        issuer: 'https://auth.example.test/',
        client_id: 'tributary-web',
        audience: 'https://api.example.test',
        redirect_uri: 'http://127.0.0.1:4173/v1/auth/callback',
        logout_redirect_uri: 'http://127.0.0.1:4173/',
      }))
      return
    case '/v1/auth/session':
      await route.fulfill(json({
        subject: 'auth0|e2e',
        permissions: ['chat:use', 'research:run'],
        expires_at: new Date(Date.now() + 3_600_000).toISOString(),
      }))
      return
    case '/v1/runtime':
      await route.fulfill(json({ chat: { mode: 'live', provider: 'stub', model: 'stub', ready: true } }))
      return
    case '/v1/facets':
      await route.fulfill(json({
        topics: [],
        sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 12 }],
        kinds: [{ kind: 'article', count: 9 }, { kind: 'book', count: 3 }],
        dates: [],
        counts: { documents: 12, books: 3, articles: 9 },
      }))
      return
    case '/v1/research/methods':
      await route.fulfill(json({
        methods: [
          { name: 'literature-review', description: 'Survey.', works_mode: 'add', requirement: '' },
        ],
      }))
      return
    case '/v1/research/suggestions':
      await route.fulfill(json({ pools: {} }))
      return
    case '/v1/conversations':
      await route.fulfill(json({ conversations: [] }))
      return
    // The poll after the create reads the job back, so it must answer with one: an empty
    // object here drove the component's state to undefined and the bar disappeared.
    case '/v1/research/job-1':
      await route.fulfill(json(job))
      return
    case '/v1/research':
      await route.fulfill(json(job))
      return
  }
  await route.fulfill(json({}))
}

async function startResearch(page: Page) {
  await page.route('**/v1/**', fulfill)
  // The stream is not needed: the status renders from the job the create returned.
  await page.route('**/v1/research/job-1/events', (route) => route.abort())
  await page.goto('/')
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15_000 })
  await page.locator('textarea[name="message"]').fill('How does a one-party state manage factions?')
  await page.locator('textarea[name="message"]').press('Enter')
  await expect(page.getByTestId('research-progress-node-sub-1')).toBeVisible({ timeout: 15_000 })
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

test('the whole question stays visible and the block does not overlap the prompt', async ({ page }) => {
  await startResearch(page)

  const question = page.getByTestId('research-flow-working-on')
  const input = page.locator('textarea[name="message"]')
  const box = await question.boundingBox()
  const inputBox = await input.boundingBox()
  expect(box).not.toBeNull()
  expect(inputBox).not.toBeNull()

  const fullText = await question.innerText()
  expect(fullText.length).toBeGreaterThan(0)
  expect(await question.evaluate((el) => el.scrollHeight <= el.clientHeight + 1)).toBe(true)
  expect(box!.y + box!.height).toBeLessThanOrEqual(inputBox!.y)
})

/** MAX_TIGHT_STATUS_HEIGHT bounds a three-tight-row block (label, bar, detail) grown
 * by one wrapped question line. A reserved two-line box on each row measured 112px. */
const MAX_TIGHT_STATUS_HEIGHT = 110

test('the block holds no reserved empty space', async ({ page }) => {
  await startResearch(page)

  const block = await page.getByTestId('research-status').boundingBox()
  expect(block).not.toBeNull()
  expect(block!.height).toBeLessThan(MAX_TIGHT_STATUS_HEIGHT)
})

test('the nodes are larger than the line while the line keeps its thickness', async ({ page }) => {
  await startResearch(page)

  const track = page.getByTestId('research-progress-dots').locator('span.h-2').first()
  const node = page.getByTestId('research-progress-node-sub-1')
  const trackBox = await track.boundingBox()
  const nodeBox = await node.boundingBox()
  expect(trackBox).not.toBeNull()
  expect(nodeBox).not.toBeNull()
  expect(trackBox!.height).toBeCloseTo(8, 0)
  expect(nodeBox!.height).toBeGreaterThan(trackBox!.height)
})

test('a node says which question it stands for', async ({ page }) => {
  await startResearch(page)

  await page.getByTestId('research-progress-node-sub-2').hover()
  await expect(page.getByTestId('research-progress-node-tip-sub-2')).toContainText(
    'party congresses and purges',
  )
})

test('the detail line starts at the bar, not indented', async ({ page }) => {
  await startResearch(page)

  const bar = page.getByTestId('research-status')
  const detail = page.getByTestId('research-flow-status')
  await expect(detail).toBeVisible()
  await expect.poll(() => detailOffsetFrom(bar, detail)).toBeGreaterThanOrEqual(0)
})

/** detailOffsetFrom polls the settled geometry; the band animates its height in. */
async function detailOffsetFrom(bar: Locator, detail: Locator): Promise<number> {
  const barBox = await bar.boundingBox()
  const detailBox = await detail.boundingBox()
  if (!barBox || !detailBox) return Number.NEGATIVE_INFINITY
  return detailBox.x - barBox.x
}

test('no button in the running composer carries the display face', async ({ page }) => {
  await startResearch(page)

  const faces = await page.evaluate(() =>
    Array.from(document.querySelectorAll('button')).map((button) => ({
      text: (button.textContent ?? '').trim().slice(0, 20),
      face: getComputedStyle(button).fontFamily,
    })),
  )
  expect(faces.length).toBeGreaterThan(0)
  for (const { text, face } of faces) {
    expect(face, `button "${text}" uses ${face}`).toContain('Chivo')
  }
})

test('Stop is deep red', async ({ page }) => {
  await startResearch(page)

  const stop = page.getByRole('button', { name: 'Stop' })
  await expect(stop).toBeVisible()
  const bg = await stop.evaluate((el) => getComputedStyle(el).backgroundColor)
  const match = bg.match(OKLCH)
  expect(match, `unexpected colour format: ${bg}`).not.toBeNull()
  const [lightness, chroma, hue] = match!.slice(1).map(Number)
  expect(lightness).toBeLessThan(DEEP_MAX_LIGHTNESS)
  expect(chroma).toBeGreaterThan(COLOURED_MIN_CHROMA)
  expect(hue).toBeGreaterThan(RED_HUE_MIN)
  expect(hue).toBeLessThan(RED_HUE_MAX)
})
