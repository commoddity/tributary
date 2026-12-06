// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'

// The card renders the plan graph, which is Vue Flow, which measures itself with
// a ResizeObserver that jsdom does not implement.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const plan = {
  question: 'How does Rodney explain colonial extraction?',
  method: 'literature-review',
  subQuestions: [
    {
      id: 'sq1',
      text: 'Which chapters describe the colonial economy?',
      rationale: 'Finds the passage that describes the restructuring.',
    },
    {
      id: 'sq2',
      text: 'What does independence change?',
      rationale: 'Locates what independence did to that structure.',
    },
  ],
  concepts: [
    { id: 'c1', term: 'Walter Rodney', kind: 'actor', period: '1972', sense: 'author of How Europe Underdeveloped Africa' },
    { id: 'c2', term: 'underdevelopment', kind: 'concept', sense: 'structural dependency produced by extraction' },
  ],
  relations: [
    { from: 'c1', to: 'c2', relation: 'expresses', sentence: 'Walter Rodney expresses underdevelopment.' },
  ],
  editable: true,
}

describe('ResearchPlanCard', () => {
  it('never shows an internal id', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const text = wrapper.text()
    expect(text).toContain('Which chapters describe the colonial economy?')
    // The ids that made the old screen unreadable must not appear anywhere,
    // including inside the diagram, which resolves them to terms.
    expect(text).not.toContain('c1')
    expect(text).not.toContain('sq1')
    expect(text).not.toContain('transforms_into')
  })

  it('shows the ideas and their connections without a disclosure', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-questions"]').exists()).toBe(true)
    // Always visible: the graph is the fastest way to see the plan's shape, and
    // hiding it behind a chevron was the wrong default.
    expect(wrapper.find('[data-testid="research-plan-concepts"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-relations"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-details"]').exists()).toBe(false)
  })

  // The fixture mirrors a real plan: a work and an author sit beside the ideas,
  // and the card must separate them.
  it('keeps works and authors out of the ideas list', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const ideas = wrapper.findAll('[data-testid="research-plan-concepts"] li')
    const text = ideas.map((item) => item.text()).join(' ')
    // The ideas are what the research is about; a book and its author are what
    // it reads. Listing them together was the previous confusion.
    expect(text).not.toContain('How Europe Underdeveloped Africa')
    expect(text).not.toContain('Walter Rodney')
    expect(text).toContain('underdevelopment')
  })

  it('lists sources separately, with the corpus year and author', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
        ],
      },
    })
    const works = wrapper.findAll('[data-testid="research-plan-works"] li')
    expect(works).toHaveLength(1)
    expect(works[0]!.text()).toContain('How Europe Underdeveloped Africa')
    expect(works[0]!.text()).toContain('Walter Rodney')
    expect(works[0]!.text()).toContain('1972')
    expect(works[0]!.text()).not.toContain('not in the corpus')
  })

  it('says when a named work is not in the corpus', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [{ title: 'A Book We Do Not Hold', in_corpus: false }] },
    })
    expect(wrapper.get('[data-testid="research-plan-works"]').text()).toContain('not in the corpus')
  })

  it('says when an idea has no definition rather than leaving it blank', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        concepts: [{ id: 'c1', term: 'capitalism', kind: 'concept' }],
        relations: [],
      },
    })
    // A bare label is not checkable. Saying so is more honest than an em dash
    // followed by nothing.
    expect(wrapper.get('[data-testid="research-plan-concepts"]').text()).toContain('no definition given')
  })

  it('lists each idea as its own bullet, with what it means here', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const items = wrapper.findAll('[data-testid="research-plan-concepts"] li')
    expect(items).toHaveLength(1)
    // The definition is the part that makes a bare label checkable.
    expect(items[0]!.text()).toContain('underdevelopment')
    expect(items[0]!.text()).toContain('structural dependency produced by extraction')
  })

  it('never colours a term like a link', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // Nothing here navigates, so nothing is blue: a blue term invited a click
    // that did nothing.
    expect(wrapper.find('[data-testid="research-plan-concepts"] .text-blue-600').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-relations"] .text-blue-600').exists()).toBe(false)
  })

  it('joins each pair with an arrow and an italic connector', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const relation = wrapper.get('[data-testid="research-plan-relations"] li')
    // The connector reads as a claim between two things, not as a third thing.
    const connector = relation.findAll('span.italic')
    expect(connector).toHaveLength(1)
    expect(connector[0]!.text().trim()).toBe('expresses')
    expect(relation.text()).toContain('→')
    // Both terms are still there, in reading order.
    const text = relation.text()
    expect(text.indexOf('Walter Rodney')).toBeLessThan(text.indexOf('expresses'))
    expect(text.indexOf('expresses')).toBeLessThan(text.indexOf('underdevelopment'))
  })

  it('does not print the model schema, only the terms', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.text()).toContain('underdevelopment')
    // "(actor, 1972)" is the schema leaking onto the page: a reader learns
    // nothing from being told an actor is an actor. The year belongs to the
    // work, in the sources list, and the kind is never printed.
    expect(wrapper.text()).not.toContain('(actor')
    expect(wrapper.text()).not.toContain('(concept')
    expect(wrapper.text()).not.toContain('(work')
  })

  it('shows what a question is for, not the search strings behind it', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const rationales = wrapper.findAll('[data-testid="research-plan-rationale"]')
    expect(rationales).toHaveLength(2)
    expect(rationales[0].text()).toContain('describes the restructuring')
    // The queries are model instructions. A reader who never sees them cannot
    // be shown them by accident.
    expect(wrapper.text()).not.toContain('Searches')
    expect(wrapper.text()).not.toContain('search_queries')
  })

  it('repeats the question, so the plan stands on its own', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-question"]').text()).toContain(
      'How does Rodney explain colonial extraction?',
    )
  })

  it('offers exactly two decisions at the checkpoint', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const buttons = wrapper.findAll('button').map((b) => b.text())
    // The disclosure is not a decision, so only the two actions are asserted.
    expect(buttons).toContain('Start research')
    expect(buttons).toContain('Change something')
    expect(buttons.filter((text) => text === 'Start research' || text === 'Change something')).toHaveLength(2)
  })

  it('opens an input when the reader wants to change something', async () => {
    // Attached, because the assertion is that the box takes focus: a detached
    // tree cannot hold document.activeElement.
    const wrapper = mount(ResearchPlanCard, { props: plan, attachTo: document.body })
    const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
    await change?.trigger('click')
    // The old button emitted an event that did nothing visible. It now leads
    // somewhere the reader can type.
    const box = wrapper.get('[data-testid="research-plan-instruction"]')
    expect(box.exists()).toBe(true)
    await wrapper.vm.$nextTick()
    expect(document.activeElement).toBe(box.element)
    wrapper.unmount()
  })

  it('sends the instruction the reader typed', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
    await change?.trigger('click')
    await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter, not the year.')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('edit')).toEqual([['Ask about the chapter, not the year.']])
  })

  it('will not submit an empty instruction', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
    await change?.trigger('click')
    const apply = wrapper.findAll('button').find((b) => b.text() === 'Apply the change')
    expect(apply?.attributes('disabled')).toBeDefined()
  })

  it('hides the actions once the plan is no longer editable', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false } })
    // The disclosure is a button too, so assert on the decisions rather than on
    // every button in the card.
    const decisions = wrapper.findAll('button').map((b) => b.text())
    expect(decisions).not.toContain('Start research')
    expect(decisions).not.toContain('Change something')
  })

  it('shows what changed after an edit', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, changeNote: 'Dropped question 3 and added one about debt after 1970.' },
    })
    expect(wrapper.text()).toContain('Dropped question 3')
  })
})
