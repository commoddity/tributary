// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ComposerGrip from './ComposerGrip.vue'

function mountGrip(height = 109) {
  return mount(ComposerGrip, { props: { height } })
}

describe('ComposerGrip', () => {
  /**
   * A drag must move the height it reports, not a copy of it.
   *
   * The first version bound the height but never declared it, so the box measured the same
   * after every drag: the handle was there and did nothing.
   */
  it('reports a taller height when dragged down', async () => {
    const wrapper = mountGrip()
    const grip = wrapper.get('[data-testid="composer-grip"]')

    await grip.trigger('pointerdown', { button: 0, clientY: 100, pointerId: 1 })
    window.dispatchEvent(new MouseEvent('pointermove', { clientY: 160 }))
    await wrapper.vm.$nextTick()

    const emitted = wrapper.emitted('update:height')
    expect(emitted).toBeTruthy()
    expect(emitted!.at(-1)).toEqual([169])
    window.dispatchEvent(new MouseEvent('pointerup'))
    wrapper.unmount()
  })

  it('clamps a drag to the resting height rather than collapsing the box', async () => {
    const wrapper = mountGrip()
    await wrapper.get('[data-testid="composer-grip"]')
      .trigger('pointerdown', { button: 0, clientY: 200, pointerId: 1 })
    window.dispatchEvent(new MouseEvent('pointermove', { clientY: 0 }))
    await wrapper.vm.$nextTick()

    expect(wrapper.emitted('update:height')!.at(-1)).toEqual([64])
    window.dispatchEvent(new MouseEvent('pointerup'))
    wrapper.unmount()
  })

  /**
   * A pointer is not the only way to reach a corner grip, so the arrows resize too.
   *
   * The step is a line of text (16px), and shift takes a larger one, so the box can be
   * opened up without a mouse.
   */
  it('resizes with the arrow keys', async () => {
    const wrapper = mountGrip(183)
    const grip = wrapper.get('[data-testid="composer-grip"]')

    await grip.trigger('keydown', { key: 'ArrowDown' })
    expect(wrapper.emitted('update:height')!.at(-1)).toEqual([199])

    await grip.trigger('keydown', { key: 'ArrowDown', shiftKey: true })
    expect(wrapper.emitted('update:height')!.at(-1)).toEqual([247])

    await grip.trigger('keydown', { key: 'ArrowUp' })
    expect(wrapper.emitted('update:height')!.at(-1)).toEqual([167])

    await grip.trigger('keydown', { key: 'Home' })
    expect(wrapper.emitted('update:height')!.at(-1)).toEqual([64])
    wrapper.unmount()
  })

  // A separator rather than a button alone: the role is what tells a screen reader this
  // changes the size of something, and the value makes the current size readable.
  it('names itself as a horizontal separator with its range', () => {
    const wrapper = mountGrip(120)
    const grip = wrapper.get('[data-testid="composer-grip"]')
    expect(grip.attributes('role')).toBe('separator')
    expect(grip.attributes('aria-orientation')).toBe('horizontal')
    expect(grip.attributes('aria-label')).toBe('Resize the prompt')
    expect(grip.attributes('aria-valuenow')).toBe('120')
    expect(grip.attributes('aria-valuemin')).toBe('64')
    wrapper.unmount()
  })
})
