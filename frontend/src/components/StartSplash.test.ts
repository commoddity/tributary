// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import bundledFull from '@/assets/brand-full.svg'
import StartSplash from './StartSplash.vue'

describe('StartSplash', () => {
  it('paints the instance mark on the first frame', () => {
    const wrapper = mount(StartSplash)
    expect(wrapper.find('img').attributes('src')).toBe('/v1/branding/logo?variant=full')
    expect(wrapper.find('.start-splash-bar').exists()).toBe(true)
    expect(wrapper.text()).toContain('Loading')
  })

  it('shows the stage under the bar', () => {
    const wrapper = mount(StartSplash, { props: { stage: 'Taking you to sign in' } })
    expect(wrapper.get('.start-splash-stage').text()).toBe('Taking you to sign in')
  })

  it('falls back to the bundled mark when the instance has no logo', async () => {
    const wrapper = mount(StartSplash)
    await wrapper.find('img').trigger('error')
    expect(wrapper.find('img').attributes('src')).toBe(bundledFull)
  })
})
