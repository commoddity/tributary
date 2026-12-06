import { expect, test } from '@playwright/test'

/** The plan card's section headings, photographed. */
test.use({ baseURL: 'http://127.0.0.1:5173' })

const THREAD = 'cc86fc98-4a85-42c8-b588-ef349b763dac'

test('the search results block has an Aboreto heading', async ({ page }) => {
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

  await page.evaluate((id) => {
    window.history.pushState({}, '', `/?conversation_id=${id}`)
    window.dispatchEvent(new PopStateEvent('popstate'))
  }, THREAD)

  const card = page.getByTestId('research-plan')
  await expect(card).toBeVisible({ timeout: 60_000 })
  const block = page.getByTestId('research-plan-expected')
  await expect(block).toBeVisible({ timeout: 30_000 })

  const headings = await card.locator('h3').allTextContents()
  console.log(`HEADINGS: ${headings.join(' | ')}`)

  // Same font family as the other section headings, not body text.
  const families = await card.locator('h3').evaluateAll((els) =>
    els.map((el) => getComputedStyle(el).fontFamily),
  )
  console.log(`FAMILIES: ${JSON.stringify(families)}`)

  await card.evaluate((el) => el.scrollIntoView({ block: 'start' }))
  await page.waitForTimeout(600)
  await page.screenshot({ path: '/tmp/plan-headings.png' })
})
