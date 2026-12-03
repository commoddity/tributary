// @vitest-environment jsdom

import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import { useMarkdownExtensions } from './useMarkdownExtensions'

describe('useMarkdownExtensions', () => {
  it('enables code highlighting and no other extension', () => {
    const Probe = defineComponent({
      setup() {
        const { extensions } = useMarkdownExtensions()
        return { extensions }
      },
      template: '<div />',
    })
    const wrapper = mount(Probe)
    expect(Object.keys(wrapper.vm.extensions ?? {})).toEqual(['code'])
  })
})
