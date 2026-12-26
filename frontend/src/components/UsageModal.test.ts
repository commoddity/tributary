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

  it('shows Settings and Usage tabs, limits with used/limit counts, and plan totals', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: { open: true, subject: 'user-1', email: 'reader@example.test', onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await flushPromises()

    expect(document.body.querySelectorAll('[role="tab"]')).toHaveLength(2)
    expect(document.body.textContent).toContain('Settings')
    expect(document.body.textContent).toContain('Usage')
    expect(document.body.querySelector('[data-testid="usage-subject"]')?.textContent).toContain('reader@example.test')

    ;(document.body.querySelector('[data-testid="usage-tab-usage"]') as HTMLElement).click()
    await flushPromises()

    expect(document.body.querySelector('[data-testid="usage-quick"]')?.textContent?.trim()).toBe('2/5')
    expect(document.body.querySelector('[data-testid="usage-research"]')?.textContent?.trim()).toBe('1/3')
    expect(document.body.querySelector('[data-testid="usage-plans-today"]')?.textContent?.trim()).toBe('1')
    expect(document.body.querySelector('[data-testid="usage-plans-all-time"]')?.textContent?.trim()).toBe('4')
    wrapper.unmount()
  })

  it('puts the theme selector on the Settings tab', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(usage)))
    const wrapper = mount(UsageModal, {
      props: { open: true, subject: 'user-1', onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await flushPromises()
    expect(document.body.querySelector('[data-testid="usage-settings-panel"] [data-testid="theme-toggle"]')).not.toBeNull()
    wrapper.unmount()
  })

  it('calls sign out from the Settings tab', async () => {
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
