import { expect, test, type Route } from '@playwright/test'

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
}

async function fulfill(route: Route) {
  const path = new URL(route.request().url()).pathname
  if (path === '/v1/auth/config') {
    await route.fulfill(json({
      issuer: 'https://auth.example.test/',
      client_id: 'tributary-web',
      audience: 'https://api.example.test',
      redirect_uri: 'http://127.0.0.1:4173/v1/auth/callback',
      logout_redirect_uri: 'http://127.0.0.1:4173/',
    }))
    return
  }
  if (path === '/v1/auth/session') {
    await route.fulfill(json({
      subject: 'auth0|e2e',
      permissions: ['chat:use', 'research:run', 'admin:manage'],
      expires_at: new Date(Date.now() + 3_600_000).toISOString(),
    }))
    return
  }
  if (path === '/v1/runtime') {
    await route.fulfill(json({ chat: { mode: 'live', provider: 'stub', model: 'stub', ready: true } }))
    return
  }
  if (path === '/v1/facets') {
    await route.fulfill(json({
      topics: [],
      sources: [{ id: 'pg-1', name: 'Public Domain Shelf', count: 12 }],
      kinds: [{ kind: 'book', count: 12 }],
      dates: [],
      counts: { documents: 12, books: 12 },
    }))
    return
  }
  if (path === '/v1/usage/me') {
    await route.fulfill(json({
      daily_quick_limit: 5,
      daily_quick_used: 2,
      daily_research_limit: 3,
      daily_research_used: 1,
      research_plans_today: 1,
      research_plans_all_time: 4,
    }))
    return
  }
  if (path === '/v1/research/methods') {
    await route.fulfill(json({
      methods: [
        { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add', requirement: '' },
      ],
    }))
    return
  }
  if (path === '/v1/research/suggestions') {
    await route.fulfill(json({ pools: { 'literature-review': [{ question: 'What is in this library?' }] } }))
    return
  }
  if (path === '/v1/conversations') {
    await route.fulfill(json({ conversations: [] }))
    return
  }
  await route.fulfill(json({}))
}

async function open(page: import('@playwright/test').Page) {
  await page.route('**/v1/**', fulfill)
  await page.goto('/')
  await expect(page.locator('textarea[name="message"]')).toBeVisible({ timeout: 15_000 })
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

test('floating capsules toggle the sidebar and source panel with no side rails', async ({ page }) => {
  await open(page)

  await expect(page.locator('header[data-testid="app-header"]')).toHaveCount(0)
  await expect(page.locator('.w-9')).toHaveCount(0)

  const left = page.getByTestId('app-chrome-left')
  const right = page.getByTestId('app-chrome-right')
  await expect(left).toBeVisible()
  await expect(right).toBeVisible()
  await expect(left).toHaveCSS('position', 'fixed')
  await expect(right).toHaveCSS('position', 'fixed')

  await expect(page.locator('aside[aria-label="Conversations"]')).toBeVisible()
  await page.getByTestId('sidebar-toggle').click()
  await expect(page.locator('aside[aria-label="Conversations"]')).toHaveCount(0)
  await expect(page.getByTestId('brand-icon')).toBeVisible()
  await page.getByTestId('brand-icon').click()
  await expect(page.locator('aside[aria-label="Conversations"]')).toBeVisible()
  await expect(page.getByTestId('brand-wide')).toBeVisible()
  await page.getByTestId('brand-wide').click()
  await expect(page.locator('aside[aria-label="Conversations"]')).toHaveCount(0)
  await page.getByTestId('brand-icon').click()
  await expect(page.locator('aside[aria-label="Conversations"]')).toBeVisible()

  const source = page.locator('aside[aria-label="Source"]')
  const sourceShownInitially = await source.isVisible()
  await page.getByTestId('source-toggle').click()
  await expect(source).toBeVisible({ visible: !sourceShownInitially })
  await page.getByTestId('source-toggle').click()
  await expect(source).toBeVisible({ visible: sourceShownInitially })
})

test('capsules stay clickable above the research setup blur', async ({ page }) => {
  await open(page)

  await page.getByTestId('scope-panel-toggle').click()
  await expect(page.getByTestId('scope-panel-float')).toBeVisible()
  await expect(page.getByTestId('app-chrome-right')).toBeVisible()

  await page.getByTestId('settings-menu-trigger').click()
  await expect(page.getByTestId('admin-modal')).toBeVisible()
  await expect(page.getByTestId('mode-admin')).toBeVisible()
  await expect(page.getByTestId('admin-nav-users')).toBeVisible()
  await expect(page.getByTestId('settings-sign-out')).toBeVisible()
  await page.getByTestId('mode-settings').click()
  await expect(page.getByTestId('admin-nav-user')).toBeVisible()
  await expect(page.getByTestId('settings-role')).toHaveText('Admin')
  await expect(page.getByTestId('settings-sign-out')).toBeVisible()
  await page.getByTestId('admin-nav-usage').click()
  await expect(page.getByTestId('usage-quick')).toHaveText('2/5')
  await expect(page.getByTestId('usage-plans-all-time')).toHaveText('4')
  await expect(page.getByTestId('settings-sign-out')).toBeVisible()
  await page.getByTestId('admin-nav-theme').click()
  await expect(page.getByTestId('theme-toggle')).toContainText(/Dark mode|Light mode/)
  await expect(page.getByTestId('settings-sign-out')).toBeVisible()
})

test('no capsules appear on the sign-in gate', async ({ page }) => {
  await page.route('**/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname
    if (path === '/v1/auth/config') {
      await route.fulfill(json({
        issuer: 'https://auth.example.test/',
        client_id: 'tributary-web',
        audience: 'https://api.example.test',
        redirect_uri: 'http://127.0.0.1:4173/v1/auth/callback',
        logout_redirect_uri: 'http://127.0.0.1:4173/',
      }))
      return
    }
    if (path === '/v1/auth/session') {
      await route.fulfill({ status: 401, contentType: 'application/json', body: '{}' })
      return
    }
    await route.fulfill(json({}))
  })
  await page.goto('/')
  await expect(page).toHaveURL(/\/v1\/auth\/login\?return_to=/, { timeout: 15_000 })
  await expect(page.getByTestId('app-chrome-left')).toHaveCount(0)
  await expect(page.getByTestId('app-chrome-right')).toHaveCount(0)
})
