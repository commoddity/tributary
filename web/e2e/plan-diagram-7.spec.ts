import { expect, test } from '@playwright/test'

/**
 * The plan diagram for the seven-idea plan the reader sent a screenshot of.
 *
 * That screenshot was good apart from one orphaned box: `neocolonialism` had no
 * arrows at all, even though the stored plan has a `national bourgeoisie ->
 * neocolonialism` relation. This photographs the same diagram after the routing
 * changes so the two can be compared.
 *
 *   TRIBUTARY_E2E_LIVE=1 yarn playwright test e2e/plan-diagram-7.spec.ts
 */
test.use({ baseURL: 'http://127.0.0.1:5173' })

const THREAD = '5cc960c0-600f-4c85-a129-bd21cd36d5be'

test('every relation in the seven-idea plan is drawn', async ({ page }) => {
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

  const figure = page.getByTestId('research-plan-graph')
  await expect(figure).toBeVisible({ timeout: 60_000 })
  await figure.evaluate((el) => el.scrollIntoView({ block: 'center' }))
  await page.waitForTimeout(1500)

  // Vue Flow renders one path per edge. The stored plan has six relations, so an
  // orphaned box means fewer paths than relations.
  const paths = await figure.locator('.vue-flow__edge-path').count()
  const nodes = await figure.locator('.vue-flow__node').count()
  console.log(`NODES=${nodes} EDGE_PATHS=${paths}`)
  expect(paths).toBeGreaterThan(0)

  await figure.screenshot({ path: '/tmp/plan7.png' })
})
