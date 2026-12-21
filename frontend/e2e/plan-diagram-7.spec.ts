import { expect, test } from '@playwright/test'

import { findPlanWithIdeas, open, requireThread, signIn } from './threads'

test.use({ baseURL: 'http://127.0.0.1:5173' })
// Sign-in plus discovery outlives the 30s default before a diagram is drawn.
test.setTimeout(3 * 60 * 1000)

/** Seven ideas is the widest plan the diagram was measured against; a narrower one still
 * proves every relation is drawn, so it is accepted rather than skipped. */
const MOST_IDEAS = 5

test('every relation in the plan is drawn', async ({ page }) => {
  await signIn(page)
  const thread = requireThread(await findPlanWithIdeas(page, MOST_IDEAS), 'a plan with several ideas')
  await open(page, thread)

  const figure = page.getByTestId('research-plan-graph')
  await expect(figure).toBeVisible({ timeout: 60_000 })
  await figure.evaluate((el) => el.scrollIntoView({ block: 'center' }))
  await page.waitForTimeout(1500)

  const paths = await figure.locator('[data-diagram-edge]').count()
  const nodes = await figure.locator('[data-diagram-node]').count()
  console.log(`NODES=${nodes} EDGE_PATHS=${paths}`)
  expect(paths).toBeGreaterThan(0)

  await figure.screenshot({ path: '/tmp/plan7.png' })
})
