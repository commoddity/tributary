import { expect, test } from '@playwright/test'

/**
 * The Modify panel offering the corpus's own sources.
 *
 * The reader's report: the card previewed five relevant works read-only, the panel
 * is the only place a source can be added, and the two were never connected. This
 * checks the bridge in a real browser.
 *
 *   TRIBUTARY_E2E_LIVE=1 yarn playwright test e2e/panel-suggestions.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(8 * 60 * 1000)

test('the panel offers the previewed works as one-click sources', async ({ page }) => {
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

  // A plan that names works the corpus only partly holds is the case that produced
  // a one-source card, so it is the one worth checking.
  const area = page.getByPlaceholder('What would you like to know?')
  await area.fill(
    'How do classical Marxist, dependency and postcolonial accounts disagree over whether the national bourgeoisie can break with foreign capital?',
  )
  await area.press('Enter')

  await expect(page.getByTestId('research-plan')).toBeVisible({ timeout: 180_000 })

  const suggestions = page.getByTestId('research-plan-suggestions')
  await expect(suggestions).toBeVisible({ timeout: 30_000 })
  const buttons = suggestions.locator('button')
  const count = await buttons.count()
  expect(count).toBeGreaterThan(0)
  console.log(`SUGGESTIONS (${count}): ${(await buttons.allTextContents()).join(' | ')}`)

  // Clicking one stages it, which is the whole point: the preview becomes a choice.
  await buttons.first().click()
  await expect(page.getByTestId('research-modify-plan')).toContainText('will be added', {
    timeout: 10_000,
  })

  await page.getByTestId('research-modify-plan').screenshot({ path: '/tmp/panel-suggestions.png' })
})
