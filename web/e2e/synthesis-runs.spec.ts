import { expect, test } from '@playwright/test'

/**
 * Multi-source synthesis, run for real.
 *
 * These questions name no single work: the point is that the flow finds its own
 * sources across the corpus, books and articles together, and argues across them.
 *
 * Costs real model calls and several minutes each. Never in the default suite:
 *
 *   TRIBUTARY_E2E_LIVE=1 TRIBUTARY_E2E_RESEARCH=1 \
 *     yarn playwright test e2e/synthesis-runs.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(25 * 60 * 1000)

const QUESTIONS = [
  'Is the national bourgeoisie a reliable agent of transformation against imperialism, or a class that inevitably brokers dependence? Take a position that holds both the revolutionary and the dependent cases together.',
  'Does non-violent resistance defeat imperialism more effectively than armed struggle, or does the doctrine of non-violence depend on conditions the colonised do not control? Argue from the corpus rather than from one author.',
  'Is multipolarity a genuine opening for national liberation, or does it reproduce dependency with a different metropolitan centre? Weigh the accounts against each other.',
]

async function signIn(page: import('@playwright/test').Page) {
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
}

for (const [index, question] of QUESTIONS.entries()) {
  test(`synthesis run ${index + 1}: ${question.slice(0, 40)}…`, async ({ page }) => {
    await signIn(page)

    const area = page.getByPlaceholder('What would you like to know?')
    await area.fill(question)
    await area.press('Enter')

    // The plan arrives. Record which works it named and how many are held: a plan
    // whose named works are mostly absent is the case the scope fix had to stop
    // from narrowing the whole run to one book.
    // A survey question legitimately produces a plan naming NO works — the whole
    // corpus is the subject. Waiting on the sources section timed out on exactly
    // that, which is a fault in this check, not in the app. Wait for the plan
    // itself, and note what it named when there is anything to note.
    const card = page.getByTestId('research-plan')
    await expect(card).toBeVisible({ timeout: 180_000 })
    const works = page.getByTestId('research-plan-works')
    const planText = (await works.count()) > 0 ? ((await works.textContent()) ?? '') : '(no works named)'
    console.log(`RUN ${index + 1} PLAN WORKS: ${planText}`)

    await page.getByRole('button', { name: /start research/i }).click()

    const report = page.getByTestId('research-report')
    await expect(report).toBeVisible({ timeout: 20 * 60 * 1000 })

    // How many distinct works the report actually cites. One is the failure the
    // reader reported; many is the property these questions exist to test.
    const sourcesButton = page.getByRole('button', { name: /View all Sources/i })
    if (await sourcesButton.isVisible().catch(() => false)) {
      await sourcesButton.click()
      await page.waitForTimeout(1000)
      const sourcesText = await page.locator('body').innerText()
      console.log(`RUN ${index + 1} SOURCES PANEL: ${sourcesText.slice(0, 2000)}`)
      await page.screenshot({ path: `/tmp/synthesis-${index + 1}-sources.png`, fullPage: false })
      await page.keyboard.press('Escape')
    }

    const reportText = (await report.textContent()) ?? ''
    console.log(`RUN ${index + 1} REPORT: ${reportText.slice(0, 6000)}`)
    await page.screenshot({ path: `/tmp/synthesis-${index + 1}.png`, fullPage: false })
    expect(reportText.length).toBeGreaterThan(200)
  })
}
