// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchScopePanel from './ResearchScopePanel.vue'

const methods = [
  { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' as const },
  {
    name: 'compare-sources',
    description: 'Set sources beside each other.',
    works_mode: 'filter' as const,
    requirement: 'At least 2 works',
  },
  { name: 'build-a-timeline', description: 'Order by period.' },
]

const kinds = [
  { kind: 'article', count: 12 },
  { kind: 'book', count: 4 },
  { kind: 'other', count: 2 },
]

function mountPanel(overrides: Record<string, unknown> = {}) {
  return mount(ResearchScopePanel, {
    props: {
      methods,
      kinds,
      method: 'literature-review',
      selectedKinds: ['article', 'book'],
      includeNews: true,
      works: [],
      ...overrides,
    },
  })
}

function lastBlocked(wrapper: ReturnType<typeof mountPanel>): string {
  const events = wrapper.emitted('blocked') as string[][] | undefined
  return events && events.length > 0 ? events[events.length - 1][0] : ''
}

describe('ResearchScopePanel', () => {
  it('starts collapsed and names itself', () => {
    const wrapper = mountPanel()
    expect(wrapper.get('[data-testid="scope-panel-toggle"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.text()).toContain('Research setup')
  })

  it('offers the method picker inside, and the kind pills from the corpus, excluding other', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="method-picker"]').exists()).toBe(true)
    const pills = wrapper.findAll('[data-testid="scope-kind-pill"]')
    expect(pills.map((pill) => pill.text())).toEqual(['article', 'book'])
  })

  it('reports nothing blocking for literature-review', () => {
    const wrapper = mountPanel()
    expect(lastBlocked(wrapper)).toBe('')
  })

  it('shows the requirement and blocks a comparison with one work', async () => {
    const wrapper = mountPanel({ method: 'compare-sources', works: ['A Study of Uneven Growth'] })
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="method-requirement"]').text()).toContain('At least 2 works')
    expect(lastBlocked(wrapper)).toContain('two works')
    expect(wrapper.get('[data-testid="scope-panel-blocked"]').text()).toContain('two works')
  })

  it('stops blocking once a second work is chosen', async () => {
    const wrapper = mountPanel({
      method: 'compare-sources',
      works: ['A Study of Uneven Growth', 'Economic Development'],
    })
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(lastBlocked(wrapper)).toBe('')
    expect(wrapper.find('[data-testid="scope-panel-blocked"]').exists()).toBe(false)
  })

  it('blocks a question with every kind off', async () => {
    const wrapper = mountPanel({ selectedKinds: [] })
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(lastBlocked(wrapper)).toContain('at least one kind')
  })

  it('emits the staged kinds when a pill is toggled', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await wrapper.get('[data-testid="scope-kind-pill"]').trigger('click')
    expect(wrapper.emitted('update:selectedKinds')?.[0]).toEqual([['book']])
  })

  it('summarises the departures from the default when collapsed', () => {
    const wrapper = mountPanel({ method: 'compare-sources', includeNews: false })
    const summary = wrapper.get('[data-testid="scope-panel-summary"]').text()
    expect(summary).toContain('Compare Sources')
    expect(summary).toContain('news outlets excluded')
  })

  it('wears the works control the method declares, and no other', async () => {
    const compare = mountPanel({ method: 'compare-sources' })
    await compare.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(compare.get('[data-testid="scope-works"]').text()).toContain('Compare these')

    const survey = mountPanel({ method: 'literature-review' })
    await survey.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(survey.get('[data-testid="scope-works"]').text()).toContain('Read these too')

    const timeline = mountPanel({ method: 'build-a-timeline' })
    await timeline.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(timeline.find('[data-testid="scope-works"]').exists()).toBe(false)
  })

  it('offers a way to add a work, so a comparison can be satisfied', async () => {
    const wrapper = mountPanel({ method: 'compare-sources' })
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(lastBlocked(wrapper)).toContain('two works')

    await wrapper.get('[data-testid="scope-work-search"]').setValue('Uneven')
    await wrapper.get('[data-testid="scope-work-search-button"]').trigger('click')
    expect(wrapper.emitted('searchSources')?.[0]).toEqual(['Uneven'])

    await wrapper.setProps({
      sourceResults: [{ id: 781, title: 'A Study of Uneven Growth' }],
    })
    await wrapper.get('[data-testid="scope-work-result"]').trigger('click')
    expect(wrapper.emitted('update:works')?.[0]).toEqual([['A Study of Uneven Growth']])
  })

  it('clears the block once the added works reach the declared minimum', async () => {
    const wrapper = mountPanel({
      method: 'compare-sources',
      works: ['A Study of Uneven Growth'],
      sourceResults: [{ id: 1438, title: 'Economic Development' }],
    })
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(lastBlocked(wrapper)).toContain('two works')

    await wrapper.get('[data-testid="scope-work-result"]').trigger('click')
    await wrapper.setProps({ works: ['A Study of Uneven Growth', 'Economic Development'] })
    expect(lastBlocked(wrapper)).toBe('')
  })

  it('keeps a chosen work out of the results rather than offering it twice', async () => {
    const wrapper = mountPanel({
      method: 'compare-sources',
      works: ['A Study of Uneven Growth'],
      sourceResults: [{ id: 781, title: 'A Study of Uneven Growth' }],
    })
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    expect(wrapper.find('[data-testid="scope-work-result"]').exists()).toBe(false)
  })
})
