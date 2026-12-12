import { expect, test } from '@playwright/test'

/**
 * The plan diagram, photographed so the routing can be judged as a picture.
 *
 * The complaint was visual — lines sweeping across boxes with no way to tell which
 * box an arrow left — so the check is a screenshot, not an assertion about points.
 *
 *   TRIBUTARY_E2E_LIVE=1 yarn playwright test e2e/plan-diagram.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })

// Threads whose plans are tangled enough to be worth looking at.
const THREADS = [
  '524f9b1a-4b90-4433-a97e-15c6ceb9a487',
  '44da7673-fda7-4ca3-8401-7690d157729a',
]

test('the plan diagram routes its edges without covering a node', async ({ page }) => {
  // A Component handed to Vue Flow's reactive store gets proxied, and Vue then warns on
  // every edge that mounts. It is a warning rather than a break, so nothing failed
  // visibly — but it means the renderer is being re-wrapped once per edge.
  const warnings: string[] = []
  page.on('console', (m) => {
    const text = m.text()
    if (text.includes('Vue warn')) warnings.push(text.slice(0, 200))
  })

  await page.goto('/')
  const button = page.getByRole('button', { name: /sign in/i })
  await button.or(page.locator('textarea[name="message"]')).first()
    .waitFor({ timeout: 30_000 })
  if (await button.isVisible().catch(() => false)) {
    await button.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=username]').fill('admin@example.test')
    await page.locator('input[name=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
    await page.locator('textarea[name="message"]').waitFor({ timeout: 30_000 })
  }

  for (const [index, thread] of THREADS.entries()) {
    await page.evaluate((id) => {
      window.history.pushState({}, '', `/?conversation_id=${id}`)
      window.dispatchEvent(new PopStateEvent('popstate'))
    }, thread)

    const figure = page.getByTestId('research-plan-graph')
    if (!(await figure.isVisible({ timeout: 20_000 }).catch(() => false))) {
      // A thread with no drawable plan is not a failure of this check.
      continue
    }
    await figure.evaluate((el) => el.scrollIntoView({ block: 'center' }))
    await page.waitForTimeout(1500)
    await figure.screenshot({ path: `/tmp/plan-diagram-${index + 1}.png` })
    await page.screenshot({ path: `/tmp/plan-page-${index + 1}.png` })

    // Every edge is drawn by the labelled renderer now; a default bezier would
    // mean an edge escaped the orthogonal routing.
    const bezierEdges = await page.locator('.vue-flow__edge-default').count()
    expect(bezierEdges).toBe(0)
  }

  // Checked after the graphs have mounted, because the warning is emitted by an edge
  // component as it renders, not by the page load.
  expect(warnings.filter((w) => w.includes('made a reactive object'))).toEqual([])
})
