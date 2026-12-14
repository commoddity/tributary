// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MethodBadge from './MethodBadge.vue'

describe('MethodBadge', () => {
  it('names each shipped method, and draws nothing before one is chosen', () => {
    const names = ['literature-review', 'compare-sources', 'build-a-timeline']
    expect(names.map((name) => mount(MethodBadge, { props: { name, testid: 'chip' } }).text())).toEqual([
      'Literature Review',
      'Compare Sources',
      'Build A Timeline',
    ])
    const empty = mount(MethodBadge, { props: { name: '', testid: 'chip' } })
    expect(empty.find('[data-testid="chip"]').exists()).toBe(false)
  })
})
