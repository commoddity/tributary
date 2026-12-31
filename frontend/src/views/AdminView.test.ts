// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import AdminView from './AdminView.vue'
import type { AdminSpend, AdminUser, AdminSettings, PricingUser, UserPricing } from '@/lib/admin'

const users: AdminUser[] = [
  {
    id: 'auth0|a',
    email: 'a@example.test',
    role: 'reader',
    daily_quick_used: 2,
    daily_quick_limit: 20,
    limit_is_override: false,
    daily_research_limit: 1,
    daily_research_override: false,
    spend_usd: 1.5,
    blocked: false,
    email_verified: true,
    key: { provider: 'deepseek', label: 'primary', last4: 'abcd' },
  },
  {
    id: 'auth0|b',
    email: 'b@example.test',
    role: '',
    daily_quick_used: 0,
    daily_quick_limit: 5,
    limit_is_override: true,
    daily_research_limit: 2,
    daily_research_override: true,
    spend_usd: 0,
    blocked: false,
    email_verified: false,
    key: null,
  },
]

const spend: AdminSpend = {
  spend_usd: 3.25,
  outstanding_usd: 0.5,
  cap_usd: 20,
  subjects: { 'auth0|a': { spend_usd: 1.5, outstanding_usd: 0.5 } },
}
const settings: AdminSettings = { daily_quick: 20, daily_research: 1, monthly_cap_usd: 20 }

const pricing: PricingUser[] = [
  {
    subject: 'auth0|a',
    email: 'a@example.test',
    spend_usd: 1.5,
    outstanding_usd: 0.5,
    input_tokens: 4000,
    cached_input_tokens: 1000,
    output_tokens: 800,
    reasoning_tokens: 200,
    by_kind: { research: 1.4, utility: 0.1 },
    by_method: { 'literature-review': 1.4 },
    by_provider: { 'deepseek/flash': 1.1 },
    route_reasons: { refusal: 2 },
  },
]

const userPricing: UserPricing = {
  subject: 'auth0|a',
  email: 'a@example.test',
  jobs: [
    {
      id: '11111111-1111-1111-1111-111111111111',
      method: 'literature-review',
      spend_usd: 1.4,
      state: 'done',
      fallback_pinned: true,
      fallback_reason: 'refusal',
      created_at: '2026-12-20T10:00:00Z',
    },
  ],
}

function mountAdmin(overrides: Record<string, unknown> = {}) {
  return mount(AdminView, {
    props: {
      // The panel opens on the mode the reader can use; these tests cover the
      // admin sections, so the reader holds the admin permission.
      permissions: ['admin:manage'],
      loadUsers: async () => users,
      loadSpend: async () => spend,
      loadSettings: async () => settings,
      invite: async () => ({ id: 'auth0|new', ticket: 'https://auth.test/ticket/1' }),
      setRole: async () => {},
      setLimits: async () => {},
      saveSettings: async () => {},
      loadPricing: async () => pricing,
      loadUserPricing: async () => userPricing,
      ...overrides,
    },
  })
}

