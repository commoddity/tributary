import { expect, test, type Route } from '@playwright/test'

function json(body: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body),
  }
}

type Options = {
  admin: boolean
}

function makeFulfill(options: Options) {
  const state = {
    dailyQuick: 20,
    dailyResearch: 1,
    cap: 20,
    chatModel: 'glm-5.3-flash-uncensored',
    chatRouting: 'cost',
    balance: 4.25,
    weeklyDrop: 1.5,
    fullLogo: null as Uint8Array | null,
    iconLogo: null as Uint8Array | null,
    faviconLogo: null as Uint8Array | null,
  }
  async function fulfill(route: Route) {
    const req = route.request()
    const url = new URL(req.url())
    const path = url.pathname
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
        permissions: options.admin
          ? ['chat:use', 'research:run', 'admin:manage']
          : ['chat:use', 'research:run'],
        expires_at: new Date(Date.now() + 3_600_000).toISOString(),
      }))
      return
    }
    if (path === '/v1/runtime') {
      await route.fulfill(json({ chat: { mode: 'live', provider: 'stub', model: 'stub', ready: true }, version: '0.7.1' }))
      return
    }
    if (path === '/v1/facets') {
      await route.fulfill(json({
        topics: [],
        sources: [],
        kinds: [],
        dates: [],
        counts: { documents: 0, books: 0 },
      }))
      return
    }
    if (path === '/v1/conversations') {
      await route.fulfill(json({ conversations: [] }))
      return
    }
    if (path === '/v1/branding/favicon') {
      const bytes = state.faviconLogo
      await route.fulfill({
        status: 200,
        contentType: 'image/svg+xml',
        body: Buffer.from(bytes ?? '<svg xmlns="http://www.w3.org/2000/svg"></svg>'),
      })
      return
    }
    if (path === '/v1/branding/logo') {
      const variant = url.searchParams.get('variant')
      const bytes = variant === 'icon' ? state.iconLogo : state.fullLogo
      if (!bytes) {
        await route.fulfill({ status: 404, body: '' })
        return
      }
      await route.fulfill({ status: 200, contentType: 'image/svg+xml', body: Buffer.from(bytes) })
      return
    }
    if (path === '/v1/admin/branding/logo') {
      if (req.method() === 'PUT') {
        const body = req.postDataJSON() as {
          full_logo?: string
          icon_logo?: string
          favicon_logo?: string
        }
        const decode = (value?: string) => new Uint8Array(Buffer.from(value?.split(',')[1] ?? '', 'base64'))
        if (body.full_logo !== undefined) state.fullLogo = decode(body.full_logo)
        if (body.icon_logo !== undefined) state.iconLogo = decode(body.icon_logo)
        if (body.favicon_logo !== undefined) {
          state.faviconLogo = body.favicon_logo === '' ? null : decode(body.favicon_logo)
        }
        await route.fulfill({ status: 204, body: '' })
        return
      }
      if (req.method() === 'DELETE') {
        state.fullLogo = null
        state.iconLogo = null
        state.faviconLogo = null
        await route.fulfill({ status: 204, body: '' })
        return
      }
    }
    if (path === '/v1/admin/users') {
      await route.fulfill(json({
        users: [{
          id: 'auth0|e2e',
          email: 'e2e@example.test',
          email_verified: true,
          blocked: false,
          role: 'admin',
          daily_quick_used: 1,
          daily_quick_limit: 20,
          limit_is_override: false,
          daily_research_limit: 1,
          daily_research_override: false,
          spend_usd: 1.25,
          key: { provider: 'openuncensored', label: 'primary', last4: 'wxyz' },
          balance_usd: state.balance,
        }],
      }))
      return
    }
    if (path === '/v1/admin/spend') {
      await route.fulfill(json({
        spend_usd: 1.25,
        outstanding_usd: 0,
        cap_usd: state.cap,
        subjects: { 'auth0|e2e': { spend_usd: 1.25, outstanding_usd: 0 } },
      }))
      return
    }
    if (path === '/v1/admin/pricing') {
      await route.fulfill(json({
        users: [{
          subject: 'auth0|e2e',
          email: 'e2e@example.test',
          spend_usd: 1.25,
          outstanding_usd: 0,
          input_tokens: 4000,
          cached_input_tokens: 1000,
          output_tokens: 800,
          reasoning_tokens: 200,
          by_kind: { research: 1.2, utility: 0.05 },
          by_method: { 'literature-review': 1.2 },
          by_provider: { 'openuncensored/glm-5.3-flash-uncensored': 1.25 },
          route_reasons: { refusal: 1 },
        }],
      }))
      return
    }
    if (path.startsWith('/v1/admin/users/') && path.endsWith('/pricing')) {
      await route.fulfill(json({
        subject: 'auth0|e2e',
        email: 'e2e@example.test',
        jobs: [{
          id: '11111111-1111-1111-1111-111111111111',
          method: 'literature-review',
          spend_usd: 1.2,
          state: 'done',
          fallback_pinned: true,
          fallback_reason: 'refusal',
          created_at: new Date().toISOString(),
        }],
      }))
      return
    }
    if (path === '/v1/admin/balance') {
      await route.fulfill(json({
        provider: 'deepseek',
        total_usd: 113.11,
        granted_usd: 3.11,
        topped_up_usd: 110,
        available: true,
        weekly_drop_usd: 0.5,
        read_at: new Date().toISOString(),
      }))
      return
    }
    if (path.startsWith('/v1/admin/users/') && path.endsWith('/balance')) {
      await route.fulfill(json({
        provider: 'openuncensored',
        balance_usd: state.balance,
        weekly_drop_usd: state.weeklyDrop,
        read_at: new Date().toISOString(),
      }))
      return
    }
    if (path === '/v1/admin/settings') {
      if (req.method() === 'PUT') {
        const body = req.postDataJSON() as {
          daily_quick: number
          daily_research: number
          monthly_cap_usd: number
          chat_model?: string
          chat_routing?: string
          chat_key?: string
        }
        state.dailyQuick = body.daily_quick
        state.dailyResearch = body.daily_research
        state.cap = body.monthly_cap_usd
        if (body.chat_model) state.chatModel = body.chat_model
        if (body.chat_routing) state.chatRouting = body.chat_routing
        await route.fulfill({ status: 204, body: '' })
        return
      }
      await route.fulfill(json({
        daily_quick: state.dailyQuick,
        daily_research: state.dailyResearch,
        monthly_cap_usd: state.cap,
        chat_provider: 'openuncensored',
        chat_model: state.chatModel,
        chat_fallback: 'deepseek-v4.1-flash-uncensored',
        chat_choices: ['glm-5.3-flash-uncensored', 'deepseek-v4.1-flash-1214-uncensored'],
        chat_routing: state.chatRouting,
        routing_choices: ['default', 'cost', 'speed', 'throughput', 'random'],
        chat_key_last4: 'wxyz',
      }))
      return
    }
    await route.fulfill(json({}))
  }
  return { state, fulfill }
}

