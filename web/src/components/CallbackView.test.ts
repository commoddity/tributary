// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import CallbackView from './CallbackView.vue'
import SessionMenu from './SessionMenu.vue'

describe('CallbackView', () => {
  it('completes sign-in and announces success', async () => {
    const completeSignIn = vi.fn(async () => {})
    const wrapper = mount(CallbackView, {
      props: { href: 'http://127.0.0.1:5173/callback?code=abc&state=s', completeSignIn },
    })
    await wrapper.vm.$nextTick()
    await Promise.resolve()
    expect(completeSignIn).toHaveBeenCalledWith('http://127.0.0.1:5173/callback?code=abc&state=s')
    expect(wrapper.text()).toMatch(/signing you in|signed in/i)
  })

  it('shows an error when the callback is rejected', async () => {
    const completeSignIn = vi.fn(async () => {
      throw new Error('state does not match')
    })
    const wrapper = mount(CallbackView, {
      props: { href: 'http://127.0.0.1:5173/callback?code=abc&state=bad', completeSignIn },
    })
    await wrapper.vm.$nextTick()
    await Promise.resolve()
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toMatch(/could not sign you in/i)
    expect(wrapper.text()).not.toContain('state does not match')
  })
})

describe('SessionMenu', () => {
  it('shows the subject and a sign-out action', async () => {
    const signOut = vi.fn()
    const wrapper = mount(SessionMenu, { props: { subject: 'user-1', onSignOut: signOut } })
    expect(wrapper.text()).toContain('user-1')
    const button = wrapper.find('button')
    expect(button.text()).toMatch(/sign out/i)
    await button.trigger('click')
    expect(signOut).toHaveBeenCalledTimes(1)
  })
})
