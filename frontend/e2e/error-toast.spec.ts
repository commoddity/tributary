import { expect, test } from '@playwright/test'

test.use({ baseURL: 'http://127.0.0.1:5173' })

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

test('a failure arrives as a sentence with the cause behind a disclosure', async ({ page }) => {
  await signIn(page)

  await page.route('**/v1/research', async (route) => {
    if (route.request().method() !== 'POST') {
      await route.continue()
      return
    }
    await route.fulfill({
      status: 409,
      contentType: 'application/json',
      body: JSON.stringify({
        error: 'wrong_state',
        message: 'the job is not in a state that allows this',
      }),
    })
  })

  const area = page.locator('textarea[name="message"]')
  await area.fill('What does Rodney argue about extraction?')
  await area.press('Enter')

  const toast = page.getByTestId('toast')
  await expect(toast).toBeVisible({ timeout: 15_000 })

  const message = page.getByTestId('toast-message')
  await expect(message).toContainText('already moved on')
  await expect(message).not.toContainText('not in a state that allows this')
  const text = (await message.textContent()) ?? ''
  expect(text.trim()).toMatch(/^[A-Z].*\.$/)

  await expect(page.getByTestId('toast-detail')).toHaveCount(0)
  await page.getByTestId('toast-detail-toggle').click()
  await expect(page.getByTestId('toast-detail')).toContainText('not in a state that allows this')

  await page.screenshot({ path: '/tmp/toast-open.png' })
})
