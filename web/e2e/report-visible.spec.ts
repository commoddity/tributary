import { expect, test } from '@playwright/test'

/**
 * A completed job's report, opened fresh in the browser.
 *
 * Run 2 of the synthesis suite wrote its report to the thread at 19:45:21, and the
 * page that was watching never showed it — the spec timed out waiting for the
 * report element. This opens that same thread from scratch, which is the case the
 * reattach was meant to fix, and photographs what a reader actually sees.
 *
 *   TRIBUTARY_E2E_LIVE=1 yarn playwright test e2e/report-visible.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })

const THREAD = '158045ab-330c-498e-aa2d-d085c9f76663'

test('a finished report is visible when the thread is opened', async ({ page }) => {
  await page.goto('/')
  const button = page.getByRole('button', { name: /sign in/i })
  await button.or(page.getByPlaceholder('What would you like to know?')).first()
    .waitFor({ timeout: 30_000 })
  if (await button.isVisible().catch(() => false)) {
    await button.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=username]').fill('admin@example.test')
    await page.locator('input[name=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
    await page.getByPlaceholder('What would you like to know?').waitFor({ timeout: 30_000 })
  }

  await page.evaluate((id) => {
    window.history.pushState({}, '', `/?conversation_id=${id}`)
    window.dispatchEvent(new PopStateEvent('popstate'))
  }, THREAD)

  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 60_000 })

  // The works block is the new bordered context panel, not a run-on line.
  const works = page.getByTestId('works-read')
  if ((await works.count()) > 0) {
    console.log(`WORKS BLOCK: ${await works.innerText()}`)
  }
  await report.scrollIntoViewIfNeeded()
  await page.waitForTimeout(700)
  await page.screenshot({ path: '/tmp/report-visible.png' })
})
