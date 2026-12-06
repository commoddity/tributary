// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { useToast } from '@/composables/useToast'
import Toast from './Toast.vue'

/**
 * The toast portals into document.body, so the markup is read from there rather
 * than from the component's own tree.
 */
function mountToast() {
  const wrapper = mount(Toast, { attachTo: document.body })
  const pick = (testId: string) => document.body.querySelector(`[data-testid="${testId}"]`)
  return {
    wrapper,
    pick,
    text: (testId: string) => pick(testId)?.textContent?.trim() ?? '',
    click: async (testId: string) => {
      ;(pick(testId) as HTMLElement | null)?.click()
      await wrapper.vm.$nextTick()
    },
  }
}

const { show, dismiss } = useToast()

beforeEach(() => {
  dismiss()
})

afterEach(() => {
  // Teleported nodes outlive an unmounted wrapper; clearing keeps each case honest.
  document.body.innerHTML = ''
})

describe('Toast', () => {
  it('shows the sentence and hides the technical detail until asked', async () => {
    show({ message: 'The model stopped responding. Trying again is the next step.', detail: 'raw' })
    const t = mountToast()

    expect(t.text('toast-message')).toBe(
      'The model stopped responding. Trying again is the next step.',
    )
    expect(t.pick('toast-detail')).toBeNull()

    await t.click('toast-detail-toggle')
    expect(t.text('toast-detail')).toBe('raw')
    t.wrapper.unmount()
  })

  it('offers no disclosure when there is nothing technical to show', () => {
    show({ message: 'Your session has expired. Sign in again to continue.' })
    const t = mountToast()

    expect(t.pick('toast-detail-toggle')).toBeNull()
    t.wrapper.unmount()
  })

  it('dismisses on the close button', async () => {
    show({ message: 'That item is no longer there. Reload the thread.', detail: 'gone' })
    const t = mountToast()

    await t.click('toast-dismiss')
    expect(t.pick('toast')).toBeNull()
    t.wrapper.unmount()
  })

  it('lets a second failure replace the first rather than stacking', async () => {
    show({ message: 'The first thing went wrong. Try again.' })
    const t = mountToast()
    show({ message: 'The second thing went wrong. Try again.' })
    await t.wrapper.vm.$nextTick()

    expect(document.body.querySelectorAll('[data-testid="toast"]')).toHaveLength(1)
    expect(t.text('toast-message')).toContain('second')
    t.wrapper.unmount()
  })
})
