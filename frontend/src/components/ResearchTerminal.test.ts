// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchTerminal from './ResearchTerminal.vue'

describe('ResearchTerminal', () => {
  it('renders the detail and flavour inside a terminal that grows to fit wrapped lines', () => {
    const wrapper = mount(ResearchTerminal, {
      props: {
        detail: 'reading 2 passages — land tenure',
        flavour: 'Reading the sources against the grain…',
        raw: 'Reading 2 passages from The Book',
        typing: false,
        height: 64,
      },
    })
    expect(wrapper.get('[data-testid="research-terminal"]').attributes('style')).toContain('min-height: 64px')
    expect(wrapper.get('[data-testid="research-status-current"]').text())
      .toContain('reading 2 passages — land tenure')
    expect(wrapper.get('[data-testid="research-status-flavour"]').text())
      .toBe('Reading the sources against the grain…')
    expect(wrapper.get('[data-testid="research-status-current"]').attributes('title'))
      .toBe('Reading 2 passages from The Book')
  })

  it('shows a block cursor only while typing', () => {
    const typing = mount(ResearchTerminal, {
      props: { detail: 'abc', flavour: '', typing: true, height: 64 },
    })
    expect(typing.get('[data-testid="research-status-current"]').find('span').exists()).toBe(true)
    const idle = mount(ResearchTerminal, {
      props: { detail: 'abc', flavour: '', typing: false, height: 64 },
    })
    expect(idle.get('[data-testid="research-status-current"]').find('span').exists()).toBe(false)
  })

  it('announces updates politely and reserves the flavour row', () => {
    const wrapper = mount(ResearchTerminal, {
      props: { detail: 'working', flavour: '', typing: false, height: 64 },
    })
    const root = wrapper.get('[data-testid="research-terminal"]')
    expect(root.attributes('role')).toBe('status')
    expect(root.attributes('aria-live')).toBe('polite')
    expect(wrapper.get('[data-testid="research-status-flavour"]').classes()).toContain('min-h-4')
  })
})
