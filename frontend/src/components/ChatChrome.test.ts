// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ChatChrome from './ChatChrome.vue'

const question = 'What did the Critique of the Gotha Programme propose about distribution under socialism, and how does that differ from the later party programme?'

function mountChrome(overrides: Record<string, unknown> = {}) {
  return mount(ChatChrome, {
    props: {
      leftCollapsed: false,
      leftWidth: 256,
      rightWidth: 320,
      sourceOpen: false,
      conversations: [{
        id: 'abc',
        title: question,
        created_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-02T00:00:00Z',
      }],
      listLoading: false,
      listError: '',
      usageOpen: false,
      adminOpen: false,
      readerLocation: null,
      addTarget: '',
      addedTitles: [],
      excludedTitles: [],
      sidebarRelevanceQuery: '',
      ...overrides,
    },
  })
}

describe('ChatChrome', () => {
  it('puts the full first question on a conversation tooltip', () => {
    const wrapper = mountChrome()
    const row = wrapper.findAll('button').find((button) => button.text() === question)
    expect(row).toBeTruthy()
    expect(row?.attributes('title')).toBe(question)
    expect(row?.classes()).toContain('truncate')
    wrapper.unmount()
  })

  it('closes the conversations panel when the full brand mark is clicked', async () => {
    const wrapper = mountChrome()
    await wrapper.get('[data-testid="brand-wide"]').trigger('click')
    expect(wrapper.emitted('update:leftCollapsed')).toEqual([[true]])
    wrapper.unmount()
  })

  it('leaves the chat column unpadded so the transcript scrollbar can sit on the pane edge', () => {
    const wrapper = mountChrome()
    const style = wrapper.get('[data-testid="chat-column"]').attributes('style') ?? ''
    expect(style).not.toMatch(/padding-right/)
    expect(style).not.toMatch(/padding-left/)
    wrapper.unmount()
  })

  it('keeps the source panel from scrolling sideways', () => {
    const wrapper = mountChrome({ sourceOpen: true })
    const panel = wrapper.get('[data-testid="source-panel"]')
    expect(panel.classes()).toContain('min-w-0')
    expect(panel.classes()).toContain('overflow-x-hidden')
    wrapper.unmount()
  })
})
