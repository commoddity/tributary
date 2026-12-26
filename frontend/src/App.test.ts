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
      return new Response(JSON.stringify({
        chat: { mode: 'fake', ready: true },
        debug: { research_export: debugResearchExport },
      }), { status: 200, headers: { 'Content-Type': 'application/json' } })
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
    if (url.startsWith('/v1/conversations/conv-7')) {
      return new Response(JSON.stringify({ id: 'conv-7', messages: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }
    if (url.startsWith('/v1/conversations')) {
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }
    return new Response(JSON.stringify({}), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    })
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

async function mountApp(path: string) {
  class ResizeObserverStub {
    observe() { }
    unobserve() { }
    disconnect() { }
  }
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  signIn()
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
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
    vi.stubGlobal('fetch', vi.fn().mockImplementation(async () => new Response(JSON.stringify({}), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    })))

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

  it('eases the side panels open and closed', async () => {
    stubFetch(false)
    const wrapper = await mountApp('/')
    for (const id of ['sidebar-slot', 'source-slot', 'app-chrome-left', 'app-chrome-right']) {
      const classes = wrapper.get(`[data-testid="${id}"]`).classes()
      expect(classes).toContain('duration-500')
      expect(classes).toContain('ease-in-out')
      expect(classes).not.toContain('duration-300')
      expect(classes).not.toContain('ease-out')
    }
    expect(wrapper.get('[data-testid="chat-column"]').classes()).toContain('duration-500')
    expect(wrapper.get('[data-testid="chat-column"]').classes()).toContain('ease-in-out')
    for (const id of ['brand-wide', 'brand-icon']) {
      const classes = wrapper.get(`[data-testid="${id}"]`).classes()
      expect(classes).toContain('duration-500')
      expect(classes).toContain('ease-in-out')
    }
    wrapper.unmount()
  })

  it('has no global app header or Search and Research nav', async () => {
    stubFetch(false)
    const wrapper = await mountApp('/')
    expect(wrapper.find('[data-testid="app-header"]').exists()).toBe(false)
    expect(wrapper.find('nav[aria-label="Main"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows the admin capsule icon only for admin:manage', async () => {
    stubFetch(false)
    const wrapper = await mountApp('/')
    expect(wrapper.find('[data-testid="admin-open"]').exists()).toBe(false)
    wrapper.unmount()

    signIn({ permissions: ['chat:use', 'admin:manage'] })
    const adminWrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await flushPromises()
    expect(adminWrapper.find('[data-testid="admin-open"]').exists()).toBe(true)
    expect(adminWrapper.get('[data-testid="app-chrome-right"]').find('[data-testid="admin-open"]').exists()).toBe(false)
    const adminChrome = adminWrapper.get('[data-testid="app-chrome-admin"]')
    expect(adminChrome.find('[data-testid="admin-open"]').exists()).toBe(true)
    expect(adminChrome.classes()).toContain('fixed')
    expect(adminChrome.classes().some((c) => c.includes('border-blue-'))).toBe(true)
    expect(adminChrome.classes().some((c) => c.startsWith('bg-blue-600'))).toBe(false)
    expect(adminChrome.attributes('style')).toContain('right:')
    expect(adminChrome.classes()).toContain('bottom-2')
    adminWrapper.unmount()
  })

  it('keeps the floating right capsule above the research setup blur', async () => {
    stubFetch(false)
    const wrapper = await mountApp('/')
    const capsule = wrapper.get('[data-testid="app-chrome-right"]')
    expect(capsule.classes()).toContain('fixed')
    expect(capsule.classes()).toContain('z-40')
    expect(capsule.classes()).toContain('bg-background')
    wrapper.unmount()
  })

  it('shows no capsules on gate screens', async () => {
    stubFetch(false)
    resetSession()
    await router.push('/')
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.find('[data-testid="app-chrome-left"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="app-chrome-right"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="app-chrome-admin"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('places the debug button at the bottom, aligned with the left capsule', async () => {
    stubFetch(true)
    const wrapper = await mountApp('/?conversation_id=conv-1')
    const capsule = wrapper.get('[data-testid="app-chrome-debug"]')
    expect(capsule.find('[data-testid="debug-export"]').exists()).toBe(true)
    expect(capsule.classes()).toContain('fixed')
    expect(capsule.classes().some((c) => c.includes('border-stop'))).toBe(true)
    expect(capsule.classes().some((c) => c.startsWith('bg-stop/8'))).toBe(false)
    expect(capsule.attributes('style')).toContain('left:')
    expect(capsule.classes()).toContain('bottom-2')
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
    stubFetch(true)
    URL.createObjectURL = vi.fn(() => 'blob:debug')
    URL.revokeObjectURL = vi.fn()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const wrapper = await mountApp('/?conversation_id=conv-7')

    await wrapper.get('[data-testid="debug-export"]').trigger('click')
    await flushPromises()
    await flushPromises()

    expect(URL.createObjectURL).toHaveBeenCalled()
    expect(click).toHaveBeenCalled()
    click.mockRestore()
    wrapper.unmount()
  })
})
