import { expect, test } from '@playwright/test'

import { findThread, open, requireThread, signIn } from './threads'

test.use({ baseURL: 'http://127.0.0.1:5173' })
// Sign-in plus discovery outlives the 30s default before the report is asked for.
test.setTimeout(3 * 60 * 1000)

test('a finished report is visible when the thread is opened', async ({ page }) => {
  await signIn(page)
  const thread = requireThread(await findThread(page, 'research_report'), 'a finished report')
  await open(page, thread)

  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 60_000 })

  const works = page.getByTestId('works-read')
  if ((await works.count()) > 0) {
    console.log(`WORKS BLOCK: ${await works.innerText()}`)
  }
  await report.scrollIntoViewIfNeeded()
  await page.waitForTimeout(700)
  await page.screenshot({ path: '/tmp/report-visible.png' })
})
