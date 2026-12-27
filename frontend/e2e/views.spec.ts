import { expect, test, type Page, type Route } from '@playwright/test'

/**
 * One thread holding all four shapes, so the four views are proved in one sign-in:
 * a comparison's columns, a timeline's axis, a survey's prose and simple retrieval's lists.
 */
const THREAD = '0b6f5f2e-0b3a-4b6b-9d7e-6c1f2a3b4c5d'

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
}

const citations = [
  { n: 1, quote: 'It turned.', title: 'A Study', published_at: '1975-03-02T00:00:00Z' },
  { n: 2, quote: 'It settled.', title: 'A Study', published_at: '1990-05-01T00:00:00Z' },
  { n: 3, quote: 'It fell.', title: 'Another Study', published_at: '2010-01-01T00:00:00Z' },
  { n: 4, quote: 'No date.', title: 'Undated' },
]

const simpleCitations = [
  {
    n: 1,
    quote: 'A passage from the book.',
    title: 'A Study',
    kind: 'book',
    document_id: 101,
    deep_link: '/read/101?chunk=11',
    source_name: 'Study Press',
    authors: ['A. Writer'],
    source_link: 'https://example.test/study',
  },
  {
    n: 2,
    quote: 'A passage from the article.',
    title: 'Another Study',
    kind: 'article',
    document_id: 102,
    deep_link: '/read/102?chunk=12',
    source_name: 'Study Gazette',
    source_link: 'https://example.test/article',
  },
]

const question = {
  id: 'turn-q-1',
  role: 'user',
  content: 'How did the coast trade?',
  created_at: '2026-01-01T00:00:00Z',
}

const comparison = {
  id: 'turn-c-1',
  role: 'assistant',
  kind: 'research_report',
  content: 'Compared A Study and Another Study; books only.\n\nIt rose [1].',
  created_at: '2026-01-01T00:01:00Z',
  citations: citations.slice(0, 3),
  payload: {
    job_id: 'job-c',
    method: 'compare-sources',
    summary: 'Compared A Study and Another Study; books only.',
    exports: {},
    sections: [
      {
        title: 'Its position',
        identity: 'A Study',
        identity_kind: 'work',
        blocks: [{ text: 'It rose over the period [1].', footnotes: [1] }],
      },
      {
        title: 'Its position',
        identity: 'Another Study',
        identity_kind: 'work',
        blocks: [{ text: 'It fell over the period [3].', footnotes: [3] }],
      },
    ],
    contradictions: [
      {
        claim_a: 'It rose.',
        evidence_a: 1,
        claim_b: 'It fell.',
        evidence_b: 3,
        note: 'Both passages survive.',
      },
    ],
    open_questions: [],
  },
}

const timeline = {
  id: 'turn-t-1',
  role: 'assistant',
  kind: 'research_report',
  content: 'Ordered the periods; books only.\n\nIt turned [1].',
  created_at: '2026-01-01T00:02:00Z',
  citations,
  payload: {
    job_id: 'job-t',
    method: 'build-a-timeline',
    summary: 'Ordered the periods; books only.',
    exports: {},
    sections: [
      {
        title: 'the early period',
        identity: 'the early period',
        identity_kind: 'period',
        blocks: [{ text: 'It turned [1].', footnotes: [1, 2] }],
      },
      {
        title: 'after independence',
        identity: 'after independence',
        identity_kind: 'period',
        blocks: [{ text: 'It began [4].', footnotes: [4] }],
      },
      {
        title: 'the later period',
        identity: 'the later period',
        identity_kind: 'period',
        blocks: [{ text: 'It settled [3].', footnotes: [3] }],
      },
    ],
    contradictions: [],
    open_questions: [],
  },
}

const simple = {
  id: 'turn-r-1',
  role: 'assistant',
  kind: 'research_report',
  content: 'These works answer it [1].\n\nOne explains the river [1].\n\nTwo argues why it matters [2].',
  created_at: '2026-01-01T00:04:00Z',
  citations: simpleCitations,
  payload: {
    job_id: 'job-r',
    method: 'simple-retrieval',
    summary: 'These works answer it [1].',
    exports: {},
    sections: [
      {
        title: 'A Study',
        identity: 'A Study',
        identity_kind: 'work',
        blocks: [{ text: 'One explains the river [1].', footnotes: [1] }],
      },
      {
        title: 'Another Study',
        identity: 'Another Study',
        identity_kind: 'work',
        blocks: [{ text: 'Two argues why it matters [2].', footnotes: [2] }],
      },
    ],
    contradictions: [],
    open_questions: [],
  },
}

