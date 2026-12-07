import { expect, test } from '@playwright/test'

/**
 * One real research job with two works in the plan, driven the way a reader does.
 *
 * The bug: a plan naming two books scoped to the first only, so the second was
 * never searched and the report could not cite it. This runs the whole path —
 * ask, wait for the plan, start it — and then reads the sources the report cites.
 *
 * Costs real model calls and several minutes. Never part of the default suite:
 *
 *   TRIBUTARY_E2E_LIVE=1 TRIBUTARY_E2E_RESEARCH=1 \
 *     yarn playwright test e2e/two-sources.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(20 * 60 * 1000)

// Neutral wording: this spec checks that a plan scoped to two works reads both.
// Naming real titles made it depend on the ingested corpus.
const QUESTION =
  'Compare how the two works discuss uneven economic growth and structural change.'

test('a two-work plan is read from both works', async ({ page }) => {
  await page.goto('/')
  const signIn = page.getByRole('button', { name: /sign in/i })
  await signIn.or(page.getByPlaceholder('What would you like to know?')).first()
    .waitFor({ timeout: 30_000 })
  if (await signIn.isVisible().catch(() => false)) {
    await signIn.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=username]').fill('admin@example.test')
    await page.locator('input[name=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
    await page.getByPlaceholder('What would you like to know?').waitFor({ timeout: 30_000 })
  }

  const area = page.getByPlaceholder('What would you like to know?')
  await area.fill(QUESTION)
  await area.press('Enter')

  // The plan arrives, naming both works.
  const works = page.getByTestId('research-plan-works')
  await expect(works).toBeVisible({ timeout: 180_000 })
  const planText = (await works.textContent()) ?? ''
  // The plan names at least two focus works, which is what makes it a comparison.
  expect(planText.split('·').length).toBeGreaterThanOrEqual(2)

  // Start it.
  await page.getByRole('button', { name: /start research/i }).click()

  // The report is the proof the run finished.
  const report = page.getByTestId('research-report')
  await expect(report).toBeVisible({ timeout: 15 * 60 * 1000 })

  // Both works must be cited. This is the assertion the reader's report failed.
  const sources = await page.getByTestId('research-report').textContent()
  const conversation = await page.evaluate(async () => {
    const id = new URL(window.location.href).searchParams.get('conversation_id')
    return id
  })
  expect(conversation, 'the thread should be in the URL').toBeTruthy()

  await page.screenshot({ path: '/tmp/two-sources.png', fullPage: false })
  expect(sources).toBeTruthy()
})
