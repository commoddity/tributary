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
  // password, unlike the stubbed flow the playback spec uses. It is one page
  // with both fields and one Continue button, not two steps.
  const signIn = page.getByRole('button', { name: /sign in/i })
  if (await signIn.isVisible().catch(() => false)) {
    await signIn.click()
    await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
    await page.locator('input[name=username]').fill('admin@example.test')
    await page.locator('input[name=password]').fill('Local-Admin-Password-1')
    await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
    await page.getByPlaceholder('What would you like to know?').waitFor({ timeout: 30_000 })
  }

  // A generic question: the checks below are about the research surface, not about
  // what happens to be in the ingested corpus. Naming a specific work here made the
  // spec depend on that work being present.
  const question = 'How do the sources in this library describe uneven economic growth?'
  await page.getByPlaceholder('What would you like to know?').fill(question)
  await page.getByPlaceholder('What would you like to know?').press('Enter')

  const plan = page.getByTestId('research-plan')
  await expect(plan).toBeVisible({ timeout: 150_000 })

  // 1. The question is in the thread: the plan card does not restate it (that made
  // the plan look like a second question), so the pinned question above the card is
  // where a reader checks what was asked.
  await expect(page.getByTestId('research-question')).toContainText('uneven economic growth')

  // 2. The plan shows a reason per question and never the raw search strings.
  await expect(page.getByTestId('research-plan-rationale').first()).toBeVisible()
  await expect(page.getByText('Searches:')).toHaveCount(0)

  // 3. The graph is always visible, not behind a disclosure, and it fits without
  // scrolling in either direction.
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

  // 4. Works and authors are their own section, with a definition per idea.
  await expect(page.getByTestId('research-plan-works')).toBeVisible()
  await expect(page.getByTestId('research-plan-concepts')).toBeVisible()

  // 5. The Modify plan panel takes an instruction the reader can type into.
  // The panel is docked above the composer and collapses to a header, so it is
  // opened first; the instruction box only exists while it is open.
  await page.getByTestId('research-plan-modify-toggle').click()
  const box = page.getByTestId('research-plan-instruction')
  await expect(box).toBeVisible()
  await box.fill('Ask about the chapter numbers explicitly.')
  await expect(page.getByTestId('research-plan-modify-apply')).toBeEnabled()
  await page.screenshot({ path: 'test-results/research-plan.png', fullPage: true })

  // 6. Starting the job shows live progress rather than a frozen page. A staged
  // instruction makes the panel ask before it applies, which is the panel's own
  // contract, so the confirmation is part of the path rather than a surprise.
  await page.getByTestId('research-plan-start').click()
  await page.getByTestId('research-plan-start-confirm').click()
  await expect(page.getByTestId('research-status')).toBeVisible({ timeout: 30_000 })
  await expect(page.getByTestId('research-status')).toContainText(
    /Reading the corpus|Writing the report|Checking/,
    { timeout: 150_000 },
  )
  await page.screenshot({ path: 'test-results/research-running.png', fullPage: true })

  // 7. The report lands, and the composer carries the two follow-up actions with
  // Clarification selected. This is the F10 surface: the same job run above now
  // ends in a panel rather than a plain composer.
  await expect(page.getByTestId('research-report')).toBeVisible({ timeout: 600_000 })
  const clarify = page.getByRole('radio', { name: 'Answer from this report' })
  const further = page.getByRole('radio', { name: 'Research further' })
  await expect(clarify).toBeVisible()
  await expect(further).toBeVisible()
  await expect(clarify).toHaveAttribute('aria-checked', 'true')
  await page.screenshot({ path: 'test-results/research-follow-up.png', fullPage: true })
})

