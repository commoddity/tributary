// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import PlanSkeletonEditor from './PlanSkeletonEditor.vue'

const concepts = [
  { id: 'c1', term: 'extraction', kind: 'concept', sense: 'what drains the surplus', gloss: 'drains it' },
  { id: 'c2', term: 'dependence', kind: 'concept', sense: 'the structure left behind', gloss: 'left behind' },
]

function mountEditor(overrides: Record<string, unknown> = {}) {
  return mount(PlanSkeletonEditor, {
    props: { concepts, ...overrides },
  })
}

function lastConcepts(wrapper: ReturnType<typeof mountEditor>) {
  const events = wrapper.emitted('update') as [typeof concepts][]
  return events[events.length - 1]![0]
}

describe('PlanSkeletonEditor', () => {
  it('renders one row per idea and no row for the arrows', () => {
    const wrapper = mountEditor()
    expect(wrapper.findAll('[data-testid="plan-skeleton-concept"]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="plan-skeleton-relation"]').exists()).toBe(false)
  })

  it('offers the idea and its meaning, and no third field', () => {
    const wrapper = mountEditor()
    const row = wrapper.findAll('[data-testid="plan-skeleton-concept"]')[0]!
    expect(row.find('[data-testid="plan-skeleton-term-c1"]').exists()).toBe(true)
    expect(row.find('[data-testid="plan-skeleton-sense"]').exists()).toBe(true)
    expect(row.find('[data-testid="plan-skeleton-gloss"]').exists()).toBe(false)
  })

  it('emits an edited sense for the row it belongs to', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-sense"]')[1]!.setValue('the structure the surplus leaves')
    const emitted = lastConcepts(wrapper)
    expect(emitted[1]!.sense).toBe('the structure the surplus leaves')
    expect(emitted[0]!.sense).toBe('what drains the surplus')
  })

  it('clears the derived diagram label when the meaning changes', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-sense"]')[0]!.setValue('a new meaning')
    expect(lastConcepts(wrapper)[0]!.gloss).toBe('')
  })

  it('moves an idea up and keeps every other row in place', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-up"]')[1]!.trigger('click')
    expect(lastConcepts(wrapper).map((concept) => concept.id)).toEqual(['c2', 'c1'])
  })

  it('sends only the concepts when it removes one, leaving the arrows to the server', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-remove-concept"]')[0]!.trigger('click')
    expect(lastConcepts(wrapper).map((concept) => concept.id)).toEqual(['c2'])
    expect(wrapper.emitted('update')).toHaveLength(1)
  })

  it('adds an idea with an id the plan does not already use', async () => {
    const wrapper = mountEditor()
    await wrapper.get('[data-testid="plan-skeleton-add-concept"]').trigger('click')
    const emitted = lastConcepts(wrapper)
    expect(emitted).toHaveLength(3)
    expect(emitted[2]!.id).toBe('c3')
  })

  it('leaves the works and actors to the Focus works control', () => {
    const wrapper = mountEditor({
      concepts: [
        ...concepts,
        { id: 'w1', term: 'A Study of Uneven Growth', kind: 'work' },
      ],
    })
    expect(wrapper.findAll('[data-testid="plan-skeleton-concept"]')).toHaveLength(2)
  })
})
