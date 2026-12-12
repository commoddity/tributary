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

  /**
   * It is a bar, not a sticky turn.
   *
   * As a `sticky` message inside the transcript it only appeared once the reader had
   * scrolled down to that message, so partway through a report there was no reminder of
   * what the report answered. Being a header outside the scroll box is the whole point,
   * so the component must not re-introduce `sticky` or `absolute` positioning.
   */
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

  /**
   * The button sits balanced in the card, with a little more room below than above.
   *
   * Equal padding values did not look equal: the button is a bordered pill, so its own
   * border sits above the card's bottom edge and the gap read as tight underneath. The
   * card's bottom padding is the single source of that gap, and the paragraph above
   * contributes the one over the button.
   */
  it('gives the source button a little more room below than above', () => {
    const wrapper = mountQuestion()
    const card = wrapper.get('[data-testid="research-question"] > div')
    // A few px more than the paragraph's padding above it, and only one source of it.
    expect(card.classes()).toContain('pb-2')
    expect(card.classes()).not.toContain('pb-3')
    // The button's own row adds nothing below it, so the two cannot stack up.
    const row = wrapper.get('[data-testid="view-sources-button"]').element.parentElement
    expect(row?.className ?? '').not.toContain('pb-')
  })

  /**
   * The rule stays when the question is collapsed.
   *
   * It lived inside the fold, so collapsing took it away and the header's text sat
   * directly against the source button. The rule separates the header from what follows,
   * which is a fact about the card rather than about the question's height.
   */
  it('keeps its rule when collapsed', () => {
    for (const collapsed of [false, true]) {
      const wrapper = mountQuestion({ collapsed })
      const rules = wrapper.findAll('.border-t')
      expect(rules.length).toBeGreaterThan(0)
      // And outside the collapsing grid, so no fold can hide it.
      const inFold = rules.some((rule) => rule.element.closest('.grid') !== null)
      expect(inFold).toBe(false)
    }
  })
})