const survey = {
  id: 'turn-s-1',
  role: 'assistant',
  kind: 'research_report',
  content: 'Surveyed the corpus; books only.\n\nThe term narrowed [1].',
  created_at: '2026-01-01T00:03:00Z',
  citations,
  payload: {
    job_id: 'job-s',
    method: 'literature-review',
    summary: 'Surveyed the corpus; books only.',
    exports: {},
    sections: [
      {
        title: 'The first use',
        identity: 'q1',
        identity_kind: 'sub_question',
        blocks: [{ text: 'The term narrowed [1].', footnotes: [1] }],
      },
    ],
    contradictions: [],
    open_questions: [],
  },
}

async function fulfill(route: Route) {
  const path = new URL(route.request().url()).pathname
  switch (path) {
    case '/v1/auth/config':
      await route.fulfill(
        json({
          issuer: 'https://auth.example.test/',
          client_id: 'tributary-web',
          audience: 'https://api.example.test',
          redirect_uri: 'http://127.0.0.1:4173/v1/auth/callback',
          logout_redirect_uri: 'http://127.0.0.1:4173/',
        }),
      )
      return
    case '/v1/auth/session':
      await route.fulfill(
        json({
          subject: 'auth0|e2e',
          permissions: ['chat:use', 'research:run'],
          expires_at: new Date(Date.now() + 3_600_000).toISOString(),
        }),
      )
      return
    case '/v1/runtime':
      await route.fulfill(json({ chat: { mode: 'live', provider: 'stub', model: 'stub', ready: true } }))
      return
    case '/v1/facets':
      await route.fulfill(
        json({
          topics: [],
          sources: [],
          kinds: [{ kind: 'book', count: 12 }],
          dates: [],
          counts: { documents: 12, books: 12, articles: 0 },
        }),
      )
      return
    case '/v1/corpus/stats':
      await route.fulfill(
        json({
          documents: 12,
          chunks: 48,
          embedded_chunks: 48,
          pending_embedding: 0,
          database_size_bytes: 2097152,
          kinds: [{ kind: 'book', count: 12 }],
          active_embedding: {
            model_id: 'Qwen/Qwen3-Embedding-8B',
            dimensions: 1024,
            endpoint_label: 'deepinfra-qwen3-8b',
          },
        }),
      )
      return
    case '/v1/research/methods':
      await route.fulfill(
        json({
          methods: [
            { name: 'literature-review', description: 'Survey.', works_mode: 'add', requirement: '' },
            { name: 'compare-sources', description: 'Compare.', works_mode: 'filter', requirement: 'At least 2 works' },
            { name: 'build-a-timeline', description: 'Order by period.', needs_range: true, requirement: 'A period or all time.' },
          ],
        }),
      )
      return
    case '/v1/research/suggestions':
      await route.fulfill(json({ pools: { 'literature-review': [{ question: 'What is in this library?' }] } }))
      return
    case '/v1/conversations':
      await route.fulfill(
        json({
          conversations: [
            {
              id: THREAD,
              title: 'Four shapes',
              created_at: '2026-01-01T00:00:00Z',
              updated_at: '2026-01-01T00:04:00Z',
            },
          ],
        }),
      )
      return
    case `/v1/conversations/${THREAD}`:
      await route.fulfill(
        json({
          id: THREAD,
          created_at: '2026-01-01T00:00:00Z',
          updated_at: '2026-01-01T00:03:00Z',
          messages: [question, comparison, timeline, survey, simple],
        }),
      )
      return
    case '/v1/documents/101/content':
      await route.fulfill(
        json({
          document_id: 101,
          section: null,
          offset: 0,
          text: Array.from({ length: 40 }, (_, index) =>
            index === 8
              ? 'A passage from the book.'
              : `Surrounding sentence ${index + 1} keeps the citation popup passage long enough to scroll.`,
          ).join(' '),
          truncated: false,
          deep_link: '',
        }),
      )
      return
  }
  await route.fulfill(json({}))
}

async function openThread(page: Page) {
  await page.route('**/v1/**', fulfill)
  await page.goto(`/?conversation_id=${THREAD}`)
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15_000 })
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

/** SHORT_VIEWPORT leaves the citation passage more than 80px of overflow to scroll. */
const SHORT_VIEWPORT = 420

test('a comparison draws a column per work and no axis', async ({ page }) => {
  await openThread(page)

  const reports = page.locator('[data-testid="research-report"]')
  await expect(reports).toHaveCount(4, { timeout: 30_000 })
  const comparisonReport = reports.nth(0)
  const comparison = comparisonReport.locator('[data-testid="comparison-view"]')
  await expect(comparison).toBeVisible({ timeout: 30_000 })
  await expect(comparison.locator('[data-testid="comparison-column"]')).toHaveCount(2)
  await expect(
    comparison.locator('[data-testid="comparison-column-work"]').first(),
  ).toHaveText('A Study')
  await expect(comparison.locator('[data-testid="comparison-disagreement"]')).toHaveCount(1)
  await expect(comparisonReport.locator('[data-testid="timeline-view"]')).toHaveCount(0)
})

