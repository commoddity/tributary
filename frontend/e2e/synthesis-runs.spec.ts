import { expect, test } from '@playwright/test'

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
}

for (const [index, question] of QUESTIONS.entries()) {
  test(`synthesis run ${index + 1}: ${question.slice(0, 40)}…`, async ({ page }) => {
    await signIn(page)

    const area = page.locator('textarea[name="message"]')
    await area.fill(question)
    await area.press('Enter')

    const card = page.getByTestId('research-plan')
    await expect(card).toBeVisible({ timeout: 180_000 })
    const works = page.getByTestId('research-plan-works')
    const planText = (await works.count()) > 0 ? ((await works.textContent()) ?? '') : '(no works named)'
    console.log(`RUN ${index + 1} PLAN WORKS: ${planText}`)

    await page.getByRole('button', { name: /start research/i }).click()

    const report = page.getByTestId('research-report')
    await expect(report).toBeVisible({ timeout: 20 * 60 * 1000 })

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
