// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MethodPicker from './MethodPicker.vue'

const methods = [
  { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' },
  {
    name: 'compare-sources',
    description: 'Set sources beside each other.',
    works_mode: 'filter',
    requirement: 'At least 2 works',
  },
  { name: 'build-a-timeline', description: 'Order by period.', requirement: 'A stated period or all time' },
]

describe('MethodPicker', () => {
  it('offers every method with its description', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'literature-review' } })
    const options = wrapper.findAll('option')
    expect(options.map((o) => (o.element as HTMLOptionElement).value)).toEqual([
      'literature-review',
      'compare-sources',
      'build-a-timeline',
    ])
    expect(options[1].text()).toContain('Set sources beside each other.')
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
    await wrapper.get('select').setValue('compare-sources')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['compare-sources'])
  })

  it('reports the works mode of the chosen method', () => {
    const wrapper = mount(MethodPicker, { props: { methods, modelValue: 'compare-sources' } })
    expect(wrapper.props('methods')[1].works_mode).toBe('filter')
  })
})
