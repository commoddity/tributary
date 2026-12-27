import { expect, test, type Page, type Route } from '@playwright/test'

const THREAD = '4d4f0d8c-1b37-4c22-9a1f-2b7c8d9e0f11'

function json(body: unknown) {
  return { status: 200, contentType: 'application/json', body: JSON.stringify(body) }
}

const question = {
  id: 'turn-q-1',
  role: 'user',
  content: 'How do extraction and dependence connect?',
  created_at: '2026-01-01T00:00:00Z',
}

const plan = {
  id: 'turn-p-1',
  role: 'assistant',
  kind: 'research_plan',
  content: 'Read this plan before retrieval.',
  created_at: '2026-01-01T00:01:00Z',
  payload: {
    job_id: 'job-p',
    method: 'literature-review',
    sub_questions: [{ id: 'sq1', text: 'How does extraction shape the economy?' }],
    concepts: [
      { id: 'imp', term: 'expansionism', kind: 'concept', gloss: 'external constraint', sense: 'outward drive of capital' },
      { id: 'nb', term: 'domestic trading class', kind: 'concept', gloss: 'contested local agent', sense: 'local capitalist class' },
      { id: 'cb', term: 'regional merchant class', kind: 'concept', gloss: 'externally tied capital', sense: 'merchant capital tied abroad' },
      { id: 'dd', term: 'dependent growth', kind: 'concept', gloss: 'growth without sovereignty', sense: 'growth shaped from outside' },
      { id: 'neo', term: 'external dependency', kind: 'concept', gloss: 'test of class reliability', sense: 'reliance on outside capital' },
    ],
    relations: [
      { from: 'imp', to: 'nb', relation: 'determines', sentence: 'Expansionism determines the class.', why: 'external pressure shapes local class formation' },
      { from: 'nb', to: 'cb', relation: 'transforms_into', sentence: 'The class transforms into merchant capital.', why: 'local class becomes tied to regional capital' },
      { from: 'cb', to: 'dd', relation: 'reproduces', sentence: 'Merchant capital reproduces dependence.', why: 'tied capital keeps growth dependent' },
      { from: 'nb', to: 'neo', relation: 'reproduces', sentence: 'The class reproduces external dependency.', why: 'local class keeps relying on outside capital' },
    ],
    works: [],
  },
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
        sources: [],
        kinds: [{ kind: 'book', count: 12 }],
        dates: [],
        counts: { documents: 12, books: 12, articles: 0 },
      }))
      return
    case '/v1/research/methods':
      await route.fulfill(json({ methods: [{ name: 'literature-review', description: 'Survey.', works_mode: 'add', requirement: '' }] }))
      return
    case '/v1/research/suggestions':
      await route.fulfill(json({ pools: { 'literature-review': [] } }))
      return
    case '/v1/conversations':
      await route.fulfill(json({
        conversations: [{ id: THREAD, title: 'Plan diagram', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:02:00Z' }],
      }))
      return
    case `/v1/conversations/${THREAD}`:
      await route.fulfill(json({
        id: THREAD,
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-01T00:02:00Z',
        messages: [question, plan],
      }))
      return
  }
  await route.fulfill(json({}))
}

async function open(page: Page) {
  await page.route('**/v1/**', fulfill)
  await page.goto(`/?conversation_id=${THREAD}`)
  await expect(page.getByTestId('research-plan')).toBeVisible({ timeout: 15_000 })
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

test('the ELK plan diagram draws nodes, edges, labels, tooltip and the expand modal', async ({ page }) => {
  const warnings: string[] = []
  page.on('console', (m) => {
    if (m.text().includes('Vue warn')) warnings.push(m.text().slice(0, 200))
  })
  await open(page)
  const figure = page.getByTestId('research-plan-graph')
  await expect(figure).toBeVisible({ timeout: 20_000 })
  await expect(figure.locator('[data-diagram-node]')).toHaveCount(5)
  await expect(figure.locator('[data-diagram-edge]')).toHaveCount(4)
  await figure.scrollIntoViewIfNeeded()
  await page.waitForTimeout(400)
  await figure.screenshot({ path: '/tmp/plan-diagram-static.png' })

  await figure.locator('[data-diagram-node="nb"]').hover()
  const tooltip = page.getByTestId('research-plan-graph-tooltip')
  await expect(tooltip).toBeVisible()
  await expect(tooltip).toContainText('local capitalist class')
  await expect(figure.locator('[data-diagram-node="dd"]')).toHaveCSS('opacity', '0.2')

  await page.getByTestId('research-plan-graph-expand').click()
  const modal = page.getByTestId('research-plan-graph-modal')
  await expect(modal).toBeVisible()
  await expect(modal.locator('[data-diagram-node]')).toHaveCount(5)
  await expect(modal.locator('[data-diagram-edge]')).toHaveCount(4)
  await modal.locator('[data-diagram-node="modal-nb"]').hover()
  await expect(tooltip).toBeVisible()
  await expect(tooltip).toContainText('local capitalist class')
  await page.screenshot({ path: '/tmp/plan-diagram-modal.png' })
  expect(warnings).toEqual([])
})
