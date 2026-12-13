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
  it('renders one row per concept and one per relation', () => {
    const wrapper = mountEditor()
    expect(wrapper.findAll('[data-testid="plan-skeleton-concept"]')).toHaveLength(2)
    expect(wrapper.findAll('[data-testid="plan-skeleton-relation"]')).toHaveLength(1)
  })

  it('emits an edited sense for the row it belongs to', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-sense"]')[1]!.setValue('the structure the surplus leaves')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts[1]!.sense).toBe('the structure the surplus leaves')
    expect(emitted.concepts[0]!.sense).toBe('what drains the surplus')
  })

  it('moves a concept up and keeps every other row in place', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-up"]')[1]!.trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts.map((concept) => concept.id)).toEqual(['c2', 'c1'])
  })

  it('drops the relations whose endpoint it removes', async () => {
    const wrapper = mountEditor()
    await wrapper.findAll('[data-testid="plan-skeleton-remove-concept"]')[0]!.trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts.map((concept) => concept.id)).toEqual(['c2'])
    expect(emitted.relations).toEqual([])
  })

  it('adds a concept with an id the plan does not already use', async () => {
    const wrapper = mountEditor()
    await wrapper.get('[data-testid="plan-skeleton-add-concept"]').trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.concepts).toHaveLength(3)
    expect(emitted.concepts[2]!.id).toBe('c3')
  })

  it('offers the closed predicate list and no free text', async () => {
    const wrapper = mountEditor()
    const predicates = wrapper
      .get('[data-testid="plan-skeleton-relation-predicate"]')
      .findAll('option')
      .map((option) => option.element.textContent?.trim())
    expect(predicates).toEqual([
      'contradicts',
      'mediates',
      'reproduces',
      'determines',
      'transforms_into',
      'presupposes',
      'expresses',
    ])
  })

  it('will not add a relation when there is only one idea to relate', () => {
    const wrapper = mountEditor({ concepts: [concepts[0]], relations: [] })
    expect(wrapper.get('[data-testid="plan-skeleton-add-relation"]').attributes('disabled')).toBeDefined()
  })

  it('leaves the works and actors to the Focus works control', () => {
    const wrapper = mountEditor({
      concepts: [
        ...concepts,
        { id: 'w1', term: 'A Study of Uneven Growth', kind: 'work' },
      ],
    })
    expect(wrapper.findAll('[data-testid="plan-skeleton-concept"]')).toHaveLength(2)
    const from = wrapper
      .get('[data-testid="plan-skeleton-relation-from"]')
      .findAll('option')
      .map((option) => option.element.textContent?.trim())
    expect(from).toContain('A Study of Uneven Growth')
  })

  it('moves a relation up and keeps the rest of the order', async () => {
    const wrapper = mountEditor({
      relations: [
        ...relations,
        { from: 'c2', to: 'c1', relation: 'presupposes', why: 'The second reads the first back.' },
      ],
    })
    await wrapper.findAll('[data-testid="plan-skeleton-relation-up"]')[1]!.trigger('click')
    const emitted = lastSkeleton(wrapper)
    expect(emitted.relations.map((rel) => rel.relation)).toEqual(['presupposes', 'determines'])
  })
})
