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

  it('gives the source button a little more room below than above', () => {
    const wrapper = mountQuestion()
    const card = wrapper.get('[data-testid="research-question"] > div')
    expect(card.classes()).toContain('pb-2')
    expect(card.classes()).not.toContain('pb-3')
    const row = wrapper.get('[data-testid="view-sources-button"]').element.parentElement
    expect(row?.className ?? '').not.toContain('pb-')
  })

  it('keeps its rule when collapsed', () => {
    for (const collapsed of [false, true]) {
      const wrapper = mountQuestion({ collapsed })
      const rules = wrapper.findAll('.border-t')
      expect(rules.length).toBeGreaterThan(0)
      const inFold = rules.some((rule) => rule.element.closest('.grid') !== null)
      expect(inFold).toBe(false)
    }
  })

  it('shows the method badge in the question header', () => {
    const wrapper = mountQuestion({ method: 'simple-retrieval' })
    expect(wrapper.get('[data-testid="research-question-method"]').text()).toBe('Simple Retrieval')
  })

  it('omits the method badge when no method is known', () => {
    const wrapper = mountQuestion()
    expect(wrapper.find('[data-testid="research-question-method"]').exists()).toBe(false)
  })
})
