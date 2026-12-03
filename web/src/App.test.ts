// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import App from './App.vue'

describe('App', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('treats a runtime payload without chat as not loaded', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => ({}) }))

    const wrapper = mount(App, {
      global: {
        stubs: {
          RouterLink: true,
          RouterView: true,
        },
      },
    })
    await flushPromises()

    const messages = warn.mock.calls.flat().join(' ')
    expect(messages).not.toContain('Invalid prop')
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    warn.mockRestore()
  })
})
