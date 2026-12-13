// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import PlanSkeletonEditor from './PlanSkeletonEditor.vue'

const concepts = [
  { id: 'c1', term: 'extraction', kind: 'concept', sense: 'what drains the surplus', gloss: 'drains it' },
  { id: 'c2', term: 'dependence', kind: 'concept', sense: 'the structure left behind', gloss: 'left behind' },
]

const relations = [
  { from: 'c1', to: 'c2', relation: 'determines', why: 'Extraction is what keeps the structure in place.' },
]

function mountEditor(overrides: Record<string, unknown> = {}) {
  return mount(PlanSkeletonEditor, {
    props: { concepts, relations, ...overrides },
  })
}

function lastSkeleton(wrapper: ReturnType<typeof mountEditor>) {
  const events = wrapper.emitted('update') as [{ concepts: typeof concepts; relations: typeof relations }][]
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
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts[1]!.sense).toBe('the structure the surplus leaves')
    expect(emitted.concepts[0]!.sense).toBe('what drains the surplus')
  })

  it('clears the derived diagram label when the meaning changes', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-sense"]')[0]!.setValue('a new meaning')
    expect(lastSkeleton(wrapper).concepts[0]!.gloss).toBe('')
  })

  it('moves an idea up and keeps every other row in place', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-up"]')[1]!.trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts.map((concept) => concept.id)).toEqual(['c2', 'c1'])
  })

  it('drops the arrows whose endpoint it removes', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-remove-concept"]')[0]!.trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts.map((concept) => concept.id)).toEqual(['c2'])
    expect(emitted.relations).toEqual([])
  })

  it('adds an idea with an id the plan does not already use', async () => {
    const wrapper = mountEditor()
    await wrapper.get('[data-testid="plan-skeleton-add-concept"]').trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts).toHaveLength(3)
    expect(emitted.concepts[2]!.id).toBe('c3')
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
