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
  it('opens the corpus stats modal from the menu item', async () => {
    const fetchMock = vi.fn(async () => new Response(JSON.stringify(stats), { status: 200 }))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mount(SettingsMenu, {
      props: { subject: 'auth0|abc', onSignOut: vi.fn() },
      attachTo: document.body,
    })
    await wrapper.find('button[aria-label="Settings"]').trigger('click')
    await flushPromises()
    const item = document.body.querySelector<HTMLElement>('[data-testid="settings-corpus-stats"]')
    expect(item).not.toBeNull()
    item?.click()
    await flushPromises()
    expect(document.body.querySelector('[data-testid="corpus-stats-modal"]')).not.toBeNull()
    expect(fetchMock).toHaveBeenCalledWith('/v1/corpus/stats', expect.anything())
    wrapper.unmount()
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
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
