// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import SessionMenu from './SessionMenu.vue'

const subject = 'auth0|ab148e41e6966a0c7cfc8fca'

describe('SessionMenu', () => {
  it('keeps the sign-out button on one line and unable to shrink', () => {
    const wrapper = mount(SessionMenu, { props: { subject, onSignOut: vi.fn() } })
    const button = wrapper.find('button')
    const cls = button.classes()
    // A button that may shrink wraps "Sign out" onto two lines and overflows
    // the popover's bottom edge.
    expect(cls).toContain('whitespace-nowrap')
    expect(cls).toContain('shrink-0')
    // No fixed height: that is what clipped it against the row's padding.
    expect(cls.some((c) => /^h-\d/.test(c))).toBe(false)
  })

  it('lets the long subject truncate instead of pushing the button', () => {
    const wrapper = mount(SessionMenu, { props: { subject, onSignOut: vi.fn() } })
    const span = wrapper.find('span')
    expect(span.classes()).toContain('truncate')
    expect(span.classes()).toContain('min-w-0')
    expect(span.attributes('title')).toBe(subject)
  })

  it('gives the row vertical padding so the button sits inside it', () => {
    const wrapper = mount(SessionMenu, { props: { subject, onSignOut: vi.fn() } })
    expect(wrapper.classes()).toContain('py-2')
  })

  it('signs out when pressed', async () => {
    const onSignOut = vi.fn()
    const wrapper = mount(SessionMenu, { props: { subject, onSignOut } })
    await wrapper.find('button').trigger('click')
    expect(onSignOut).toHaveBeenCalledTimes(1)
  })
})
