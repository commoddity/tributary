// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'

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
    { term: 'Walter Rodney', kind: 'actor', period: '1972', sense: 'author of How Europe Underdeveloped Africa' },
    { term: 'underdevelopment', kind: 'concept' },
  ],
  relations: [
    { from: 'c1', to: 'c2', relation: 'expresses', sentence: 'Walter Rodney expresses underdevelopment.' },
  ],
  editable: true,
}

describe('ResearchPlanCard', () => {
  it('reads as sentences and never shows an internal id', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const text = wrapper.text()
    expect(text).toContain('Which chapters describe the colonial economy?')
    // The ids that made the old screen unreadable must not appear.
    expect(text).not.toContain('c1')
    expect(text).not.toContain('sq1')
    expect(text).not.toContain('transforms_into')
    await wrapper.get('[data-testid="research-plan-details"]').trigger('click')
    expect(wrapper.text()).toContain('Walter Rodney expresses underdevelopment.')
  })

  it('leads with the questions and keeps the background collapsed', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-questions"]').exists()).toBe(true)
    // The idea list is background: open by default it pushed the questions off
    // the top of the screen, so the least actionable part was the only visible
    // part.
    expect(wrapper.find('[data-testid="research-plan-concepts"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-relations"]').exists()).toBe(false)
  })

  it('does not print the model schema, only the terms', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    await wrapper.get('[data-testid="research-plan-details"]').trigger('click')
    expect(wrapper.text()).toContain('Walter Rodney')
    // "Walter Rodney (actor, 1972)" is the schema leaking onto the page: a
    // reader learns nothing from being told an actor is an actor.
    expect(wrapper.text()).not.toContain('(actor')
    expect(wrapper.text()).not.toContain('(concept')
    // The period is still shown, because it is information.
    expect(wrapper.text()).toContain('1972')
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
    // The disclosure is not a decision, so it is not counted here.
    expect(buttons.filter((text) => text !== '' && !text.includes('Show the ideas'))).toEqual([
      'Start research',
      'Change something',
    ])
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
