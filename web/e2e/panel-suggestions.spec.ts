import { expect, test } from '@playwright/test'

/**
 * The Modify panel offering the corpus's own sources.
 *
 * The reader's report: the card previewed five relevant works read-only, the panel
 * is the only place a source can be added, and the two were never connected. This
 * checks the bridge in a real browser.
 *
 *   TRIBUTARY_E2E_LIVE=1 yarn playwright test e2e/panel-suggestions.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })
test.setTimeout(8 * 60 * 1000)

test('the panel offers the previewed works as one-click sources', async ({ page }) => {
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

  // Open a plan that is already awaiting review. Planning takes minutes and this
  // check is about the panel, not the planner.
  await page.evaluate(() => {
    window.history.pushState({}, '', '/?conversation_id=cc86fc98-4a85-42c8-b588-ef349b763dac')
    window.dispatchEvent(new PopStateEvent('popstate'))
  })

  await expect(page.getByTestId('research-plan')).toBeVisible({ timeout: 60_000 })

  // The panel is collapsible and starts closed when there are no unsaved changes,
  // so open it before looking for anything inside it.
  const header = page.getByRole('button', { name: /Modify Research Plan/i })
  if (await header.isVisible().catch(() => false)) {
    const expanded = await header.getAttribute('aria-expanded')
    if (expanded === 'false') {
      await header.click()
    }
  }

  const suggestions = page.getByTestId('research-plan-suggestions')
  await expect(suggestions).toBeVisible({ timeout: 30_000 })
  const buttons = suggestions.locator('button')
  const count = await buttons.count()
  expect(count).toBeGreaterThan(0)
  const titles = await buttons.allTextContents()
  console.log(`SUGGESTIONS (${count}): ${titles.join(' | ')}`)

  // Clicking one stages it. The button then leaves the suggestion list, because a
  // staged work is no longer something worth suggesting — so count from a fresh
  // locator rather than reusing a handle to a node that is about to be removed.
  const first = titles[0]!.replace(/^\+\s*/, '').trim()
  await buttons.first().click()

  // The staged marker appears, and the suggestion for that same work is gone.
  await expect(page.getByText('(will be added)').first()).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('research-plan-suggestions')).not.toContainText(first, {
    timeout: 10_000,
  })

  // A viewport screenshot, not an element one: element screenshots of a node
  // inside the scrolling panel hung the run rather than failing it.
  await page.screenshot({ path: '/tmp/panel-suggestions.png' })
})