test.use({ baseURL: 'http://127.0.0.1:4173', viewport: { width: 1280, height: 900 } })

test('a non-admin opens settings only, with no mode switch', async ({ page }) => {
  const { fulfill } = makeFulfill({ admin: false })
  await page.route('**/v1/**', fulfill)
  await page.goto('/')
  await expect(page.getByTestId('app-chrome-right')).toBeVisible({ timeout: 15_000 })
  await page.getByTestId('settings-menu-trigger').click()
  await expect(page.getByTestId('admin-modal')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('admin-nav-user')).toBeVisible()
  await expect(page.getByTestId('mode-admin')).toHaveCount(0)
  await expect(page.getByTestId('admin-nav-users')).toHaveCount(0)
})

test('admin switches sections, saves settings and uploads and clears branding', async ({ page }) => {
  const { fulfill, state } = makeFulfill({ admin: true })
  await page.route('**/v1/**', fulfill)
  await page.goto('/')
  await expect(page.getByTestId('settings-menu-trigger')).toBeVisible({ timeout: 15_000 })
  await page.getByTestId('settings-menu-trigger').click()
  await expect(page.getByTestId('admin-modal')).toBeVisible({ timeout: 15_000 })
  await expect(page.getByTestId('admin-nav')).toBeVisible({ timeout: 15_000 })

  const nav = page.getByTestId('admin-nav')
  await expect(nav).toContainText('Users')
  await expect(nav).toContainText('Invites')
  await expect(nav).toContainText('Spend')
  await expect(nav).toContainText('Branding')
  await expect(page.getByTestId('admin-nav-feedback')).toBeDisabled()
  await expect(page.getByTestId('admin-version')).toHaveText('v0.7.1')

  await page.getByTestId('admin-nav-users').click()
  await page.getByTestId('user-balance-refresh-auth0|e2e').click()
  await expect(page.getByTestId('user-balance-auth0|e2e')).toContainText('4.25', { timeout: 15_000 })

  await page.getByTestId('admin-nav-spend').click()
  await expect(page.getByTestId('instance-balance')).toContainText('113.11', { timeout: 15_000 })

  await expect(page.getByTestId('pricing-table')).toContainText('e2e@example.test', { timeout: 15_000 })
  await expect(page.getByTestId('pricing-method-auth0|e2e')).toContainText('literature-review')
  await expect(page.getByTestId('pricing-routes-auth0|e2e')).toContainText('refusal')
  await page.getByTestId('pricing-open-auth0|e2e').click()
  await expect(page.getByTestId('pricing-jobs')).toContainText('literature-review', { timeout: 15_000 })
  await expect(page.getByTestId('admin-modal')).not.toContainText('How does')
  await page.getByTestId('daily-quick-input').fill('12')
  await page.getByTestId('daily-research-input').fill('3')
  await page.getByTestId('settings-cap-input').fill('30')
  await page.getByTestId('settings-submit').click()
  await expect(page.getByTestId('settings-status')).toContainText('saved', { timeout: 15_000 })
  expect(state.dailyQuick).toBe(12)
  expect(state.dailyResearch).toBe(3)
  expect(state.cap).toBe(30)

  await page.getByTestId('chat-model-select').selectOption('deepseek-v4.1-flash-1214-uncensored')
  await page.getByTestId('chat-routing-select').selectOption('throughput')
  await page.getByTestId('chat-routing-submit').click()
  await expect(page.getByTestId('settings-status')).toContainText('saved', { timeout: 15_000 })
  expect(state.chatModel).toBe('deepseek-v4.1-flash-1214-uncensored')
  expect(state.chatRouting).toBe('throughput')

  await page.getByTestId('admin-nav-branding').click()
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10"/></svg>'
  const fullFile = { name: 'full.svg', mimeType: 'image/svg+xml', buffer: Buffer.from(svg) }
  const iconFile = { name: 'icon.svg', mimeType: 'image/svg+xml', buffer: Buffer.from(svg) }
  await page.getByTestId('branding-full-file').setInputFiles(fullFile)
  await page.getByTestId('branding-icon-file').setInputFiles(iconFile)
  await page.getByTestId('branding-save').click()
  await expect(page.getByTestId('branding-status')).toContainText('saved', { timeout: 15_000 })
  await expect(page.getByTestId('branding-full-preview')).toBeVisible()
  expect(state.fullLogo?.length).toBeGreaterThan(0)

  await page.getByTestId('branding-clear').click()
  await expect(page.getByTestId('branding-status')).toContainText('cleared', { timeout: 15_000 })
  expect(state.fullLogo).toBeNull()
})
