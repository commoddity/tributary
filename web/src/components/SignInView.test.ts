// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import SignInView from './SignInView.vue'

describe('SignInView', () => {
  it('offers one sign-in action and no sign-up link', () => {
    const wrapper = mount(SignInView, { props: { onSignIn: vi.fn() } })
    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toMatch(/sign in/i)
    // Public sign-up is disabled in the auth server; the app never links to it.
    expect(wrapper.find('a').exists()).toBe(false)
    expect(wrapper.text().toLowerCase()).not.toContain('sign up')
    expect(wrapper.text().toLowerCase()).not.toContain('register')
  })

  it('calls onSignIn when the button is pressed', async () => {
    const onSignIn = vi.fn()
    const wrapper = mount(SignInView, { props: { onSignIn } })
    await wrapper.find('button').trigger('click')
    expect(onSignIn).toHaveBeenCalledTimes(1)
  })

  it('is reachable by keyboard', () => {
    const wrapper = mount(SignInView, { props: { onSignIn: vi.fn() } })
    const button = wrapper.find('button').element as HTMLButtonElement
    // A native button is focusable and activates on Enter or Space.
    expect(button.tagName).toBe('BUTTON')
    expect(button.disabled).toBe(false)
    expect(button.tabIndex).toBe(0)
  })
})
