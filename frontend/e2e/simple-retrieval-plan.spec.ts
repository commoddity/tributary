import { expect, test, type Page, type Route } from '@playwright/test'

import { METHOD_ORDER, methodShowsPlan } from '../src/lib/method-label'

const THREAD = '2d8b7f4a-2d5c-4d8d-9f90-8e3b4c5d6e7f'

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
}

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
    case '/v1/research/methods':
      await route.fulfill(
        json({
          methods: [
            { name: method, description: 'Find the works that answer the question directly.' },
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
              title: 'Direct answer',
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
              content: 'What does the corpus say about the river?',
              created_at: '2026-01-01T00:00:00Z',
            },
            {
              id: 'turn-p-1',
              role: 'assistant',
              kind: 'research_plan',
              content: '',
              created_at: '2026-01-01T00:01:00Z',
              payload: {
                job_id: 'job-1',
                question: 'What does the corpus say about the river?',
                method,
                sub_questions: [],
                concepts: [],
                works: [],
              },
            },
            {
              id: 'turn-r-1',
              role: 'assistant',
              kind: 'research_report',
              content: 'These works answer it [1].',
              created_at: '2026-01-01T00:02:00Z',
              citations: [{ n: 1, quote: 'It rose.', title: 'River Notes', kind: 'book', document_id: 101 }],
              payload: {
                job_id: 'job-1',
                method,
                summary: 'These works answer it.',
                exports: {},
                sections: [
                  {
                    title: 'River Notes',
                    identity: 'River Notes',
                    identity_kind: 'work',
                    blocks: [{ text: 'The river rose [1].', footnotes: [1] }],
                  },
                ],
                contradictions: [],
                open_questions: ['Which edition?'],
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
test(`a finished ${method} thread draws a research plan only when the method has one`, async ({ page }) => {
  await openThread(page, method)

  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 30_000 })
  await expect(report.getByTestId('research-report-still-open')).toBeVisible()
  await expect(page.getByTestId('research-report-gaps-pointer')).toHaveCount(0)
  const rail = page.getByTestId('turns-navigator')
  await expect(rail).toBeVisible()
  if (methodShowsPlan(method)) {
    const planCard = page.getByTestId('research-plan')
    const collapsed = page.getByTestId('research-flow-collapsed-plan')
    await expect(planCard.or(collapsed)).toBeVisible()
    await expect(rail.getByTestId('turns-navigator-line')).toHaveCount(2)
    await expect(rail.getByTestId('turns-navigator-line').first()).toHaveAttribute('data-label', 'Research plan')
  } else {
    await expect(report.getByTestId('simple-retrieval-view')).toBeVisible()
    await expect(page.getByTestId('research-plan')).toHaveCount(0)
    await expect(page.getByTestId('research-flow-collapsed-plan')).toHaveCount(0)
    await expect(page.getByText('Research plan', { exact: false })).toHaveCount(0)
    await expect(rail.getByTestId('turns-navigator-line')).toHaveCount(1)
    await expect(rail.getByTestId('turns-navigator-line')).toHaveAttribute('data-label', 'Research report')
  }
})

test(`a ${method} follow-up draws the working flow below the previous answer and the new question`, async ({
  page,
}) => {
  test.setTimeout(60_000)
  let followUpPosted = false
  await page.route('**/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    if (path === '/v1/research' && request.method() === 'POST') {
      followUpPosted = true
      await route.fulfill({
        status: 201,
        contentType: 'application/json',
        body: JSON.stringify({
          id: 'job-2',
          question: 'And the later edition?',
          state: 'planning',
          method,
          conversation_id: THREAD,
          plan: {},
        }),
      })
      return
    }
    if (path === '/v1/research/job-2') {
      await route.fulfill(
        json({
          id: 'job-2',
          question: 'And the later edition?',
          state: 'planning',
          method,
          conversation_id: THREAD,
          plan: {},
        }),
      )
      return
    }
    if (path === '/v1/research/job-2/events') {
      await route.fulfill({
        status: 200,
        contentType: 'text/event-stream',
        body: '',
      })
      return
    }
    if (path === `/v1/conversations/${THREAD}` && followUpPosted) {
      await route.fulfill(
        json({
          id: THREAD,
          created_at: '2026-01-01T00:00:00Z',
          updated_at: '2026-01-01T00:05:00Z',
          messages: [
            {
              id: 'turn-q-1',
              role: 'user',
              content: 'What does the corpus say about the river?',
              created_at: '2026-01-01T00:00:00Z',
            },
            {
              id: 'turn-r-1',
              role: 'assistant',
              kind: 'research_report',
              content: 'These works answer it [1].',
              created_at: '2026-01-01T00:02:00Z',
              citations: [{ n: 1, quote: 'It rose.', title: 'River Notes', kind: 'book', document_id: 101 }],
              payload: {
                job_id: 'job-1',
                method,
                summary: 'These works answer it.',
                exports: {},
                sections: [
                  {
                    title: 'River Notes',
                    identity: 'River Notes',
                    identity_kind: 'work',
                    blocks: [{ text: 'The river rose [1].', footnotes: [1] }],
                  },
                ],
                contradictions: [],
                open_questions: ['Which edition?'],
              },
            },
            {
              id: 'turn-q-2',
              role: 'user',
              content: 'And the later edition?',
              created_at: '2026-01-01T00:04:00Z',
            },
          ],
        }),
      )
      return
    }
    await fulfill(route, method)
  })
  await page.goto(`/?conversation_id=${THREAD}`)
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15_000 })
  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 30_000 })
  const saveClose = page.getByTestId('follow-up-save-close')
  if (await saveClose.isVisible()) {
    await saveClose.click()
  }
  const composer = page.locator('textarea[name="message"]')
  await composer.fill('And the later edition?')
  await expect(composer).toHaveValue('And the later edition?')
  await page.getByTestId('composer-submit').click()
  const followUp = page.locator('.is-user').filter({ hasText: 'And the later edition?' })
  await expect(followUp).toBeVisible({ timeout: 15_000 })
  const flow = page.getByTestId('research-flow-area')
  await expect(flow).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('research-flow-working-on')).toHaveText('And the later edition?')
  if (!methodShowsPlan(method)) {
    await expect(page.getByTestId('research-flow-collapsed-plan')).toHaveCount(0)
  }
  const reportBox = await report.boundingBox()
  const questionBox = await followUp.boundingBox()
  const flowBox = await flow.boundingBox()
  expect(reportBox).not.toBeNull()
  expect(questionBox).not.toBeNull()
  expect(flowBox).not.toBeNull()
  expect(flowBox!.y).toBeGreaterThan(reportBox!.y)
  expect(flowBox!.y).toBeGreaterThan(questionBox!.y)
})
}

