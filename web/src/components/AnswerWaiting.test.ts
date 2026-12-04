// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import AnswerWaiting from './AnswerWaiting.vue'

describe('AnswerWaiting', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('names the phase in words rather than saying "Waiting"', () => {
    const wrapper = mount(AnswerWaiting, { props: { phase: 'searching' } })
    expect(wrapper.text().toLowerCase()).toContain('searching')
    expect(wrapper.text()).not.toContain('Waiting')
    wrapper.unmount()
  })

  it('falls back to a sensible verb when no phase has arrived', () => {
    const wrapper = mount(AnswerWaiting, { props: { phase: '' } })
    expect(wrapper.text().toLowerCase()).toContain('thinking')
    wrapper.unmount()
  })

  it('rotates the description so the wait visibly progresses', async () => {
    vi.useFakeTimers()
    const wrapper = mount(AnswerWaiting, { props: { phase: 'writing' } })
    const first = wrapper.text()
    vi.advanceTimersByTime(2700)
    await nextTick()
    expect(wrapper.text()).not.toBe(first)
    wrapper.unmount()
  })

  it('announces itself politely to assistive technology', () => {
    const wrapper = mount(AnswerWaiting, { props: { phase: 'reading' } })
    const status = wrapper.get('[role="status"]')
    expect(status.attributes('aria-live')).toBe('polite')
    wrapper.unmount()
  })
})
