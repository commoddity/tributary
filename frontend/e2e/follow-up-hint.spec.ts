import { expect, test } from '@playwright/test'

test.use({ baseURL: 'http://127.0.0.1:5173' })

const THREAD = 'd0c7adb2-ea4c-4873-9f7b-3e63cba50859'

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

/** open goes to a thread inside the app; a second goto would re-spend the PKCE exchange. */
async function open(page: import('@playwright/test').Page, id: string) {
  await page.evaluate((conversation) => {
    window.history.pushState({}, '', `/?conversation_id=${conversation}`)
    window.dispatchEvent(new PopStateEvent('popstate'))
  }, id)
}

test('a reloaded thread names its state instead of offering a blank page', async ({ page }) => {
  await signIn(page)

  await expect(page.locator('[data-testid="new-research-session"] textarea')).toBeVisible()

  await open(page, THREAD)

  const named = page.locator(
    'textarea[placeholder*="Reading the corpus"],' +
    'textarea[placeholder*="follow-up"],' +
    'textarea[placeholder*="fresh research plan"],' +
    'textarea[placeholder*="Drafting a plan"],' +
    'textarea[placeholder*="Applying your change"]',
  )
  await expect(named).toHaveCount(1, { timeout: 30_000 })
  await expect(page.locator('[data-testid="new-research-session"] textarea')).toHaveCount(0)

  await page.screenshot({ path: '/tmp/follow-up-hint.png' })
})
