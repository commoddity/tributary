// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import SettingsMenu from './SettingsMenu.vue'

const stats = {
  documents: 1,
  chunks: 2,
  embedded_chunks: 2,
  pending_embedding: 0,
  database_size_bytes: 1024,
  kinds: [{ kind: 'book', count: 1 }],
  active_embedding: null,
}

describe('SettingsMenu', () => {
  it('opens the shared account modal, and keeps corpus stats out of the menu', async () => {
    const wrapper = mount(SettingsMenu, {
      props: { subject: 'auth0|abc', permissions: ['chat:use', 'admin:manage'], onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await wrapper.find('button[aria-label="Settings"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="settings-corpus-stats"]')).toBeNull()
    const item = document.body.querySelector<HTMLElement>('[data-testid="settings-account"]')
    expect(item).not.toBeNull()
    item?.click()
    await flushPromises()
    expect(wrapper.emitted('open-account')).toHaveLength(1)
    wrapper.unmount()
    document.body.innerHTML = ''
  })

  it('shows the admin link only when admin:manage is held', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(stats), { status: 200 })))
    const wrapper = mount(SettingsMenu, {
      props: { subject: 'auth0|abc', permissions: ['chat:use'], onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await wrapper.find('button[aria-label="Settings"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="settings-admin"]')).toBeNull()
    wrapper.unmount()
    document.body.innerHTML = ''

    const admin = mount(SettingsMenu, {
      props: { subject: 'auth0|abc', permissions: ['chat:use', 'admin:manage'], onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await admin.find('button[aria-label="Settings"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="settings-admin"]')).not.toBeNull()
    admin.unmount()
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
  })
})
