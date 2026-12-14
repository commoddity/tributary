// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MethodPicker from './MethodPicker.vue'

const methods = [
  { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' as const },
  {
    name: 'compare-sources',
    description: 'Set sources beside each other.',
    works_mode: 'filter' as const,
    requirement: 'At least 2 works',
  },
  { name: 'build-a-timeline', description: 'Order by period.', requirement: 'A stated period or all time' },
]

describe('MethodPicker', () => {
  it('offers every method as one segment of a single control', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'literature-review' } })
    const group = wrapper.get('[data-testid="method-picker-choices"]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(group.classes()).toContain('rounded-full')
    expect(group.classes()).toContain('divide-x')
    const segments = wrapper.findAll('[role="radio"]')
    expect(segments.map((segment) => segment.attributes('data-testid'))).toEqual([
      'method-choice-literature-review',
      'method-choice-compare-sources',
      'method-choice-build-a-timeline',
    ])
    expect(segments.map((segment) => segment.text())).toEqual([
      'Literature Review',
      'Compare Sources',
      'Build A Timeline',
    ])
  })

  it('marks the chosen segment and only that one', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'compare-sources' } })
    expect(wrapper.get('[data-testid="method-choice-compare-sources"]').attributes('aria-checked')).toBe('true')
    expect(wrapper.get('[data-testid="method-choice-literature-review"]').attributes('aria-checked')).toBe('false')
  })

  it('fills the chosen segment in its own hue and tints the rest with their text colour', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'literature-review' } })
    const chosen = wrapper.get('[data-testid="method-choice-literature-review"]').attributes('style') ?? ''
    expect(chosen).toContain('background: var(--method-survey)')
    expect(chosen).toContain('var(--method-survey-border)')

    const other = wrapper.get('[data-testid="method-choice-compare-sources"]').attributes('style') ?? ''
    expect(other).toContain('color: var(--method-compare-text)')
    expect(other, 'an unchosen segment is not filled, or the row reads as three actions').not.toContain('background')
  })

  it('states the chosen method\'s own sentence under the control', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'compare-sources' } })
    const line = wrapper.get('[data-testid="method-description"]')
    expect(line.text()).toBe('Set sources beside each other.')
    expect(line.classes()).toContain('line-clamp-1')
  })

  it('states the chosen method requirement', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'compare-sources' } })
    expect(wrapper.get('[data-testid="method-requirement"]').text()).toContain('At least 2 works')
  })

  it('shows no requirement when the method declares none', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'literature-review' } })
    expect(wrapper.find('[data-testid="method-requirement"]').exists()).toBe(false)
  })

  it('emits the chosen name', async () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'literature-review' } })
    await wrapper.get('[data-testid="method-choice-compare-sources"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['compare-sources'])
  })

  it('offers the shipped methods in reading order, not alphabetical', () => {
    const shuffled = [
      { name: 'build-a-timeline', description: 'Order by period.' },
      { name: 'literature-review', description: 'Survey the range of positions.' },
      { name: 'compare-sources', description: 'Set sources beside each other.' },
    ]
    const wrapper = mount(MethodPicker, { props: { methods: shuffled, modelValue: 'literature-review' } })
    expect(wrapper.findAll('[role="radio"]').map((segment) => segment.text())).toEqual([
      'Literature Review',
      'Compare Sources',
      'Build A Timeline',
    ])
  })

  it('refuses a click while disabled, so a thread cannot change a ceiling it was made with', async () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'literature-review', disabled: true } })
    const segment = wrapper.get('[data-testid="method-choice-compare-sources"]')
    expect(segment.attributes('disabled')).toBeDefined()
    await segment.trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('invents no fourth hue for a method it does not know', () => {
    const wrapper = mount(MethodPicker, {
      props: {
        methods: [{ name: 'systematic-review', description: 'Pool the trials.' }],
        modelValue: 'systematic-review',
      },
    })
    const segment = wrapper.get('[data-testid="method-choice-systematic-review"]')
    expect(segment.attributes('style')).toBeUndefined()
    expect(segment.classes()).toContain('font-medium')
  })
})
