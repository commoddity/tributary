import { expect, test } from '@playwright/test'

test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(10 * 60 * 1000)

test('a survey plan previews the works the corpus offers', async ({ page }) => {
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

  const area = page.locator('textarea[name="message"]')
  await area.fill(
    'Does non-violent resistance defeat imperialism more effectively than armed struggle, or does the doctrine of non-violence depend on conditions the colonised do not control?',
  )
  await area.press('Enter')

  const card = page.getByTestId('research-plan')
  await expect(card).toBeVisible({ timeout: 180_000 })

  const preview = page.getByTestId('research-plan-expected')
  await expect(preview).toBeVisible({ timeout: 30_000 })
  const rows = preview.locator('li')
  await expect(rows.first()).toBeVisible()
  expect(await rows.count()).toBeGreaterThan(1)
  console.log(`PREVIEW ROWS: ${await rows.allTextContents()}`)

  await card.scrollIntoViewIfNeeded()
  await page.waitForTimeout(800)
  await card.screenshot({ path: '/tmp/plan-preview.png' })
})
