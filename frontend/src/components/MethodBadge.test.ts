// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MethodBadge from './MethodBadge.vue'

describe('MethodBadge', () => {
  it('names each shipped method, and draws nothing before one is chosen', () => {
    const names = ['literature-review', 'compare-sources', 'build-a-timeline', 'simple-retrieval']
    expect(names.map((name) => mount(MethodBadge, { props: { name, testid: 'chip' } }).text())).toEqual([
      'Literature Review',
      'Compare Sources',
      'Build A Timeline',
      'Simple Retrieval',
    ])
    const empty = mount(MethodBadge, { props: { name: '', testid: 'chip' } })
    expect(empty.find('[data-testid="chip"]').exists()).toBe(false)
  })

  it('wears a hue of its own, so the three methods are never mistaken for each other', () => {
    const hueOf = (name: string) =>
      mount(MethodBadge, { props: { name, testid: 'chip' } }).get('[data-testid="chip"]').attributes('data-method')

    const survey = hueOf('literature-review')
    const compare = hueOf('compare-sources')
    const timeline = hueOf('build-a-timeline')
    const retrieval = hueOf('simple-retrieval')
    expect(new Set([survey, compare, timeline, retrieval]).size).toBe(4)
    expect(survey).toBe('survey')
    expect(compare).toBe('compare')
    expect(timeline).toBe('timeline')
    expect(retrieval).toBe('retrieval')
  })

  it('tints the chip from its own method tokens, and no other', () => {
    const chip = mount(MethodBadge, { props: { name: 'compare-sources', testid: 'chip' } }).get('[data-testid="chip"]')
    expect(chip.attributes('style')).toContain('--method-compare')
    expect(chip.attributes('style')).not.toContain('--method-survey')
    expect(chip.attributes('style')).not.toContain('--method-timeline')
  })

  it('leaves an unknown method on the neutral surface rather than inventing a fourth hue', () => {
    const chip = mount(MethodBadge, { props: { name: 'an-operator-method', testid: 'chip' } }).get('[data-testid="chip"]')
    expect(chip.attributes('data-method')).toBe('')
    expect(chip.attributes('style') ?? '').not.toContain('--method-')
    expect(chip.text()).toBe('An Operator Method')
  })

  it('is tall enough that the caps do not touch the pill', () => {
    const chip = mount(MethodBadge, { props: { name: 'literature-review', testid: 'chip' } }).get('[data-testid="chip"]')
    expect(chip.classes()).toContain('py-1.5')
    expect(chip.classes()).toContain('px-3')
    expect(chip.classes()).toContain('leading-none')
  })
})