test('a finishing simple-retrieval planning panel collapses into the write and review cards', async ({
  page,
}) => {
  test.setTimeout(60_000)
  let finished = false
  let releaseEvents: (() => void) | undefined
  const eventsGate = new Promise<void>((resolve) => {
    releaseEvents = resolve
  })
  await page.route('**/v1/**', async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    if (path === '/v1/research/job-1') {
      await route.fulfill(
        json({
          id: 'job-1',
          question: 'What does the corpus say about the river?',
          state: finished ? 'done' : 'planning',
          method: 'simple-retrieval',
          conversation_id: THREAD,
          plan: {},
        }),
      )
      return
    }
    if (path === '/v1/research/job-1/events') {
      await eventsGate
      finished = true
      await route.fulfill({
        status: 200,
        contentType: 'text/event-stream',
        body: [
          'event: status',
          'data: {"job_id":"job-1","state":"done"}',
          '',
          'event: done',
          'data: {"job_id":"job-1","state":"done"}',
          '',
        ].join('\n'),
      })
      return
    }
    if (path === `/v1/conversations/${THREAD}`) {
      const messages: unknown[] = [
        {
          id: 'turn-q-1',
          role: 'user',
          content: 'What does the corpus say about the river?',
          created_at: '2026-01-01T00:00:00Z',
        },
        {
          id: 'turn-p-1',
          role: 'assistant',
          kind: 'research_plan',
          content: '',
          created_at: '2026-01-01T00:01:00Z',
          payload: {
            job_id: 'job-1',
            question: 'What does the corpus say about the river?',
            method: 'simple-retrieval',
            sub_questions: [],
            concepts: [],
            works: [],
          },
        },
      ]
      if (finished) {
        messages.push({
          id: 'turn-r-1',
          role: 'assistant',
          kind: 'research_report',
          content: 'These works answer it [1].',
          created_at: '2026-01-01T00:02:00Z',
          citations: [{ n: 1, quote: 'It rose.', title: 'River Notes', kind: 'book', document_id: 101 }],
          payload: {
            job_id: 'job-1',
            method: 'simple-retrieval',
            summary: 'These works answer it.',
            exports: {},
            sections: [
              {
                title: 'River Notes',
                identity: 'River Notes',
                identity_kind: 'work',
                blocks: [{ text: 'The river rose [1].', footnotes: [1] }],
              },
            ],
            contradictions: [],
            open_questions: ['Which edition?'],
          },
        })
      }
      await route.fulfill(
        json({
          id: THREAD,
          created_at: '2026-01-01T00:00:00Z',
          updated_at: '2026-01-01T00:03:00Z',
          messages,
        }),
      )
      return
    }
    await fulfill(route, 'simple-retrieval')
  })
  await page.goto(`/?conversation_id=${THREAD}`)
  await expect(page.getByTestId('research-flow-planning')).toBeVisible({ timeout: 15_000 })
  releaseEvents?.()
  await expect(page.getByTestId('research-flow-morph-write')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('research-flow-collapsed-write')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('research-flow-review')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('research-flow-collapsed-review')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('research-report')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('research-flow-collapsed-plan')).toHaveCount(0)
  await expect(page.getByTestId('research-flow-collapsed-write')).toHaveCount(0)
  await expect(page.getByTestId('research-flow-collapsed-review')).toHaveCount(0)
  const flow = page.getByTestId('research-flow-area')
  const report = page.getByTestId('research-report')
  const flowBox = await flow.boundingBox()
  const reportBox = await report.boundingBox()
  expect(flowBox).not.toBeNull()
  expect(reportBox).not.toBeNull()
  expect(flowBox!.y).toBeLessThan(reportBox!.y)
})
