import { expect, test, type Page, type Route } from '@playwright/test'

import { continueReportConfig } from '../src/lib/continue-modal-config'
import { METHOD_ORDER } from '../src/lib/method-label'

const THREAD = '1c7a6e3f-1c4b-4c7c-8e8f-7d2a3b4c5d6e'

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
}

const citations = [
  { n: 1, quote: 'It rose.', title: 'River Notes', kind: 'book', document_id: 101 },
  { n: 2, quote: 'It fell.', title: 'Other Notes', kind: 'book', document_id: 102 },
]

async function fulfill(route: Route, method: string) {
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
            { name: method, description: 'Survey.', works_mode: 'add', requirement: '' },
          ],
        }),
      )
      return
    case '/v1/research/suggestions':
      await route.fulfill(json({ pools: { [method]: [{ question: 'What is in this library?' }] } }))
      return
    case '/v1/conversations':
      await route.fulfill(
        json({
          conversations: [
            {
              id: THREAD,
              title: 'Open threads',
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
          messages: [
            {
              id: 'turn-q-1',
              role: 'user',
              content: 'Where do the sources disagree?',
              created_at: '2026-01-01T00:00:00Z',
            },
            {
              id: 'turn-r-1',
              role: 'assistant',
              kind: 'research_report',
              content: 'The term narrowed [1].',
              created_at: '2026-01-01T00:02:00Z',
              citations,
              payload: {
                job_id: 'job-1',
                method,
                summary: 'The term narrowed.',
                exports: {},
                sections: [
                  {
                    title: 'The first use',
                    identity: 'q1',
                    identity_kind: 'sub_question',
                    blocks: [{ text: 'The term narrowed [1].', footnotes: [1] }],
                  },
                ],
                contradictions: [
                  {
                    claim_a: 'It rose.',
                    evidence_a: 1,
                    claim_b: 'It fell.',
                    evidence_b: 2,
                    note: 'Both survive.',
                  },
                ],
                open_questions: ['Which edition?', 'What would settle it?'],
              },
            },
          ],
        }),
      )
      return
  }
  await route.fulfill(json({}))
}

async function openThread(page: Page, method: string) {
  await page.route('**/v1/**', (route) => fulfill(route, method))
  await page.goto(`/?conversation_id=${THREAD}`)
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15_000 })
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

for (const method of METHOD_ORDER) {
test(`a finished ${method} report shows shared gap surfaces and names staged questions on the strip`, async ({
  page,
}) => {
  await openThread(page, method)
  const config = continueReportConfig(method)

  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 30_000 })
  await expect(report.getByTestId('research-report-disagreements-heading')).toContainText(
    config.disagreementsHeading,
  )
  await expect(report.getByTestId('research-report-disagreement')).toHaveCount(1)
  await expect(report.getByTestId('research-report-gaps-pointer')).toHaveCount(0)
  await expect(report.getByTestId('research-report-open-question')).toHaveCount(2)
  await expect(report.getByTestId('research-report-open-question').first()).toContainText('Continue report')

  await report.getByTestId('research-report-open-question').first().click()
  await expect(page.getByTestId('follow-up-panel-toggle')).toHaveAttribute('aria-expanded', 'true')
  const panelQuestion = page.getByTestId('follow-up-panel').getByTestId('research-report-open-question').first()
  await expect(panelQuestion).toBeVisible()
  await panelQuestion.click()
  await page.getByTestId('follow-up-save-close').click()

  const strip = page.getByTestId('follow-up-panel-strip')
  await expect(strip.getByTestId('follow-up-staged-chip')).toContainText('1 open question selected')
  await expect(strip.getByTestId('follow-up-staged-summary')).toContainText(
    '1 open question selected for the next research turn',
  )
  await expect(report.getByTestId('research-report-open-question').first()).toHaveClass(/border-emerald-400/)
})
}
