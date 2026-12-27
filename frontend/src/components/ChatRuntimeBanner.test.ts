// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ChatRuntimeBanner from './ChatRuntimeBanner.vue'

function render(runtime: unknown) {
  return mount(ChatRuntimeBanner, {
    props: { runtime: runtime as never, loadError: '' },
  })
}

describe('ChatRuntimeBanner', () => {
  it('does not name a provider the operator may not use', () => {
    const wrapper = render({ mode: 'fake' })
    const text = wrapper.text()
    expect(text.toLowerCase()).not.toContain('deepseek')
    expect(text).toMatch(/scripted|offline/i)
  })

  it('does not hardcode a config file or environment variable', () => {
    const wrapper = render({ mode: 'fake' })
    const text = wrapper.text()
    expect(text).not.toContain('tributary.local.yaml')
    expect(text).not.toContain('DEEPSEEK')
    expect(text).not.toContain('make dev-up')
  })

  it('names the missing provider when the API reports one', () => {
    const wrapper = render({ mode: 'unconfigured', missing_api_keys: ['kimi'] })
    expect(wrapper.text()).toContain('KIMI')
  })

  it('stays hidden when chat is live', () => {
    const wrapper = render({ mode: 'live' })
    expect(wrapper.text()).toBe('')
  })
})
