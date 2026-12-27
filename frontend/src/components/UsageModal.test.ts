// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import UsageModal from './UsageModal.vue'

const usage = {
  daily_quick_limit: 5,
  daily_quick_used: 2,
  daily_research_limit: 3,
  daily_research_used: 1,
  research_plans_today: 1,
  research_plans_all_time: 4,
}

function json(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('UsageModal', () => {
  afterEach(() => {
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
  })

  it('names the reader by email rather than the raw provider id', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: { open: true, subject: 'auth0|9ff864883b830be0232d8', email: 'reader@example.test', onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await flushPromises()
    const shown = document.body.querySelector('[data-testid="usage-subject"]')?.textContent?.trim()
    expect(shown).toBe('reader@example.test')
    expect(document.body.textContent).not.toContain('auth0|')
    wrapper.unmount()
  })

  it('does not fall back to the raw provider id when email is missing', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: { open: true, subject: 'auth0|9ff864883b830be0232d8', onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await flushPromises()
    const shown = document.body.querySelector('[data-testid="usage-subject"]')?.textContent?.trim()
    expect(shown).not.toContain('auth0|')
    expect(document.body.textContent).not.toContain('auth0|')
    wrapper.unmount()
  })

  it('shows settings and usage together, with a Usage and limits section', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: {
        open: true,
        subject: 'user-1',
        email: 'reader@example.test',
        permissions: ['chat:use', 'research:run'],
        onSignOut: vi.fn(),
      },
      attachTo: document.body,
    })
    await flushPromises()

    expect(document.body.querySelectorAll('[role="tab"]')).toHaveLength(0)
    expect(document.body.querySelector('[data-testid="usage-tab-settings"]')).toBeNull()
    expect(document.body.querySelector('[data-testid="usage-tab-usage"]')).toBeNull()
    expect(document.body.querySelector('[data-testid="usage-subject"]')?.textContent).toContain('reader@example.test')
    expect(document.body.querySelector('[data-testid="usage-limits-heading"]')?.textContent?.trim()).toBe('Usage and limits')
    expect(document.body.querySelector('[data-testid="usage-quick"]')?.textContent?.trim()).toBe('2/5')
    expect(document.body.querySelector('[data-testid="usage-research"]')?.textContent?.trim()).toBe('1/3')
    expect(document.body.querySelector('[data-testid="usage-plans-today"]')?.textContent?.trim()).toBe('1')
    expect(document.body.querySelector('[data-testid="usage-plans-all-time"]')?.textContent?.trim()).toBe('4')
    wrapper.unmount()
  })

  it('badges an administrator as Admin', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: {
        open: true,
        email: 'admin@example.test',
        permissions: ['chat:use', 'research:run', 'admin:manage'],
        onSignOut: vi.fn(),
      },
      attachTo: document.body,
    })
    await flushPromises()
    expect(document.body.querySelector('[data-testid="usage-role"]')?.textContent?.trim()).toBe('Admin')
    wrapper.unmount()
  })

  it('badges a beta tester as Beta tester', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: {
        open: true,
        email: 'reader@example.test',
        permissions: ['chat:use', 'research:run'],
        onSignOut: vi.fn(),
      },
      attachTo: document.body,
    })
    await flushPromises()
    expect(document.body.querySelector('[data-testid="usage-role"]')?.textContent?.trim()).toBe('Beta tester')
    wrapper.unmount()
  })

  it('puts the theme selector on the account view with Dark mode or Light mode text', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: { open: true, subject: 'user-1', onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await flushPromises()
    const toggle = document.body.querySelector('[data-testid="theme-toggle"]')
    expect(toggle).not.toBeNull()
    expect(toggle?.textContent).toMatch(/Dark mode|Light mode/)
    wrapper.unmount()
  })

  it('calls sign out from the account view', async () => {
    const onSignOut = vi.fn()
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: { open: true, subject: 'user-1', onSignOut },
      attachTo: document.body,
    })
    await flushPromises()

    ;(document.body.querySelector('[data-testid="usage-sign-out"]') as HTMLElement).click()
    expect(onSignOut).toHaveBeenCalled()
    wrapper.unmount()
  })
})
