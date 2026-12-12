import { expect, test } from '@playwright/test'

test.use({ baseURL: process.env.TRIBUTARY_E2E_ORIGIN || 'http://127.0.0.1:5173' })

test('a research question keeps its question, hides its queries, and edits in place', async ({ page }) => {
  await page.goto('/')

  const signIn = page.getByRole('button', { name: /sign in/i })
  if (await signIn.isVisible().catch(() => false)) {
    await signIn.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=username]').fill('admin@example.test')
    await page.locator('input[name=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
    await page.locator('textarea[name="message"]').waitFor({ timeout: 30_000 })
  }

  const question = 'How do the sources in this library describe uneven economic growth?'
  await page.locator('textarea[name="message"]').fill(question)
  await page.locator('textarea[name="message"]').press('Enter')

  const plan = page.getByTestId('research-plan')
  await expect(plan).toBeVisible({ timeout: 150_000 })

  await expect(page.getByTestId('research-question')).toContainText('uneven economic growth')

  await expect(page.getByTestId('research-plan-rationale').first()).toBeVisible()
  await expect(page.getByText('Searches:')).toHaveCount(0)

  const graph = page.getByTestId('research-plan-graph')
  await expect(graph).toBeVisible()
  const fits = await page.evaluate(() => {
    const el = document.querySelector('.plan-flow') as HTMLElement | null
    if (!el) return null
    return { sw: el.scrollWidth, cw: el.clientWidth, sh: el.scrollHeight, ch: el.clientHeight }
  })
  expect(fits).not.toBeNull()
  expect(fits!.sw).toBeLessThanOrEqual(fits!.cw)
  expect(fits!.sh).toBeLessThanOrEqual(fits!.ch)

  await expect(page.getByTestId('research-plan-works')).toBeVisible()
  await expect(page.getByTestId('research-plan-concepts')).toBeVisible()

  await page.getByTestId('research-plan-modify-toggle').click()
  const box = page.getByTestId('research-plan-instruction')
  await expect(box).toBeVisible()
  await box.fill('Ask about the chapter numbers explicitly.')
  await expect(page.getByTestId('research-plan-modify-apply')).toBeEnabled()
  await page.screenshot({ path: 'test-results/research-plan.png', fullPage: true })

  await page.getByTestId('research-plan-start').click()
  await page.getByTestId('research-plan-start-confirm').click()
  await expect(page.getByTestId('research-status')).toBeVisible({ timeout: 30_000 })
  await expect(page.getByTestId('research-status')).toContainText(
    /Reading the corpus|Writing the report|Checking/,
    { timeout: 150_000 },
  )
  await page.screenshot({ path: 'test-results/research-running.png', fullPage: true })

  await expect(page.getByTestId('research-report')).toBeVisible({ timeout: 600_000 })
  const clarify = page.getByRole('radio', { name: 'Answer from this report' })
  const further = page.getByRole('radio', { name: 'Research more' })
  await expect(clarify).toBeVisible()
  await expect(further).toBeVisible()
  await expect(clarify).toHaveAttribute('aria-checked', 'true')
  await page.screenshot({ path: 'test-results/research-follow-up.png', fullPage: true })
})
