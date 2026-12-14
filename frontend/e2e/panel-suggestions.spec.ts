import { expect, test } from '@playwright/test'

import { findThread, open, requireThread, signIn } from './threads'

test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(8 * 60 * 1000)

test('the panel offers the previewed works as one-click sources', async ({ page }) => {
  await signIn(page)
  const thread = requireThread(await findThread(page, 'research_plan'), 'a research plan')
  await open(page, thread)

  await expect(page.getByTestId('research-plan')).toBeVisible({ timeout: 60_000 })

  const toggle = page.getByTestId('research-plan-modify-toggle')
  if (await toggle.getAttribute('aria-expanded') !== 'true') await toggle.click()
  await page.waitForTimeout(400)

  await page.getByTestId('plan-section-works-trigger').click()

  const suggestions = page.getByTestId('research-plan-suggestions')
  await expect(suggestions).toBeVisible({ timeout: 30_000 })
  const buttons = suggestions.locator('button')
  const count = await buttons.count()
  expect(count).toBeGreaterThan(0)
  const titles = await buttons.allTextContents()
  console.log(`SUGGESTIONS (${count}): ${titles.join(' | ')}`)

  const first = titles[0]!.replace(/^\+\s*/, '').trim()
  await buttons.first().click()

  await expect(page.getByTestId('research-plan-added-source').filter({ hasText: first })).toBeVisible({
    timeout: 10_000,
  })
  const suggestionsAfter = page.getByTestId('research-plan-suggestions')
  await expect(suggestionsAfter).not.toContainText(first, { timeout: 10_000 })

  await page.screenshot({ path: '/tmp/panel-suggestions.png' })
})
