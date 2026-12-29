// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { router } from '@/router'
import { resetSession } from '@/lib/session'
import { signIn, signOutForTest } from '@/lib/session.fake'
import App from '@/App.vue'

const realCreate = URL.createObjectURL
const realRevoke = URL.revokeObjectURL

function stubFetch() {
  const fetchMock = vi.fn(async (url: string) => {
    if (url === '/v1/runtime') {
      return new Response(JSON.stringify({
        chat: { mode: 'fake', ready: true },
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

function stubMatchMedia(answers: Record<string, boolean>) {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: answers[query] ?? false,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  )
}

class ResizeObserverStub {
  observe() { }
  unobserve() { }
  disconnect() { }
}

async function mountFresh(path: string, settle = true) {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  stubMatchMedia({})
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
  if (settle) {
    await flushPromises()
    await flushPromises()
  }
  return wrapper
}

async function mountApp(path: string, permissions?: string[]) {
  signIn(permissions ? { permissions } : undefined)
  return mountFresh(path)
}

describe('App', () => {
  afterEach(() => {
    resetSession()
    sessionStorage.clear()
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

  it('hides the debug button from a reader who is not an admin', async () => {
    stubFetch()
    const wrapper = await mountApp('/?conversation_id=conv-1')
    expect(wrapper.find('[data-testid="debug-export"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="admin-open"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('eases the side panels open and closed', async () => {
    stubFetch()
    const wrapper = await mountApp('/')
    for (const id of ['sidebar-slot', 'source-slot', 'app-chrome-left', 'app-chrome-right']) {
      const classes = wrapper.get(`[data-testid="${id}"]`).classes()
      expect(classes).toContain('duration-500')
      expect(classes).toContain('ease-in-out')
      expect(classes).not.toContain('duration-300')
      expect(classes).not.toContain('ease-out')
    }
    expect(wrapper.get('[data-testid="chat-column"]').attributes('style') ?? '').not.toMatch(/padding-right/)
    expect(wrapper.get('[data-testid="sidebar-slot"]').classes()).toContain('duration-500')
    expect(wrapper.get('[data-testid="sidebar-slot"]').classes()).toContain('ease-in-out')
    for (const id of ['brand-wide', 'brand-icon']) {
      const classes = wrapper.get(`[data-testid="${id}"]`).classes()
      expect(classes).toContain('duration-500')
      expect(classes).toContain('ease-in-out')
    }
    wrapper.unmount()
  })

  it('has no global app header or Search and Research nav', async () => {
    stubFetch()
    const wrapper = await mountApp('/')
    expect(wrapper.find('[data-testid="app-header"]').exists()).toBe(false)
    expect(wrapper.find('nav[aria-label="Main"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('colours the settings button blue for an admin', async () => {
    stubFetch()
    const wrapper = await mountApp('/', ['chat:use', 'admin:manage'])
    const trigger = wrapper.get('[data-testid="settings-menu-trigger"]')
    expect(trigger.attributes('aria-label')).toBe('Admin settings')
    expect(trigger.classes().some((c) => c.includes('blue'))).toBe(true)
    expect(trigger.find('svg').exists()).toBe(true)
    wrapper.unmount()
  })

  it('keeps the neutral settings button for a reader with no admin role', async () => {
    stubFetch()
    const wrapper = await mountApp('/', ['chat:use'])
    const trigger = wrapper.get('[data-testid="settings-menu-trigger"]')
    expect(trigger.attributes('aria-label')).toBe('Settings')
    expect(trigger.classes().some((c) => c.includes('blue'))).toBe(false)
    wrapper.unmount()
  })

  it('opens the one panel from the settings gear, with no separate admin button', async () => {
    stubFetch()
    const wrapper = await mountApp('/')
    expect(wrapper.find('[data-testid="admin-open"]').exists()).toBe(false)
    wrapper.unmount()

    signIn({ permissions: ['chat:use', 'admin:manage'] })
    const adminWrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await flushPromises()
    expect(adminWrapper.find('[data-testid="app-chrome-left"]').find('[data-testid="admin-open"]').exists()).toBe(false)
    expect(adminWrapper.find('[data-testid="admin-open"]').exists()).toBe(false)
    const gear = adminWrapper.get('[data-testid="settings-menu-trigger"]')
    expect(gear.exists()).toBe(true)
    await gear.trigger('click')
    await flushPromises()
    const modal = document.body.querySelector('[data-testid="admin-modal"]')
    expect(modal).not.toBeNull()
    expect(modal?.querySelector('[data-testid="mode-settings"]')).not.toBeNull()
    expect(modal?.querySelector('[data-testid="mode-admin"]')).not.toBeNull()
    adminWrapper.unmount()
  })

  it('keeps the floating right capsule above the research setup blur', async () => {
    stubFetch()
    const wrapper = await mountApp('/')
    const capsule = wrapper.get('[data-testid="app-chrome-right"]')
    expect(capsule.classes()).toContain('fixed')
    expect(capsule.classes()).toContain('z-40')
    expect(capsule.classes()).toContain('bg-background')
    wrapper.unmount()
  })

  it('shows no capsules on gate screens', async () => {
    stubFetch()
    resetSession()
    await router.push('/')
    const wrapper = mount(App, { global: { plugins: [router] } })
    await flushPromises()
    expect(wrapper.find('[data-testid="app-chrome-left"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="app-chrome-right"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('puts the debug button at the bottom right of the admin modal', async () => {
    stubFetch()
    const wrapper = await mountApp('/?conversation_id=conv-1', ['chat:use', 'admin:manage'])
    expect(wrapper.find('[data-testid="debug-export"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="app-chrome-debug"]').exists()).toBe(false)
    await wrapper.get('[data-testid="settings-menu-trigger"]').trigger('click')
    await flushPromises()
    const modal = document.body.querySelector('[data-testid="admin-modal"]')
    expect(modal).toBeTruthy()
    const debug = modal!.querySelector('[data-testid="debug-export"]')
    expect(debug).toBeTruthy()
    expect(debug!.closest('[data-testid="admin-debug"]')?.className).toContain('justify-end')
    wrapper.unmount()
  })

  it('disables the debug button on a screen with no conversation', async () => {
    stubFetch()
    const wrapper = await mountApp('/', ['chat:use', 'admin:manage'])
    await wrapper.get('[data-testid="settings-menu-trigger"]').trigger('click')
    await flushPromises()
    const debug = document.body.querySelector('[data-testid="debug-export"]')
    expect(debug).toBeTruthy()
    expect(debug!.hasAttribute('disabled')).toBe(true)
    expect(debug!.getAttribute('title')).toContain('Open a thread first')
    wrapper.unmount()
  })

  it('downloads the bundle for the open conversation', async () => {
    stubFetch()
    URL.createObjectURL = vi.fn(() => 'blob:debug')
    URL.revokeObjectURL = vi.fn()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const wrapper = await mountApp('/?conversation_id=conv-7', ['chat:use', 'admin:manage'])
    await wrapper.get('[data-testid="settings-menu-trigger"]').trigger('click')
    await flushPromises()

    const debug = document.body.querySelector('[data-testid="debug-export"]') as HTMLButtonElement
    debug.click()
    await flushPromises()
    await flushPromises()

    expect(URL.createObjectURL).toHaveBeenCalled()
    expect(click).toHaveBeenCalled()
    click.mockRestore()
    wrapper.unmount()
  })

  it('sends sign-out to the logout route and does not bounce through login', async () => {
    const assign = vi.fn()
    vi.stubGlobal('location', { ...window.location, assign, pathname: '/', search: '' })
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/v1/auth/config') {
          return new Response(
            JSON.stringify({
              issuer: 'https://auth.example.test/',
              client_id: 'web',
              audience: '',
              redirect_uri: '',
              logout_redirect_uri: '',
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          )
        }
        if (url === '/v1/auth/session') {
          return new Response(
            JSON.stringify({
              subject: 'user-1',
              email: 'reader@example.test',
              permissions: ['chat:use', 'research:run'],
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          )
        }
        if (url === '/v1/runtime') {
          return new Response(JSON.stringify({ chat: { mode: 'fake', ready: true } }), {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          })
        }
        return new Response(JSON.stringify({}), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }),
    )
    const wrapper = await mountFresh('/')

    const settings = document.body.querySelector('[data-testid="settings-menu-trigger"]') as HTMLElement | null
    expect(settings).not.toBeNull()
    settings!.click()
    await flushPromises()
    const signOut = document.body.querySelector('[data-testid="settings-sign-out"]') as HTMLElement | null
    expect(signOut).not.toBeNull()
    signOut!.click()
    await flushPromises()
    await flushPromises()

    expect(assign.mock.calls.map((call) => String(call[0]))).toEqual(['/v1/auth/logout'])
    wrapper.unmount()
  })

  it('never paints the app for a signed-out browser, only the redirect', async () => {
    stubFetch()
    signOutForTest()
    const assign = vi.fn()
    vi.stubGlobal('location', { ...window.location, assign, pathname: '/', search: '' })
    await router.push('/')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await flushPromises()

    expect(assign).toHaveBeenCalledWith(expect.stringContaining('/v1/auth/login?return_to='))
    expect(wrapper.text()).not.toContain('START A NEW RESEARCH SESSION')
    expect(wrapper.find('textarea[name="message"]').exists()).toBe(false)
    expect(wrapper.find('.start-splash-bar').exists()).toBe(true)
    expect(wrapper.find('img').attributes('src')).toBe('/v1/branding/logo?variant=full')
    expect(wrapper.text()).toContain('Taking you to sign in')
    wrapper.unmount()
  })

  it('shows the desktop-only notice on a phone and fetches nothing', async () => {
    const fetchMock = stubFetch()
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => ({
        matches: query.includes('pointer: coarse') || query.includes('max-width'),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    )
    await router.push('/')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()

    expect(wrapper.text()).toContain('not yet designed for mobile devices')
    expect(fetchMock.mock.calls.map((call) => String(call[0]))).not.toContain('/v1/auth/session')
    wrapper.unmount()
  })

  it('keeps the app on a narrow desktop window', async () => {
    stubFetch()
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => ({
        matches: query.includes('max-width'),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    )
    await router.push('/')
    await router.isReady()
    const wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await flushPromises()

    expect(wrapper.text()).not.toContain('not yet designed for mobile devices')
    wrapper.unmount()
  })

  it('paints a branded splash while the session is still unknown, not bare loading text', async () => {
    stubFetch()
    signIn()
    const wrapper = await mountFresh('/', false)

    expect(wrapper.find('[role="status"]').exists()).toBe(true)
    expect(wrapper.find('img').attributes('src')).toBe('/v1/branding/logo?variant=full')
    expect(wrapper.find('.start-splash-bar').exists()).toBe(true)
    expect(wrapper.text()).toContain('Loading')
    expect(wrapper.text()).not.toContain('Loading…')

    await flushPromises()
    await flushPromises()
    expect(wrapper.find('[role="status"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
