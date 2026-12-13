import { expect, test } from '@playwright/test'

import { findThread, open, requireThread, signIn } from './threads'

test.use({ baseURL: 'http://127.0.0.1:5173' })
// Sign-in plus discovery outlives the 30s default before the thread is asked for.
test.setTimeout(3 * 60 * 1000)

test('a reloaded thread names its state instead of offering a blank page', async ({ page }) => {
  await signIn(page)

  await expect(page.locator('[data-testid="new-research-session"] textarea')).toBeVisible()

  const thread = requireThread(await findThread(page, 'research_plan'), 'a research plan')
  await open(page, thread)

  const named = page.locator(
    'textarea[placeholder*="Reading the corpus"],' +
    'textarea[placeholder*="follow-up"],' +
    'textarea[placeholder*="fresh research plan"],' +
    'textarea[placeholder*="Drafting a plan"],' +
    'textarea[placeholder*="Applying your change"]',
  )
  await expect(named).toHaveCount(1, { timeout: 30_000 })
  await expect(page.locator('[data-testid="new-research-session"] textarea')).toHaveCount(0)

  await page.screenshot({ path: '/tmp/follow-up-hint.png' })
})
