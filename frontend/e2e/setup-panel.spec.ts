import { expect, test, type Page, type Locator, type Route } from '@playwright/test'

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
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
        kinds: [
          { kind: 'article', count: 9 },
          { kind: 'book', count: 3 },
        ],
        dates: [],
        counts: { documents: 12, books: 3, articles: 9 },
      }))
      return
    case '/v1/research/methods':
      await route.fulfill(json({
        methods: [
          { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add', requirement: '' },
          { name: 'compare-sources', description: 'Set sources beside each other.', works_mode: 'filter', requirement: 'At least 2 works' },
          { name: 'build-a-timeline', description: 'Order by period.', needs_range: true, requirement: 'Build a timeline of events in chronological order with an optional date range.' },
          { name: 'simple-retrieval', description: 'Find the works that answer the question directly.' },
        ],
      }))
      return
    case '/v1/research/suggestions':
      await route.fulfill(json({
        pools: {
          'literature-review': [{ question: 'What is in this library?' }, { question: 'Where is a place named?' }],
        },
      }))
      return
    case '/v1/conversations':
      await route.fulfill(json({ conversations: [] }))
      return
  }
  await route.fulfill(json({}))
}

async function signIn(page: Page) {
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15_000 })
}

async function openPanel(page: Page) {
  await page.route('**/v1/**', fulfill)
  await page.goto('/')
  await signIn(page)
  await page.getByTestId('scope-panel-toggle').click()
  await expect(page.getByTestId('scope-panel-float')).toBeVisible()
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

/** documentBox reports a box in the scroller's coordinates, so a control scrolled into view by
 * the click that opens the overlay does not read as movement. */
async function documentBox(page: Page, locator: Locator): Promise<{ y: number; height: number }> {
  const scrollTop = await page.evaluate(() => {
    const n = Array.from(document.querySelectorAll('*')).find(
      (el) => el.scrollHeight > el.clientHeight + 4 && (el as HTMLElement).clientHeight > 100,
    ) as HTMLElement | undefined
    return n ? n.scrollTop : 0
  })
  const box = await locator.boundingBox()
  return { y: (box?.y ?? 0) + scrollTop, height: box?.height ?? 0 }
}

test('opening the setup panel moves nothing behind it, and centres itself below the header', async ({ page }) => {
  await page.route('**/v1/**', fulfill)
  await page.goto('/')
  await signIn(page)

  const composer = page.locator('form').first()
  const strip = page.getByTestId('scope-panel-strip')
  await expect(strip).toBeVisible()

  const before = await documentBox(page, composer)
  const stripBefore = await documentBox(page, strip)

  await page.getByTestId('scope-panel-toggle').click()
  await expect(page.getByTestId('scope-panel-float')).toBeVisible()

  const after = await documentBox(page, composer)
  const stripAfter = await documentBox(page, strip)
  expect(after.y).toBeCloseTo(before.y, 0)
  expect(after.height).toBeCloseTo(before.height, 0)
  expect(stripAfter.y).toBeCloseTo(stripBefore.y, 0)

  await expect.poll(async () => {
    const panel = await page.getByTestId('scope-panel-float').boundingBox()
    const header = await page.getByTestId('app-chrome-right').boundingBox()
    if (panel === null || header === null) return Number.POSITIVE_INFINITY
    const above = panel.y - (header.y + header.height)
    const below = 900 - (panel.y + panel.height)
    return Math.abs(above - below)
  }, { message: 'the panel must leave equal space above and below' }).toBeLessThanOrEqual(2)
})

test('a timeline asks for its period, and All time is the default', async ({ page }) => {
  await openPanel(page)

  await expect(page.getByTestId('scope-range')).toHaveCount(0)
  await page.getByTestId('method-choice-build-a-timeline').click()
  await expect(page.getByTestId('scope-range')).toBeVisible()
  await expect(page.getByTestId('scope-all-time')).toHaveAttribute('data-state', 'checked')
  await expect(page.getByTestId('scope-range-from')).toHaveCount(0)

  await page.getByTestId('scope-all-time').click()
  await expect(page.getByTestId('scope-range-from')).toBeVisible()
  await expect(page.getByTestId('scope-range-to')).toBeVisible()
  await expect(page.getByTestId('scope-panel-blocked')).toContainText('first year')
})

test('picking an example question highlights that bubble', async ({ page }) => {
  await page.route('**/v1/**', fulfill)
  await page.goto('/')
  await signIn(page)

  const bubble = page.getByTestId('suggestion-bubble').filter({ hasText: 'What is in this library?' })
  await expect(bubble).toBeVisible()
  await expect(bubble).toHaveAttribute('aria-pressed', 'false')
  await bubble.click()
  await expect(bubble).toHaveAttribute('aria-pressed', 'true')
  await expect(page.locator('textarea[name="message"]')).toHaveValue('What is in this library?')
  await page.locator('textarea[name="message"]').fill('A different question')
  await expect(bubble).toHaveAttribute('aria-pressed', 'false')
})

test('simple-retrieval keeps method, types and news and hides sources and the date range', async ({
  page,
}) => {
  await openPanel(page)

  await page.getByTestId('method-choice-simple-retrieval').click()
  await expect(page.getByTestId('method-picker')).toBeVisible()
  await expect(page.getByTestId('scope-kinds')).toBeVisible()
  await expect(page.getByTestId('scope-news')).toBeVisible()
  await expect(page.getByTestId('scope-works')).toHaveCount(0)
  await expect(page.getByTestId('scope-range')).toHaveCount(0)
})
