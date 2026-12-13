import { expect, test } from '@playwright/test'

test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(8 * 60 * 1000)

test('the panel offers the previewed works as one-click sources', async ({ page }) => {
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

  await page.evaluate(() => {
    window.history.pushState({}, '', '/?conversation_id=cc86fc98-4a85-42c8-b588-ef349b763dac')
    window.dispatchEvent(new PopStateEvent('popstate'))
  })

  await expect(page.getByTestId('research-plan')).toBeVisible({ timeout: 60_000 })

  const header = page.getByRole('button', { name: /Modify Research Plan/i })
  if (await header.isVisible().catch(() => false)) {
    const expanded = await header.getAttribute('aria-expanded')
    if (expanded === 'false') {
      await header.click()
    }
  }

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
  await expect(page.getByTestId('research-plan-suggestions')).not.toContainText(first, {
    timeout: 10_000,
  })

  await page.screenshot({ path: '/tmp/panel-suggestions.png' })
})
