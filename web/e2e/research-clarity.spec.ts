import { expect, test } from '@playwright/test'

/**
 * The four things a reader said were broken, checked in a real browser against
 * the live stack.
 *
 * These are not unit tests of a component: each one is a property of the whole
 * page. The question has to survive the reload that follows the plan, the
 * "change something" control has to lead somewhere a person can type, the plan
 * has to show reasons rather than search strings, and a running job has to look
 * like it is running.
 *
 * Run it against the Compose stack, not the unit-test origin:
 *
 *   TRIBUTARY_E2E_ORIGIN=http://127.0.0.1:5173 \
 *     yarn playwright test e2e/research-clarity.spec.ts
 *
 * The unit-test origin (4173) serves its own config and needs a stubbed OIDC
 * flow, which playback.spec.ts already covers for the reader. This file is
 * about the research surface end to end, so it uses the real sign-in.
 */
test.use({ baseURL: process.env.TRIBUTARY_E2E_ORIGIN || 'http://127.0.0.1:5173' })

test('a research question keeps its question, hides its queries, and edits in place', async ({ page }) => {
  await page.goto('/')

  // The auth server renders its own form, so this is a real redirect and a real
  // password, unlike the stubbed flow the playback spec uses.
  const signIn = page.getByRole('button', { name: /sign in/i })
  if (await signIn.isVisible().catch(() => false)) {
    await signIn.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=email], input[name=username]').first().fill('admin@example.test')
    await page.getByRole('button', { name: /continue|next|submit/i }).first().click()
    await page.locator('input[type=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
  }

  const question =
    'In How Europe Underdeveloped Africa, does Rodney present colonial extraction and post-independence dependence as one argument or two mechanisms?'
  await page.getByRole('button', { name: 'Research', exact: true }).click()
  await page.getByPlaceholder('What would you like to know?').fill(question)
  await page.getByPlaceholder('What would you like to know?').press('Enter')

  const plan = page.getByTestId('research-plan')
  await expect(plan).toBeVisible({ timeout: 150_000 })

  // 1. The question is in the thread, not only in the composer.
  await expect(page.getByTestId('research-plan-question')).toContainText(
    'How Europe Underdeveloped Africa',
  )

  // 2. The plan shows a reason per question and never the raw search strings.
  await expect(page.getByTestId('research-plan-rationale').first()).toBeVisible()
  await expect(page.getByText('Searches:')).toHaveCount(0)

  // 3. Change something opens an input the reader can type into.
  await page.getByRole('button', { name: 'Change something' }).click()
  const box = page.getByTestId('research-plan-instruction')
  await expect(box).toBeVisible()
  await expect(box).toBeFocused()
  await box.fill('Ask about the chapter numbers explicitly.')
  await expect(page.getByRole('button', { name: 'Apply the change' })).toBeEnabled()
  await page.screenshot({ path: 'test-results/research-plan.png', fullPage: true })

  // 4. Starting the job shows live progress rather than a frozen page.
  await page.getByRole('button', { name: 'Cancel' }).click()
  await page.getByRole('button', { name: 'Start research' }).click()
  await expect(page.getByTestId('research-status')).toBeVisible({ timeout: 30_000 })
  await expect(page.getByTestId('research-status')).toContainText(
    /Reading the corpus|Writing the report|Checking/,
    { timeout: 150_000 },
  )
  await page.screenshot({ path: 'test-results/research-running.png', fullPage: true })
})