test('a timeline draws its periods on an axis, in the plan order, and names the undated one', async ({
  page,
}) => {
  await openThread(page)

  const reports = page.locator('[data-testid="research-report"]')
  await expect(reports).toHaveCount(4, { timeout: 30_000 })
  const timelineReport = reports.nth(1)
  const timeline = timelineReport.locator('[data-testid="timeline-view"]')
  await expect(timeline).toBeVisible({ timeout: 30_000 })
  await expect(timelineReport.locator('[data-testid="comparison-view"]')).toHaveCount(0)
  await expect(timeline.locator('[data-testid="timeline-period"]')).toHaveCount(3)
  await expect(timeline.locator('[data-testid="timeline-period-name"]')).toHaveText([
    'the early period',
    'after independence',
    'the later period',
  ])
  const ranges = timeline.locator('[data-testid="timeline-period-range"]')
  await expect(ranges.nth(0)).toContainText('1975')
  await expect(ranges.nth(0)).toContainText('1990')
  await expect(ranges.nth(1)).toContainText(/no date stated/i)
  await expect(ranges.nth(2)).toContainText('2010')
})

test('a survey draws neither view', async ({ page }) => {
  await openThread(page)

  await expect(page.locator('[data-testid="research-report"]')).toHaveCount(4, { timeout: 30_000 })
  const reports = page.locator('[data-testid="research-report"]')
  const survey = reports.nth(2)
  await expect(survey).toContainText('The term narrowed')
  await expect(survey.locator('[data-testid="comparison-view"]')).toHaveCount(0)
  await expect(survey.locator('[data-testid="timeline-view"]')).toHaveCount(0)
})

test('a simple-retrieval answer draws books and articles lists with links and citations', async ({
  page,
}) => {
  await openThread(page)

  const reports = page.locator('[data-testid="research-report"]')
  await expect(reports).toHaveCount(4, { timeout: 30_000 })
  const simpleReport = reports.nth(3)
  const view = simpleReport.locator('[data-testid="simple-retrieval-view"]')
  await expect(view).toBeVisible({ timeout: 30_000 })
  await expect(view.getByTestId('simple-group-books')).toBeVisible()
  await expect(view.getByTestId('simple-group-articles')).toBeVisible()
  await expect(view.getByTestId('simple-group-heading')).toHaveText(['Books', 'Articles'])
  await expect(view.getByTestId('simple-item')).toHaveCount(2)

  const bookCard = view.getByTestId('simple-group-books').getByTestId('simple-item-card')
  await expect(bookCard.getByTestId('simple-item-title')).toHaveText('A Study')
  await bookCard.getByTestId('simple-item-context').click()
  await expect(page.locator('aside[aria-label="Source"]')).toBeVisible()
  const canonical = view.getByTestId('simple-group-books').getByTestId('simple-item-canonical')
  await expect(canonical).toHaveAttribute('href', 'https://example.test/study')
  await expect(canonical).toHaveAttribute('target', '_blank')
  await expect(canonical).toHaveText('Open Original')
  await expect(view.getByTestId('simple-group-books').getByTestId('simple-item-subheader')).toHaveText(
    'A. Writer · Study Press',
  )
  await expect(view.getByTestId('simple-item-explanation').first()).toContainText('One explains the river')
  const chips = view.locator('button[aria-label^="Citation "]')
  await expect(chips).toHaveCount(2)
  await page.setViewportSize({ width: 1280, height: SHORT_VIEWPORT })
  await chips.first().click()
  const passage = page.getByTestId('citation-passage')
  await expect(passage).toBeVisible()
  await expect(page.getByTestId('citation-header')).toBeVisible()
  await expect(page.getByTestId('citation-actions')).toBeVisible()
  const layout = await page.evaluate(() => {
    const header = document.querySelector('[data-testid="citation-header"]') as HTMLElement
    const actions = document.querySelector('[data-testid="citation-actions"]') as HTMLElement
    const region = document.querySelector('[data-testid="citation-passage"]') as HTMLElement
    const headerBox = header.getBoundingClientRect()
    const actionsBox = actions.getBoundingClientRect()
    const passageBox = region.getBoundingClientRect()
    return {
      headerHeight: headerBox.height,
      actionsHeight: actionsBox.height,
      actionsBottom: actionsBox.bottom,
      passageTop: passageBox.top,
      overflowY: getComputedStyle(region).overflowY,
      scrollHeight: region.scrollHeight,
      clientHeight: region.clientHeight,
    }
  })
  expect(layout.headerHeight).toBeGreaterThan(40)
  expect(layout.actionsHeight).toBeGreaterThan(20)
  expect(layout.passageTop).toBeGreaterThanOrEqual(layout.actionsBottom)
  expect(layout.overflowY).toBe('auto')
  expect(layout.scrollHeight).toBeGreaterThan(layout.clientHeight)
})