describe('AdminView', () => {
  it('lists users with their role and today\'s usage', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('a@example.test')
    expect(text).toContain('reader')
    expect(text).toContain('2')
    expect((wrapper.find('[data-testid="user-limit-auth0|a"]').element as HTMLInputElement).value).toBe('20')
  })

  it('marks a per-user override so it is distinguishable from the default', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    expect(wrapper.text().toLowerCase()).toMatch(/custom|override/)
  })

  it('shows month-to-date spend and the cap', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    expect(wrapper.text()).toContain('3.25')
    expect(wrapper.text()).toContain('$20.00')
  })

  it("shows each user's month-to-date spend in the users table", async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    expect(wrapper.text()).toContain('$1.50')
    expect(wrapper.text()).toContain('$0.00')
  })

  it('invites a user and shows the one-time ticket link', async () => {
    const invite = vi.fn(async () => ({ id: 'auth0|new', ticket: 'https://auth.test/ticket/1' }))
    const wrapper = mountAdmin({ invite })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-invites"]').trigger('click')
    await wrapper.find('[data-testid="invite-email"]').setValue('new@example.test')
    await wrapper.find('[data-testid="invite-submit"]').trigger('submit')
    await flushPromises()
    expect(invite).toHaveBeenCalledWith('new@example.test', 'reader')
    expect(wrapper.find('[data-testid="invite-ticket"]').text()).toContain('https://auth.test/ticket/1')
  })

  it('rejects a malformed email before calling the API', async () => {
    const invite = vi.fn()
    const wrapper = mountAdmin({ invite })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-invites"]').trigger('click')
    await wrapper.find('[data-testid="invite-email"]').setValue('not-an-email')
    await wrapper.find('[data-testid="invite-submit"]').trigger('submit')
    await flushPromises()
    expect(invite).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="invite-error"]').text()).toMatch(/valid email/i)
  })

  it('shows an error state when loading fails', async () => {
    const wrapper = mountAdmin({
      loadUsers: async () => {
        throw new Error('boom')
      },
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="admin-error"]').text()).toMatch(/could not load/i)
  })

  it('shows a loading state before data arrives', () => {
    const wrapper = mountAdmin()
    expect(wrapper.find('[data-testid="admin-loading"]').exists()).toBe(true)
  })

  it('shows corpus stats as its own admin panel', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(JSON.stringify({
        documents: 12,
        chunks: 48,
        embedded_chunks: 44,
        pending_embedding: 1,
        database_size_bytes: 1024,
        kinds: [{ kind: 'book', count: 3 }],
        active_embedding: null,
      }), { status: 200 })),
    )
    const wrapper = mountAdmin()
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-corpus"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="corpus-stats-panel"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="corpus-stats-documents"]').text()).toBe('12')
    vi.unstubAllGlobals()
  })

  it('saves a changed cap', async () => {
    const saveSettings = vi.fn(async () => {})
    const wrapper = mountAdmin({ saveSettings })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await wrapper.find('[data-testid="cap-input"]').setValue('25')
    await wrapper.find('[data-testid="cap-submit"]').trigger('submit')
    await flushPromises()
    expect(saveSettings).toHaveBeenCalledWith({ daily_quick: 20, daily_research: 1, monthly_cap_usd: 25 })
  })

  it('changes the live chat model from the Spend section', async () => {
    const saveSettings = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveSettings,
      loadSettings: async () => ({
        ...settings,
        chat_provider: 'openuncensored',
        chat_model: 'glm-5.3-flash-uncensored',
        chat_fallback: 'deepseek-v4.1-flash-uncensored',
        chat_choices: ['glm-5.3-flash-uncensored', 'deepseek-v4.1-flash-1214-uncensored'],
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await wrapper.find('[data-testid="chat-model-select"]').setValue('deepseek-v4.1-flash-1214-uncensored')
    await wrapper.find('[data-testid="chat-model-submit"]').trigger('submit')
    await flushPromises()
    expect(saveSettings).toHaveBeenCalledWith(
      expect.objectContaining({ chat_model: 'deepseek-v4.1-flash-1214-uncensored' }),
    )
  })

  it('changes the router strategy and a new key from the Spend section', async () => {
    const saveSettings = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveSettings,
      loadSettings: async () => ({
        ...settings,
        chat_provider: 'openuncensored',
        chat_model: 'glm-5.3-flash-uncensored',
        chat_choices: ['glm-5.3-flash-uncensored'],
        chat_routing: 'cost',
        routing_choices: ['default', 'cost', 'speed', 'throughput', 'random'],
        chat_key_last4: 'wxyz',
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await wrapper.find('[data-testid="chat-routing-select"]').setValue('throughput')
    await wrapper.find('[data-testid="chat-key-input"]').setValue('sk-new-router-key')
    await wrapper.find('[data-testid="chat-routing-submit"]').trigger('submit')
    await flushPromises()
    expect(saveSettings).toHaveBeenCalledWith(
      expect.objectContaining({ chat_routing: 'throughput', chat_key: 'sk-new-router-key' }),
    )
  })

  it('shows the stored key only as its last four characters', async () => {
    const wrapper = mountAdmin({
      loadSettings: async () => ({
        ...settings,
        chat_provider: 'openuncensored',
        chat_model: 'glm-5.3-flash-uncensored',
        chat_choices: ['glm-5.3-flash-uncensored'],
        chat_routing: 'cost',
        routing_choices: ['default', 'cost'],
        chat_key_last4: 'wxyz',
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    const input = wrapper.find('[data-testid="chat-key-input"]')
    expect((input.element as HTMLInputElement).value).toBe('')
    expect(input.attributes('placeholder')).toContain('wxyz')
  })

  it('saves every field from the limits block in Spend', async () => {
    const saveSettings = vi.fn(async () => {})
    const wrapper = mountAdmin({ saveSettings })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await wrapper.find('[data-testid="daily-quick-input"]').setValue('12')
    await wrapper.find('[data-testid="daily-research-input"]').setValue('3')
    await wrapper.find('[data-testid="settings-cap-input"]').setValue('30')
    await wrapper.find('[data-testid="settings-submit"]').trigger('submit')
    await flushPromises()
    expect(saveSettings).toHaveBeenCalledWith({ daily_quick: 12, daily_research: 3, monthly_cap_usd: 30 })
  })

  it('shows a stored balance and the weekly drop on a user card', async () => {
    const wrapper = mountAdmin({
      loadUsers: async () => [
        { ...users[0], balance_usd: 4.25 },
        { ...users[1], balance_note: 'calls use the instance key' },
      ],
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-users"]').trigger('click')
    expect(wrapper.find('[data-testid="user-balance-auth0|a"]').text()).toContain('4.25')
    expect(wrapper.find('[data-testid="user-balance-auth0|b"]').text()).toContain('instance key')
  })

  it('refreshes one user balance on demand and shows the new figure', async () => {
    const refreshBalance = vi.fn(async () => ({
      provider: 'openuncensored',
      balance_usd: 9.75,
      weekly_drop_usd: 1.5,
    }))
    const wrapper = mountAdmin({
      loadUsers: async () => [{ ...users[0], balance_usd: 4.25 }, users[1]],
      refreshBalance,
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-users"]').trigger('click')
    await wrapper.find('[data-testid="user-balance-refresh-auth0|a"]').trigger('click')
    await flushPromises()
    expect(refreshBalance).toHaveBeenCalledWith('auth0|a')
    const line = wrapper.find('[data-testid="user-balance-auth0|a"]').text()
    expect(line).toContain('9.75')
    expect(line).toContain('1.50')
  })

  it('shows a failed refresh inline and keeps the button available', async () => {
    const refreshBalance = vi.fn(async () => {
      throw new Error('502')
    })
    const wrapper = mountAdmin({
      loadUsers: async () => [users[0]],
      refreshBalance,
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-users"]').trigger('click')
    await wrapper.find('[data-testid="user-balance-refresh-auth0|a"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="user-balance-auth0|a"]').text()).toContain('Could not read')
    expect(wrapper.find('[data-testid="user-balance-refresh-auth0|a"]').attributes('disabled')).toBeUndefined()
  })

  it('shows the instance DeepSeek balance with its expiring credit', async () => {
    const wrapper = mountAdmin({
      loadInstanceBalance: async () => ({
        provider: 'deepseek',
        total_usd: 113.11,
        granted_usd: 3.11,
        topped_up_usd: 110,
        available: true,
        weekly_drop_usd: 0.5,
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await flushPromises()
    const block = wrapper.find('[data-testid="instance-balance"]').text()
    expect(block).toContain('113.11')
    expect(block).toContain('3.11')
    expect(block).toContain('0.50')
  })

  it('renders the section nav and disables the Beta feedback placeholder', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    const nav = wrapper.find('[data-testid="admin-nav"]')
    expect(nav.text()).toContain('Users')
    expect(nav.text()).toContain('Invites')
    expect(nav.text()).toContain('Spend')
    expect(nav.text()).toContain('Branding')
    const feedback = wrapper.find('[data-testid="admin-nav-feedback"]')
    expect(feedback.exists()).toBe(true)
    expect(feedback.attributes('disabled')).toBeDefined()
    expect(wrapper.text()).not.toMatch(/F0\d/)
  })

  it('shows the signed-in email and when the session started', async () => {
    const wrapper = mountAdmin({
      permissions: [],
      email: 'reader@example.test',
      signedInAt: '2026-12-29T10:15:00Z',
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="settings-identity"]').text()).toBe('reader@example.test')
    const signedIn = wrapper.find('[data-testid="settings-signed-in-at"]').text()
    expect(signedIn).not.toBe('')
    expect(signedIn).not.toBe('Not recorded')
    expect(signedIn).toMatch(/2026/)
  })

  it('says so when the session start was not recorded', async () => {
    const wrapper = mountAdmin({ permissions: [], email: 'reader@example.test' })
    await flushPromises()
    expect(wrapper.find('[data-testid="settings-signed-in-at"]').text()).toBe('Not recorded')
  })

  it('marks the admin segment with a shield', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    const admin = wrapper.find('[data-testid="mode-admin"]')
    expect(admin.find('svg').exists()).toBe(true)
    expect(admin.classes().some((c) => c.includes('blue'))).toBe(true)
    expect(wrapper.find('[data-testid="mode-settings"]').find('svg').exists()).toBe(false)
  })

  it('switches modes from the segmented control', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    expect(wrapper.find('[data-testid="admin-nav-users"]').exists()).toBe(true)
    await wrapper.find('[data-testid="mode-settings"]').trigger('click')
    expect(wrapper.find('[data-testid="admin-nav-user"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="admin-nav-users"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="admin-nav-theme"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="admin-nav-usage"]').exists()).toBe(true)
  })

  it('hides the mode switch from a reader without the admin permission', async () => {
    const wrapper = mountAdmin({ permissions: [] })
    await flushPromises()
    expect(wrapper.find('[data-testid="mode-admin"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="admin-nav-user"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="admin-nav-users"]').exists()).toBe(false)
  })

  it('keeps sign out at the bottom of the side panel in every mode', async () => {
    const onSignOut = vi.fn()
    const wrapper = mountAdmin({ onSignOut, loadVersion: async () => 'v0.7.11' })
    await flushPromises()
    const signOut = wrapper.get('[data-testid="settings-sign-out"]')
    expect(signOut.text()).toBe('Sign out')
    expect(signOut.classes()).toContain('w-full')
    const footer = wrapper.get('[data-testid="admin-version"]').element.parentElement
    expect(footer?.contains(signOut.element)).toBe(true)
    expect(wrapper.find('[data-testid="settings-user"]').exists()).toBe(false)
    await signOut.trigger('click')
    expect(onSignOut).toHaveBeenCalledTimes(1)

    await wrapper.find('[data-testid="mode-settings"]').trigger('click')
    expect(wrapper.find('[data-testid="settings-sign-out"]').exists()).toBe(true)
    await wrapper.find('[data-testid="admin-nav-theme"]').trigger('click')
    expect(wrapper.find('[data-testid="settings-sign-out"]').exists()).toBe(true)
    await wrapper.find('[data-testid="admin-nav-usage"]').trigger('click')
    expect(wrapper.find('[data-testid="settings-sign-out"]').exists()).toBe(true)
  })

  it('always renders the version, in both modes', async () => {
    const wrapper = mountAdmin({ loadVersion: async () => 'v0.7.11' })
    await flushPromises()
    expect(wrapper.find('[data-testid="admin-version"]').text()).toBe('v0.7.11')
    await wrapper.find('[data-testid="mode-settings"]').trigger('click')
    expect(wrapper.find('[data-testid="admin-version"]').text()).toBe('v0.7.11')
  })

  it('shows the reader their own usage in the settings mode', async () => {
    const wrapper = mountAdmin({
      permissions: [],
      loadUsage: async () => ({
        daily_quick_used: 1,
        daily_quick_limit: 20,
        daily_research_used: 0,
        daily_research_limit: 1,
        research_plans_today: 2,
        research_plans_all_time: 7,
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-usage"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="usage-quick"]').text()).toBe('1/20')
    expect(wrapper.find('[data-testid="usage-plans-all-time"]').text()).toBe('7')
  })

  it('shows the build version at the bottom of the left panel', async () => {
    const wrapper = mountAdmin({ loadVersion: async () => '0.7.1' })
    await flushPromises()
    expect(wrapper.get('[data-testid="admin-version"]').text()).toBe('v0.7.1')
  })

  it('leaves a non-release version stamp unchanged', async () => {
    const wrapper = mountAdmin({ loadVersion: async () => 'dev' })
    await flushPromises()
    expect(wrapper.get('[data-testid="admin-version"]').text()).toBe('dev')
  })
})

describe('AdminView provider keys', () => {
  it('shows key metadata in the users table', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('primary')
    expect(text).toContain('abcd')
  })

  it('passes an optional key on invite and clears it after success', async () => {
    const invite = vi.fn(async () => ({ id: 'auth0|new', ticket: 'https://auth.test/ticket/1' }))
    const wrapper = mountAdmin({ invite })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-invites"]').trigger('click')
    await wrapper.find('[data-testid="invite-email"]').setValue('new@example.test')
    await wrapper.find('[data-testid="invite-key"]').setValue('sk-test-planted-invite-key-0009')
    await wrapper.find('[data-testid="invite-label"]').setValue('primary')
    await wrapper.find('[data-testid="invite-submit"]').trigger('submit')
    await flushPromises()
    expect(invite).toHaveBeenCalledWith('new@example.test', 'reader', 'sk-test-planted-invite-key-0009', 'primary')
    expect((wrapper.find('[data-testid="invite-key"]').element as HTMLInputElement).value).toBe('')
  })

  it('replaces a user key and clears the input', async () => {
    const setKey = vi.fn(async () => {})
    const wrapper = mountAdmin({ setKey })
    await flushPromises()
    await wrapper.find('[data-testid="user-key-input-auth0|a"]').setValue('sk-test-planted-replace-key-0010')
    await wrapper.find('[data-testid="user-key-label-auth0|a"]').setValue('rotated')
    await wrapper.find('[data-testid="user-key-submit-auth0|a"]').trigger('submit')
    await flushPromises()
    expect(setKey).toHaveBeenCalledWith('auth0|a', 'sk-test-planted-replace-key-0010', 'rotated')
    expect((wrapper.find('[data-testid="user-key-input-auth0|a"]').element as HTMLInputElement).value).toBe('')
  })
})

describe('AdminView branding', () => {
  it('uploads both logo variants as data URLs', async () => {
    const saveBranding = vi.fn(async () => {})
    const loadBranding = vi.fn(async () => ({ full: null, icon: null, favicon: null, ogImage: null, siteName: '', siteDescription: '', indexable: false }))
    const wrapper = mountAdmin({ saveBranding, loadBranding })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    const fullInput = wrapper.find('[data-testid="branding-full-file"]')
    const iconInput = wrapper.find('[data-testid="branding-icon-file"]')
    const full = new File(['<svg xmlns="http://www.w3.org/2000/svg"></svg>'], 'full.svg', { type: 'image/svg+xml' })
    const icon = new File(['<svg xmlns="http://www.w3.org/2000/svg"></svg>'], 'icon.svg', { type: 'image/svg+xml' })
    Object.defineProperty(fullInput.element, 'files', { value: [full] })
    Object.defineProperty(iconInput.element, 'files', { value: [icon] })
    await fullInput.trigger('change')
    await iconInput.trigger('change')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 20))
    await flushPromises()
    expect(saveBranding).toHaveBeenCalledTimes(1)
    const [upload] = saveBranding.mock.calls[0]
    expect(upload.full).toMatch(/^data:image\/svg\+xml;base64,/)
    expect(upload.icon).toMatch(/^data:image\/svg\+xml;base64,/)
    expect(upload.favicon).toBeUndefined()
    expect(wrapper.find('[data-testid="branding-status"]').text()).toMatch(/saved/i)
  })

  it('saves a favicon on its own without touching the logo pair', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({ full: 'blob:full', icon: 'blob:icon', favicon: null, ogImage: null, siteName: '', siteDescription: '', indexable: false }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    const faviconInput = wrapper.find('[data-testid="branding-favicon-file"]')
    const favicon = new File(['<svg xmlns="http://www.w3.org/2000/svg"></svg>'], 'favicon.svg', { type: 'image/svg+xml' })
    Object.defineProperty(faviconInput.element, 'files', { value: [favicon] })
    await faviconInput.trigger('change')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 20))
    await flushPromises()
    expect(saveBranding).toHaveBeenCalledTimes(1)
    const [upload] = saveBranding.mock.calls[0]
    expect(upload.favicon).toMatch(/^data:image\/svg\+xml;base64,/)
    expect(upload.full).toBeUndefined()
    expect(upload.icon).toBeUndefined()
  })

  it('rejects a missing variant and a wrong file type', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({ full: null, icon: null, favicon: null, ogImage: null, siteName: '', siteDescription: '', indexable: false }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    expect(saveBranding).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="branding-error"]').text()).toMatch(/choose an image, or change the site name/i)
  })

  it('saves a changed site name and description', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({
        full: 'blob:full',
        icon: 'blob:icon',
        favicon: null,
        ogImage: null,
        siteName: 'Old Name',
        siteDescription: 'Old description.',
        indexable: false,
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    await wrapper.find('[data-testid="branding-site-name"]').setValue('Field Notes')
    await wrapper.find('[data-testid="branding-site-description"]').setValue('A library of primary sources.')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 20))
    await flushPromises()
    expect(saveBranding).toHaveBeenCalledTimes(1)
    const [upload] = saveBranding.mock.calls[0]
    expect(upload.siteName).toBe('Field Notes')
    expect(upload.siteDescription).toBe('A library of primary sources.')
    expect(upload.full).toBeUndefined()
  })

  it('sends nothing for a name that did not change', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({
        full: 'blob:full',
        icon: 'blob:icon',
        favicon: null,
        ogImage: null,
        siteName: 'Field Notes',
        siteDescription: '',
        indexable: false,
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    expect(saveBranding).not.toHaveBeenCalled()
  })

  it('saves a changed indexable setting', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({
        full: 'blob:full',
        icon: 'blob:icon',
        favicon: null,
        ogImage: null,
        siteName: '',
        siteDescription: '',
        indexable: false,
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    await wrapper.find('[data-testid="branding-indexable"]').setValue(true)
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 20))
    await flushPromises()
    expect(saveBranding).toHaveBeenCalledTimes(1)
    const [upload] = saveBranding.mock.calls[0]
    expect(upload.indexable).toBe(true)
    expect(upload.full).toBeUndefined()
  })

  it('sends nothing when the indexable setting did not change', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({
        full: 'blob:full',
        icon: 'blob:icon',
        favicon: null,
        ogImage: null,
        siteName: '',
        siteDescription: '',
        indexable: false,
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    expect(saveBranding).not.toHaveBeenCalled()
  })

  it('uploads a link preview image', async () => {
    const saveBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      saveBranding,
      loadBranding: async () => ({
        full: 'blob:full',
        icon: 'blob:icon',
        favicon: null,
        ogImage: null,
        siteName: '',
        siteDescription: '',
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    const ogInput = wrapper.find('[data-testid="branding-og-file"]')
    const og = new File(['<svg xmlns="http://www.w3.org/2000/svg"></svg>'], 'og.svg', { type: 'image/svg+xml' })
    Object.defineProperty(ogInput.element, 'files', { value: [og] })
    await ogInput.trigger('change')
    await wrapper.find('[data-testid="branding-save"]').trigger('click')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 20))
    await flushPromises()
    expect(saveBranding).toHaveBeenCalledTimes(1)
    const [upload] = saveBranding.mock.calls[0]
    expect(upload.ogImage).toMatch(/^data:image\/svg\+xml;base64,/)
  })

  it('clears the stored logo', async () => {
    const clearBranding = vi.fn(async () => {})
    const wrapper = mountAdmin({
      clearBranding,
      loadBranding: async () => ({
        full: 'blob:full',
        icon: 'blob:icon',
        favicon: 'blob:favicon',
        ogImage: null,
        siteName: '',
        siteDescription: '',
      }),
    })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-branding"]').trigger('click')
    await wrapper.find('[data-testid="branding-clear"]').trigger('click')
    await flushPromises()
    expect(clearBranding).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="branding-status"]').text()).toMatch(/cleared/i)
  })
})

describe('AdminView role and limit controls', () => {
  it('renders a role select and saves a changed role', async () => {
    const setRole = vi.fn(async () => {})
    const wrapper = mountAdmin({ setRole })
    await flushPromises()
    const select = wrapper.find('[data-testid="user-role-auth0|a"]')
    expect(select.exists()).toBe(true)
    expect((select.element as HTMLSelectElement).value).toBe('reader')
    await select.setValue('researcher')
    await flushPromises()
    expect(setRole).toHaveBeenCalledWith('auth0|a', 'researcher')
  })

  it('renders a daily limit input and saves a changed limit', async () => {
    const setLimits = vi.fn(async () => {})
    const wrapper = mountAdmin({ setLimits })
    await flushPromises()
    const input = wrapper.find('[data-testid="user-limit-auth0|a"]')
    expect(input.exists()).toBe(true)
    expect((input.element as HTMLInputElement).value).toBe('20')
    await input.setValue('7')
    await wrapper.find('[data-testid="user-limit-submit-auth0|a"]').trigger('submit')
    await flushPromises()
    expect(setLimits).toHaveBeenCalledWith('auth0|a', { daily_quick: 7, daily_research: 1 })
  })

  it('lists each user\'s bill by email with the method split', async () => {
    const wrapper = mountAdmin()
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await flushPromises()
    const table = wrapper.find('[data-testid="pricing-table"]')
    expect(table.exists()).toBe(true)
    expect(table.text()).toContain('a@example.test')
    expect(table.text()).toContain('1.50')
    const split = wrapper.find('[data-testid="pricing-method-auth0|a"]').text()
    expect(split).toContain('literature-review')
    expect(wrapper.find('[data-testid="pricing-routes-auth0|a"]').text()).toContain('refusal')
  })

  it('says so when nobody spent this month', async () => {
    const wrapper = mountAdmin({ loadPricing: async () => [] })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="pricing-empty"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="pricing-table"]').exists()).toBe(false)
  })

  it("opens one user's jobs for the month", async () => {
    const loadUserPricing = vi.fn(async () => userPricing)
    const wrapper = mountAdmin({ loadUserPricing })
    await flushPromises()
    await wrapper.find('[data-testid="admin-nav-spend"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="pricing-open-auth0|a"]').trigger('click')
    await flushPromises()
    expect(loadUserPricing).toHaveBeenCalledWith('auth0|a')
    const jobs = wrapper.find('[data-testid="pricing-jobs"]').text()
    expect(jobs).toContain('literature-review')
    expect(jobs).toContain('1.40')
  })

  it('hides role and limit controls when the callbacks are absent', async () => {
    const wrapper = mountAdmin({ setRole: undefined, setLimits: undefined })
    await flushPromises()
    expect(wrapper.find('[data-testid="user-role-auth0|a"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="user-limit-auth0|a"]').exists()).toBe(false)
  })
})
