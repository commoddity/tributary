// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { router } from '@/router'
import { resetSession } from '@/lib/session'
import { signIn } from '@/lib/session.fake'
import App from '@/App.vue'

const realCreate = URL.createObjectURL
const realRevoke = URL.revokeObjectURL

function stubFetch(debugResearchExport: boolean) {
  const fetchMock = vi.fn(async (url: string) => {
    if (url === '/v1/runtime') {
      return {
        ok: true,
        json: async () => ({
          chat: { mode: 'fake', ready: true },
          debug: { research_export: debugResearchExport },
        }),
      }
    }
    if (url.startsWith('/v1/conversations/') && url.endsWith('/debug.json')) {
      return new Response(JSON.stringify({ meta: {} }), {
        status: 200,
        headers: {
          'Content-Type': 'application/json',
          'Content-Disposition': 'attachment; filename="debug-conv-7.json"',
        },
      })
    }
    return { ok: true, json: async () => ({}) }
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

async function mountApp(path: string) {
  signIn()
  await router.push(path)
  const wrapper = mount(App, { global: { plugins: [router], stubs: { RouterView: true } } })
  await flushPromises()
  await flushPromises()
  return wrapper
}

describe('App', () => {
  afterEach(() => {
    resetSession()
    vi.unstubAllGlobals()
    URL.createObjectURL = realCreate
    URL.revokeObjectURL = realRevoke
    document.body.innerHTML = ''
  })

  it('treats a runtime payload without chat as not loaded', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    signIn()
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => ({}) }))

    const wrapper = mount(App, { global: { plugins: [router], stubs: { RouterView: true } } })
    await flushPromises()

    const messages = warn.mock.calls.flat().join(' ')
    expect(messages).not.toContain('Invalid prop')
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    warn.mockRestore()
    wrapper.unmount()
  })

  it('hides the debug button when the flag is off', async () => {
    stubFetch(false)
    const wrapper = await mountApp('/?conversation_id=conv-1')
    expect(wrapper.find('[data-testid="debug-export"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('places the debug button immediately left of the theme toggle', async () => {
    stubFetch(true)
    const wrapper = await mountApp('/?conversation_id=conv-1')
    const debug = wrapper.get('[data-testid="debug-export"]')
    const toggle = wrapper.get('[data-testid="theme-toggle"]')
    expect(debug.element.nextElementSibling).toBe(toggle.element)
    wrapper.unmount()
  })

  it('stays above the research setup blur so the chrome is never dimmed', async () => {
    stubFetch(false)
    const wrapper = await mountApp('/')
    const header = wrapper.get('[data-testid="app-header"]')
    expect(header.classes()).toContain('relative')
    expect(header.classes()).toContain('z-40')
    expect(header.classes()).toContain('bg-background')
    wrapper.unmount()
  })

  it('disables the debug button on a screen with no conversation', async () => {
    stubFetch(true)
    const wrapper = await mountApp('/')
    const debug = wrapper.get('[data-testid="debug-export"]')
    expect(debug.attributes('disabled')).toBeDefined()
    expect(debug.attributes('title')).toContain('Open a thread first')
    wrapper.unmount()
  })

  it('downloads the bundle for the open conversation', async () => {
    const fetchMock = stubFetch(true)
    URL.createObjectURL = vi.fn(() => 'blob:debug')
    URL.revokeObjectURL = vi.fn()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const wrapper = await mountApp('/?conversation_id=conv-7')

    await wrapper.get('[data-testid="debug-export"]').trigger('click')
    await flushPromises()

    const called = fetchMock.mock.calls.map((c) => c[0] as string)
    expect(called).toContain('/v1/conversations/conv-7/debug.json')
    expect(click).toHaveBeenCalled()
    click.mockRestore()
    wrapper.unmount()
  })
})
