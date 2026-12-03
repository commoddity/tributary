// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MessageResponse from './MessageResponse.vue'
import { escapeModelHtml } from './model-markdown'

describe('escapeModelHtml', () => {
  it('rewrites every opening angle bracket', () => {
    expect(escapeModelHtml('<script>alert(1)</script>')).toBe('&lt;script>alert(1)&lt;/script>')
    expect(escapeModelHtml('javaJAVASCRIPT:script:alert(1)')).not.toMatch(/javascript:/i)
  })
})

describe('MessageResponse', () => {
  it('keeps script text and drops the element', async () => {
    const wrapper = mount(MessageResponse, {
      props: { content: '<script>alert(1)</script>' },
    })
    await flushPromises()
    expect(wrapper.html()).not.toMatch(/<script/i)
    expect(wrapper.text()).toContain('alert(1)')
  })

  it('drops a javascript link', async () => {
    const wrapper = mount(MessageResponse, {
      props: { content: '[go](javascript:alert(1))' },
    })
    await flushPromises()
    expect(wrapper.html()).not.toMatch(/javascript:/i)
  })
})
