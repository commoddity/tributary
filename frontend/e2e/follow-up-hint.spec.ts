import { expect, test } from '@playwright/test'

/**
 * The composer's hint on a reloaded thread, in a real browser.
 *
 * The reader's complaint was that a thread with real work in it still showed the
 * blank-page hint at the one place they act next. Reloading made it worse: the live
 * job state is empty then, so a job that was still reading looked like nothing at
 * all — blank hint, composer enabled, and the question that followed was refused.
 *
 * Against the Compose stack:
 *
 *   TRIBUTARY_E2E_LIVE=1 yarn playwright test e2e/follow-up-hint.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })

// The signed-in account's own thread. Its plan job was running when this was
// written, which is the state the reload used to lose. The hint is computed from
// whatever the server reports, so the spec passes on any state except "blank".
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

  // The blank case first, so the assertion below means something. On a new chat the prompt
  // is on the start screen, and its placeholder asks for a research query.
  await expect(page.locator('[data-testid="new-research-session"] textarea')).toBeVisible()

  await open(page, THREAD)

  // The hint names one of the thread's real states. Waiting on the pattern itself rather
  // than on "a textarea" is what makes this reliable: the composer is swapped out while the
  // plan panel is showing, and an earlier handle goes stale.
  const named = page.locator(
    'textarea[placeholder*="Reading the corpus"],' +
    'textarea[placeholder*="follow-up"],' +
    'textarea[placeholder*="fresh research plan"],' +
    'textarea[placeholder*="Drafting a plan"],' +
    'textarea[placeholder*="Applying your change"]',
  )
  await expect(named).toHaveCount(1, { timeout: 30_000 })
  // And the start screen's own prompt is gone: a thread is not a new session, so the blank
  // hint must not be the one at the place the reader acts next.
  await expect(page.locator('[data-testid="new-research-session"] textarea')).toHaveCount(0)

  await page.screenshot({ path: '/tmp/follow-up-hint.png' })
})
