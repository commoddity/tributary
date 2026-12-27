// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import PinnedQuestion from './PinnedQuestion.vue'

const citations = [
  { n: 1, quote: 'a span', title: 'River Notes', authors: ['A. Writer'] },
  { n: 2, quote: 'another span', title: 'Second Book' },
]

function mountQuestion(props: Record<string, unknown> = {}) {
  return mount(PinnedQuestion, {
    props: { question: 'Where does the mechanism sit?', citations, collapsed: false, ...props },
  })
}

describe('PinnedQuestion', () => {
  it('shows the question, open by default', () => {
    const wrapper = mountQuestion()
    expect(wrapper.get('[data-testid="research-question-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.text()).toContain('Where does the mechanism sit?')
  })

  it('is a plain header rather than a sticky overlay', () => {
    const wrapper = mountQuestion()
    const root = wrapper.get('[data-testid="research-question"]')
    expect(root.classes()).not.toContain('sticky')
    expect(root.classes()).not.toContain('absolute')
    expect(root.classes()).not.toContain('fixed')
  })

  it('collapses from its header and reports the new state', async () => {
    const wrapper = mountQuestion()
    await wrapper.get('[data-testid="research-question-toggle"]').trigger('click')
    expect(wrapper.emitted('update:collapsed')).toEqual([[true]])
  })

  it('renders collapsed when told to', () => {
    const wrapper = mountQuestion({ collapsed: true })
    expect(wrapper.get('[data-testid="research-question-toggle"]').attributes('aria-expanded')).toBe('false')
  })

  it('offers the source list as a count of works', async () => {
    const wrapper = mountQuestion()
    const button = wrapper.get('[data-testid="view-sources-button"]')
    expect(button.text()).toContain('View all Sources (2)')
    await button.trigger('click')
    expect(wrapper.emitted('show-sources')).toHaveLength(1)
  })

  it('keeps the source button inside the collapsible body, so collapsing leaves the strip', () => {
    const wrapper = mountQuestion()
    const body = wrapper.get('#pinned-question-body')
    expect(body.find('[data-testid="view-sources-button"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="view-sources-button"]').element.closest('.grid')).not.toBeNull()
  })

  it('clips the tinted header to the container corners when collapsed', () => {
    const wrapper = mountQuestion({ collapsed: true })
    const card = wrapper.get('[data-testid="research-question"] > div')
    expect(card.classes()).toContain('overflow-hidden')
  })

  it('draws no second border under the header when collapsed', () => {
    const wrapper = mountQuestion({ collapsed: true })
    expect(wrapper.findAll('.border-t')).toHaveLength(0)
    const expanded = mountQuestion({ collapsed: false })
    expect(expanded.findAll('.border-t').length).toBeGreaterThan(0)
  })

  it('draws the rule only while the question is open', () => {
    const open = mountQuestion({ collapsed: false })
    expect(open.findAll('.border-t').length).toBeGreaterThan(0)
    const shut = mountQuestion({ collapsed: true })
    expect(shut.findAll('.border-t')).toHaveLength(0)
  })

  it('names the method in the question header and tints only the header', () => {
    const wrapper = mountQuestion({ method: 'simple-retrieval' })
    expect(wrapper.get('[data-testid="research-question-label"]').text()).toBe('Simple Retrieval')
    const toggle = wrapper.get('[data-testid="research-question-toggle"]')
    expect(toggle.attributes('style')).toContain('--method-retrieval')
    const card = wrapper.get('[data-testid="research-question"] > div')
    expect(card.attributes('style') ?? '').not.toContain('--method-retrieval')
  })

  it('falls back to the research-question header when no method is known', () => {
    const wrapper = mountQuestion()
    expect(wrapper.get('[data-testid="research-question-label"]').text()).toBe('Research question')
    expect(wrapper.get('[data-testid="research-question-toggle"]').attributes('style') ?? '').not.toContain(
      '--method-',
    )
  })
})
