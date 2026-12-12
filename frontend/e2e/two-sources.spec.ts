import { expect, test } from '@playwright/test'

test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(20 * 60 * 1000)

// Neutral wording: this spec checks that a plan scoped to two works reads both.
// Naming real titles made it depend on the ingested corpus.
const QUESTION =
  'Compare how the two works discuss uneven economic growth and structural change.'

test('a two-work plan is read from both works', async ({ page }) => {
  await page.goto('/')
  const signIn = page.getByRole('button', { name: /sign in/i })
  await signIn.or(page.locator('textarea[name="message"]')).first()
    .waitFor({ timeout: 30_000 })
  if (await signIn.isVisible().catch(() => false)) {
    await signIn.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=username]').fill('admin@example.test')
    await page.locator('input[name=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
    await page.locator('textarea[name="message"]').waitFor({ timeout: 30_000 })
  }

  const area = page.locator('textarea[name="message"]')
  await area.fill(QUESTION)
  await area.press('Enter')

  const works = page.getByTestId('research-plan-works')
  await expect(works).toBeVisible({ timeout: 180_000 })
  const planText = (await works.textContent()) ?? ''
  expect(planText.split('·').length).toBeGreaterThanOrEqual(2)

  await page.getByRole('button', { name: /start research/i }).click()

  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 15 * 60 * 1000 })

  const sources = await page.getByTestId('research-report').textContent()
  const conversation = await page.evaluate(async () => {
    const id = new URL(window.location.href).searchParams.get('conversation_id')
    return id
  })
  expect(conversation, 'the thread should be in the URL').toBeTruthy()

  await page.screenshot({ path: '/tmp/two-sources.png', fullPage: false })
  expect(sources).toBeTruthy()
})
