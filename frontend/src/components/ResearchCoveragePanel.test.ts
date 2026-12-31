// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchCoveragePanel from './ResearchCoveragePanel.vue'

class ResizeObserverStub {
  observe() { }
  unobserve() { }
  disconnect() { }
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  document.body.innerHTML = ''
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

const coverage = {
  sub_questions: [
    {
      id: 'sq_1',
      text: 'What did the debates say?',
      evidence_count: 3,
      passages: [
        { chunk_id: 'c1', title: 'Book A', authors: ['Author A'], quote: 'A key quote', note: 'A note' },
      ],
      titles: ['Book A', 'Book B'],
      quotes: ['A key quote'],
      notes: ['A note'],
      answered: true,
      sufficient: true,
      review_gaps: [],
    },
    {
      id: 'sq_2',
      text: 'What happened next?',
      evidence_count: 0,
      passages: [],
      titles: [],
      quotes: [],
      notes: [],
      answered: false,
      sufficient: false,
      review_gaps: ['No source covers the second question.'],
    },
  ],
  review_gaps: ['Missing coverage on period 2.'],
}

describe('ResearchCoveragePanel', () => {
  it('renders per-question coverage and emits approve and stop', async () => {
    const wrapper = mount(ResearchCoveragePanel, {
      props: { coverage },
    })

    expect(wrapper.text()).toContain('What did the debates say?')
    expect(wrapper.text()).toContain('Book A')
    expect(wrapper.text()).toContain('A key quote')
    expect(wrapper.text()).toContain('A note')
    expect(wrapper.text()).toContain('No source covers the second question.')
    expect(wrapper.text()).toContain('Missing coverage on period 2.')

    await wrapper.get('[data-testid="research-coverage-approve"]').trigger('click')
    expect(wrapper.emitted('approve')).toHaveLength(1)

    await wrapper.get('[data-testid="research-coverage-stop"]').trigger('click')
    expect(wrapper.emitted('stop')).toHaveLength(1)
  })

  it('shows an empty state when no evidence was collected', () => {
    const wrapper = mount(ResearchCoveragePanel, {
      props: { coverage: { sub_questions: [], review_gaps: [] } },
    })

    expect(wrapper.text()).toContain('No evidence was collected for this plan yet.')
  })
})
