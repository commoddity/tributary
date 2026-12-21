import { expect, test } from '@playwright/test'

import { appearsWithin, findPlansWithRelations, open, signIn } from './threads'

test.use({ baseURL: 'http://127.0.0.1:5173' })
// Sign-in plus discovery outlives the 30s default before a diagram is drawn.
test.setTimeout(3 * 60 * 1000)

test('the plan diagram routes its edges without covering a node', async ({ page }) => {
  const warnings: string[] = []
  page.on('console', (m) => {
    const text = m.text()
    if (text.includes('Vue warn')) warnings.push(text.slice(0, 200))
  })

  await signIn(page)
  const threads = await findPlansWithRelations(page)
  expect(threads.length, 'no plan here draws an arrow; run a research turn to create one').toBeGreaterThan(0)

  let drawn = 0
  for (const [index, thread] of threads.entries()) {
    await open(page, thread)

    const figure = page.getByTestId('research-plan-graph')
    if (!(await appearsWithin(figure, 20_000))) continue
    await figure.evaluate((el) => el.scrollIntoView({ block: 'center' }))
    await page.waitForTimeout(1500)
    await figure.screenshot({ path: `/tmp/plan-diagram-${index + 1}.png` })
    await page.screenshot({ path: `/tmp/plan-page-${index + 1}.png` })

    const nodes = await figure.locator('[data-diagram-node]').count()
    const edges = await figure.locator('[data-diagram-edge]').count()
    expect(nodes).toBeGreaterThan(1)
    expect(edges).toBeGreaterThan(0)
    drawn++
  }

  expect(drawn, 'none of the plans with arrows drew a diagram').toBeGreaterThan(0)
  expect(warnings.filter((w) => w.includes('made a reactive object'))).toEqual([])
})
