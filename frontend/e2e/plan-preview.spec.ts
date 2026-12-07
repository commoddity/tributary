import { expect, test } from '@playwright/test'

/**
 * The plan checkpoint for a survey question, photographed.
 *
 * The complaint: the card listed one book, then the report cited thirty-eight
 * works. The preview now searches the plan's own ideas, so the card shows the
 * shape of what will be read.
 *
 *   TRIBUTARY_E2E_LIVE=1 TRIBUTARY_E2E_RESEARCH=1 \
 *     yarn playwright test e2e/plan-preview.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(10 * 60 * 1000)

test('a survey plan previews the works the corpus offers', async ({ page }) => {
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

  const area = page.getByPlaceholder('What would you like to know?')
  await area.fill(
    'Does non-violent resistance defeat imperialism more effectively than armed struggle, or does the doctrine of non-violence depend on conditions the colonised do not control?',
  )
  await area.press('Enter')

  const card = page.getByTestId('research-plan')
  await expect(card).toBeVisible({ timeout: 180_000 })

  const preview = page.getByTestId('research-plan-expected')
  await expect(preview).toBeVisible({ timeout: 30_000 })
  const rows = preview.locator('li')
  // More than a token gesture: the point is that the reader sees a range.
  await expect(rows.first()).toBeVisible()
  expect(await rows.count()).toBeGreaterThan(1)
  console.log(`PREVIEW ROWS: ${await rows.allTextContents()}`)

  await card.scrollIntoViewIfNeeded()
  await page.waitForTimeout(800)
  await card.screenshot({ path: '/tmp/plan-preview.png' })
})
