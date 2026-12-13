// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchDock from './ResearchDock.vue'

class ResizeObserverStub {
  observe() { }
  unobserve() { }
  disconnect() { }
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  document.body.innerHTML = ''
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

function mountDock(props: Record<string, unknown> = {}) {
  return mount(ResearchDock, {
    slots: { default: '<p data-testid="body-content">the body</p>' },
    props: {
      testid: 'dock',
      title: 'Research setup',
      help: 'What this decides.',
      ...props,
    } as never,
  })
}

describe('ResearchDock', () => {
  it('is the composer band: square below, one border in between, a sliders icon', () => {
    const wrapper = mountDock({ line: 'Literature Review' })
    const strip = wrapper.get('[data-testid="dock-strip"]')
    expect(strip.classes()).toContain('rounded-t-lg')
    expect(strip.classes()).toContain('border-b')
    expect(strip.classes()).not.toContain('rounded-b-lg')
    expect(strip.text()).toContain('Literature Review')
    expect(wrapper.find('[data-testid="dock-icon"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('opens a blurred overlay and a floating body over the page', async () => {
    const wrapper = mountDock()
    expect(wrapper.find('[data-testid="dock-float"]').exists()).toBe(false)

    await wrapper.get('[data-testid="dock-toggle"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="dock-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="dock-float"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="dock-overlay"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="body-content"]').exists()).toBe(true)
    expect(wrapper.emitted('update:open')?.[0]).toEqual([true])
    wrapper.unmount()
  })

  it('closes from the X in the body header', async () => {
    const wrapper = mountDock()
    await wrapper.get('[data-testid="dock-toggle"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="dock-close"]').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })

  it('asks its owner to close rather than closing itself, so a draft can be protected', async () => {
    const wrapper = mountDock({ open: true })
    await wrapper.get('[data-testid="dock-overlay"]').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(wrapper.emitted('update:open')).toBeUndefined()
    wrapper.unmount()
  })

  it('refuses to open while a job is running, even when the click lands', async () => {
    const wrapper = mountDock({ busy: true })
    const toggle = wrapper.get('[data-testid="dock-toggle"]')
    expect(toggle.attributes('disabled')).toBeDefined()
    await toggle.trigger('click')
    expect(wrapper.emitted('update:open')).toBeUndefined()
    wrapper.unmount()
  })

  it('can keep its body mounted while closed, so a typed draft survives a toggle', async () => {
    const wrapper = mountDock({ keepMounted: true })
    expect(wrapper.find('[data-testid="body-content"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="dock-float"]').classes()).toContain('hidden')

    await wrapper.get('[data-testid="dock-toggle"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="dock-float"]').classes()).not.toContain('hidden')
    wrapper.unmount()
  })

  it('leaves its body unmounted while closed unless asked to keep it', () => {
    const wrapper = mountDock()
    expect(wrapper.find('[data-testid="body-content"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('rises above its own blur, because a strip left under it cannot be clicked', async () => {
    const wrapper = mountDock({ raised: true })
    await wrapper.get('[data-testid="dock-toggle"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="dock-strip"]').classes()).toContain('z-40')
    wrapper.unmount()
  })

  it('stays under the blur when the panel carries its own submit', async () => {
    const wrapper = mountDock()
    await wrapper.get('[data-testid="dock-toggle"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="dock-strip"]').classes()).not.toContain('z-40')
    wrapper.unmount()
  })

  it('carries actions in the strip, above the full-area toggle', () => {
    const wrapper = mount(ResearchDock, {
      slots: { actions: '<button data-testid="strip-action">Start</button>' },
      props: { testid: 'dock', title: 'Modify research plan', help: 'What this does.' } as never,
    })
    expect(wrapper.get('[data-testid="dock-strip"]').text()).toContain('Modify research plan')
    expect(wrapper.get('[data-testid="strip-action"]').exists()).toBe(true)
    wrapper.unmount()
  })
})
