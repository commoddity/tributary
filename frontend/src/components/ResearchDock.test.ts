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

function mountDock(props: Record<string, unknown> = {}, slots: Record<string, string> = {}) {
  return mount(ResearchDock, {
    slots: { default: '<p data-testid="body-content">the body</p>', ...slots },
    props: {
      testid: 'dock',
      title: 'Research setup',
      help: 'What this decides.',
      ...props,
    } as never,
  })
}

const methodLabel = { label: '<span data-testid="dock-label">Literature Review</span>' }

function bodyHeader(wrapper: Awaited<ReturnType<typeof mountDock>>): HTMLElement {
  return wrapper.get('#dock-body').element.firstElementChild as HTMLElement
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

  it('centres a fixed-height panel in the space below the header', async () => {
    const wrapper = mountDock({ open: true, fixedHeight: 500 })
    await flushPromises()
    const style = wrapper.get('[data-testid="dock-float"]').attributes('style') ?? ''
    expect(style, 'a pinned panel is placed from the top, not hung off the strip').toContain('top:')
    expect(style).toContain('height:')
    expect(style).not.toContain('bottom:')
    expect(wrapper.get('[data-testid="dock-float"]').text()).toContain('the body')
    wrapper.unmount()
  })

  it('keeps the floating body clear of an open right sidebar', async () => {
    const stub = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect')
      .mockReturnValue(new DOMRect(200, 600, 720, 40))
    const wrapper = mountDock({ open: true, fixedHeight: 500, reserveRight: 384 })
    await flushPromises()
    const style = wrapper.get('[data-testid="dock-float"]').attributes('style') ?? ''
    const left = Number.parseFloat(/left:\s*([\d.]+)px/.exec(style)?.[1] ?? '0')
    const width = Number.parseFloat(/width:\s*([\d.]+)px/.exec(style)?.[1] ?? '0')
    expect(width).toBeGreaterThan(0)
    expect(left + width).toBeLessThanOrEqual(window.innerWidth - 384)
    stub.mockRestore()
    wrapper.unmount()
  })

  it('stills hangs a content-sized panel off the strip', async () => {
    const wrapper = mountDock({ open: true })
    await flushPromises()
    const style = wrapper.get('[data-testid="dock-float"]').attributes('style') ?? ''
    expect(style).toContain('bottom:')
    expect(style).not.toContain('height:')
    wrapper.unmount()
  })

  it('leaves its body unmounted while closed unless asked to keep it', () => {
    const wrapper = mountDock()
    expect(wrapper.find('[data-testid="body-content"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('rises above its own blur, because a strip left under it cannot be clicked', async () => {
    const wrapper = mountDock()
    await wrapper.get('[data-testid="dock-toggle"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="dock-strip"]').classes()).toContain('z-40')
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

  it('gives the summary a row of its own, clear of the controls and uncut', () => {
    const wrapper = mount(ResearchDock, {
      slots: { label: methodLabel.label, actions: '<button data-testid="strip-action">Start</button>' },
      props: {
        testid: 'dock',
        title: 'Modify research plan',
        help: 'What this does.',
        line: '6 questions · 3 sources · include these works',
      } as never,
    })
    const strip = wrapper.get('[data-testid="dock-strip"]')
    const summary = wrapper.get('[data-testid="dock-summary"]')
    expect(summary.element.parentElement).toBe(strip.element)
    expect(summary.element.querySelectorAll('button')).toHaveLength(0)
    expect(strip.element.contains(summary.element)).toBe(true)
    expect(summary.element.contains(wrapper.get('[data-testid="strip-action"]').element)).toBe(false)
    expect(summary.element.previousElementSibling?.contains(wrapper.get('[data-testid="strip-action"]').element)).toBe(true)
    expect(summary.classes()).not.toContain('line-clamp-2')
    expect(summary.classes()).not.toContain('truncate')
    const actions = wrapper.get('[data-testid="strip-action"]').element.parentElement as HTMLElement
    expect(actions.className).toContain('pointer-events-auto')
    const toggle = wrapper.get('[data-testid="dock-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.classes()).toContain('absolute')
    expect(toggle.classes()).toContain('inset-0')
    expect(toggle.element.parentElement).toBe(strip.element)
    expect(strip.classes()).toContain('relative')
    wrapper.unmount()
  })

  it('keeps the chip and the title on one line, the summary under them', () => {
    const wrapper = mountDock({ line: '2 questions · 1 source' }, methodLabel)
    const strip = wrapper.get('[data-testid="dock-strip"]')
    const chip = wrapper.get('[data-testid="dock-label"]')
    const summary = wrapper.get('[data-testid="dock-summary"]')
    const rows = strip.element.querySelectorAll(':scope > div')
    expect(rows).toHaveLength(1)
    const titleRow = rows[0] as HTMLElement
    expect(titleRow.className).toContain('items-center')
    expect(titleRow.className).toContain('pointer-events-none')
    expect(titleRow.contains(chip.element)).toBe(true)
    expect(titleRow.contains(summary.element)).toBe(false)
    expect(summary.classes()).toContain('pointer-events-none')
    expect(strip.element.children).toHaveLength(3)
    expect(chip.element.parentElement?.className).toContain('items-center')
    wrapper.unmount()
  })

  it('renders no second row at all when the summary is empty', () => {
    const wrapper = mountDock({ line: '' }, methodLabel)
    const strip = wrapper.get('[data-testid="dock-strip"]')
    expect(wrapper.find('[data-testid="dock-summary"]').exists()).toBe(false)
    expect(strip.element.children).toHaveLength(2)
    expect(strip.text()).toContain('Research setup')
    expect(wrapper.get('[data-testid="dock-label"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('names the label slot in the strip and again in the panel header', async () => {
    const wrapper = mountDock({ open: true }, methodLabel)
    await flushPromises()
    const labels = wrapper.findAll('[data-testid="dock-label"]')
    expect(labels).toHaveLength(2)
    const header = bodyHeader(wrapper)
    expect(wrapper.get('[data-testid="dock-strip"]').element.contains(labels[0].element)).toBe(true)
    expect(header.contains(labels[1].element)).toBe(true)
    expect(header.textContent).toContain('Literature Review')
    wrapper.unmount()
  })

  it('draws no label in the header when the dock passes none', async () => {
    const wrapper = mountDock({ open: true })
    await flushPromises()
    expect(wrapper.find('[data-testid="dock-label"]').exists()).toBe(false)
    expect(bodyHeader(wrapper).textContent).toContain('Research setup')
    wrapper.unmount()
  })

  it('keeps the close button last in the header, right of the label', async () => {
    const wrapper = mountDock({ open: true }, methodLabel)
    await flushPromises()
    const header = bodyHeader(wrapper)
    const interactive = header.querySelectorAll('button, [href], input, select, textarea')
    expect(interactive).toHaveLength(1)
    expect(interactive[0]).toBe(wrapper.get('[data-testid="dock-close"]').element)
    const label = wrapper.findAll('[data-testid="dock-label"]')[1].element
    expect(label.compareDocumentPosition(interactive[0]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    wrapper.unmount()
  })
})
