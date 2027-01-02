// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { h } from 'vue'

import FloatingPanel from './FloatingPanel.vue'

function gripSlot(kind: 'down' | 'keydown') {
  return (slotProps: Record<string, unknown>) =>
    h('div', [
      h(
        'button',
        {
          'data-testid': 'floating-panel-grip',
          onPointerdown: kind === 'down' ? (slotProps.gripDown as (e: PointerEvent) => void) : undefined,
          onKeydown: kind === 'keydown' ? (slotProps.gripKeydown as (e: KeyboardEvent) => void) : undefined,
        },
        'grip',
      ),
      h('p', 'body'),
    ])
}

function panel(): HTMLElement | null {
  return document.body.querySelector('[data-testid="floating-panel"]')
}

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('FloatingPanel', () => {
  it('is fixed to the viewport, so scrolling never moves it', async () => {
    const wrapper = mount(FloatingPanel, {
      props: { open: true, width: 400 },
      slots: { default: '<p>body</p>' },
      attachTo: document.body,
    })
    await flushPromises()
    const card = panel() as HTMLElement
    expect(card.className).toContain('fixed')
    const top = card.style.top
    const left = card.style.left
    window.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(card.style.top).toBe(top)
    expect(card.style.left).toBe(left)
    wrapper.unmount()
  })

  it('moves when its grip is dragged', async () => {
    const wrapper = mount(FloatingPanel, {
      props: { open: true, width: 400 },
      slots: { default: gripSlot('down') },
      attachTo: document.body,
    })
    await flushPromises()
    const card = panel() as HTMLElement
    const before = Number.parseInt(card.style.left, 10)

    const grip = document.body.querySelector('[data-testid="floating-panel-grip"]') as HTMLElement
    grip.dispatchEvent(new PointerEvent('pointerdown', { button: 0, clientX: 100, clientY: 100, bubbles: true }))
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 40, clientY: 70, bubbles: true }))
    window.dispatchEvent(new PointerEvent('pointerup', { bubbles: true }))
    await flushPromises()

    expect(Number.parseInt(card.style.left, 10)).toBeLessThan(before)
    wrapper.unmount()
  })

  it('moves from the keyboard, so the panel is usable without a pointer', async () => {
    const wrapper = mount(FloatingPanel, {
      props: { open: true, width: 400 },
      slots: { default: gripSlot('keydown') },
      attachTo: document.body,
    })
    await flushPromises()
    const card = panel() as HTMLElement
    const before = Number.parseInt(card.style.top, 10)
    const grip = document.body.querySelector('[data-testid="floating-panel-grip"]') as HTMLElement
    grip.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    await flushPromises()
    expect(Number.parseInt(card.style.top, 10)).toBeGreaterThan(before)
    wrapper.unmount()
  })

  it('closes on Escape and on an outside click, but not on a click inside', async () => {
    const wrapper = mount(FloatingPanel, {
      props: { open: true, width: 400 },
      slots: { default: '<p data-testid="inside">body</p>' },
      attachTo: document.body,
    })
    await flushPromises()

    document.body.querySelector('[data-testid="inside"]')?.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('update:open')).toBeUndefined()

    document.body.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([false])

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([false])
    wrapper.unmount()
  })

  it('keeps the whole panel on screen after its content grows', async () => {
    const observers: Array<() => void> = []
    vi.stubGlobal('ResizeObserver', class {
      private readonly callback: () => void
      constructor(callback: () => void) {
        this.callback = callback
      }
      observe() {
        observers.push(this.callback)
      }
      unobserve() {}
      disconnect() {}
    })
    Object.defineProperty(window, 'innerHeight', { configurable: true, value: 640 })
    const anchor = document.createElement('button')
    anchor.getBoundingClientRect = () => ({
      top: 520, bottom: 540, left: 40, right: 80, width: 40, height: 20, x: 40, y: 520, toJSON() {},
    }) as DOMRect
    document.body.appendChild(anchor)

    let height = 120
    const wrapper = mount(FloatingPanel, {
      props: { open: true, anchor, width: 400 },
      slots: { default: '<p>body</p>' },
      attachTo: document.body,
    })
    await flushPromises()
    const card = panel() as HTMLElement
    Object.defineProperty(card, 'offsetHeight', { configurable: true, get: () => height })
    Object.defineProperty(card, 'offsetWidth', { configurable: true, get: () => 400 })

    height = 480
    for (const notify of observers) notify()
    await flushPromises()

    const top = Number.parseInt(card.style.top, 10)
    expect(top).toBeGreaterThanOrEqual(8)
    expect(top + height).toBeLessThanOrEqual(640 - 8)
    wrapper.unmount()
  })

  it('clamps left to rightBound, staying clear of an open right panel', async () => {
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 1400 })
    const anchor = document.createElement('button')
    anchor.getBoundingClientRect = () => ({
      top: 200, bottom: 220, left: 600, right: 630, width: 30, height: 20, x: 600, y: 200, toJSON() {},
    }) as DOMRect
    document.body.appendChild(anchor)
    const wrapper = mount(FloatingPanel, {
      props: { open: true, anchor, width: 400, rightBound: 1100, columnRight: 900 },
      slots: { default: '<p>body</p>' },
      attachTo: document.body,
    })
    await flushPromises()
    const card = panel() as HTMLElement
    expect(Number.parseInt(card.style.left, 10)).toBe(900 + 8)
    wrapper.unmount()
  })

  it('renders nothing while closed', async () => {
    const wrapper = mount(FloatingPanel, {
      props: { open: false },
      slots: { default: '<p>body</p>' },
      attachTo: document.body,
    })
    await flushPromises()
    expect(panel()).toBeNull()
    wrapper.unmount()
  })
})
