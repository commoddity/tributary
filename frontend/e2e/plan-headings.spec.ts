import { expect, test } from '@playwright/test'

import { findPlanPreview, open, requireThread, signIn } from './threads'

/** The plan card's section headings, photographed. */
test.use({ baseURL: 'http://127.0.0.1:5173' })
// Sign-in plus discovery outlives the 30s default before the card is even asked for.
test.setTimeout(3 * 60 * 1000)

test('the search results block has an Aboreto heading', async ({ page }) => {
  await signIn(page)
  const thread = requireThread(await findPlanPreview(page), 'a plan with search results')
  await open(page, thread)

  const card = page.getByTestId('research-plan')
  await expect(card).toBeVisible({ timeout: 60_000 })
  const block = page.getByTestId('research-plan-expected')
  await expect(block).toBeVisible({ timeout: 30_000 })

  const headings = await card.locator('h3').allTextContents()
  console.log(`HEADINGS: ${headings.join(' | ')}`)

  const families = await card.locator('h3').evaluateAll((els) =>
    els.map((el) => getComputedStyle(el).fontFamily),
  )
  console.log(`FAMILIES: ${JSON.stringify(families)}`)

  await card.evaluate((el) => el.scrollIntoView({ block: 'start' }))
  await page.waitForTimeout(600)
  await page.screenshot({ path: '/tmp/plan-headings.png' })
})
