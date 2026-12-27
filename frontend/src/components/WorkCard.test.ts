// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import WorkCard from './WorkCard.vue'

const work = {
  title: 'River Notes',
  byline: 'Ada Rivera, Bo Chen',
  citations: [
    {
      n: 3,
      quote: 'q',
      kind: 'book',
      title: 'River Notes',
      authors: ['Ada Rivera', 'Bo Chen'],
      source_name: 'Public Domain Shelf',
      published_at: '1912-01-01T00:00:00Z',
    },
  ],
}

describe('WorkCard', () => {
  it('is a narrow bordered opaque card', () => {
    const wrapper = mount(WorkCard, { props: { work } })
    const card = wrapper.get('[data-testid="work-card"]')
    expect(card.classes()).toContain('border')
    expect(card.classes()).toContain('rounded-md')
    expect(card.classes()).toContain('bg-background')
    expect(card.classes()).not.toContain('bg-transparent')
  })

  it('renders the condensed metadata rows', () => {
    const wrapper = mount(WorkCard, { props: { work } })
    const card = wrapper.get('[data-testid="work-card"]')
    expect(card.text()).toContain('River Notes')
    expect(card.text()).toContain('Book')
    expect(card.text()).toContain('Ada Rivera, Bo Chen')
    expect(card.text()).toContain('Public Domain Shelf')
    expect(card.text()).toContain('1912')
  })

  it('omits absent fields without reserving space', () => {
    const wrapper = mount(WorkCard, {
      props: {
        work: {
          title: 'Bare Work',
          byline: '',
          citations: [{ n: 1, quote: 'q', kind: 'article', title: 'Bare Work' }],
        },
      },
    })
    expect(wrapper.findAll('[data-work-row]').map((row) => row.attributes('data-work-row'))).toEqual([
      'title',
      'passages',
    ])
  })

  it('opens the work when the card is clicked', async () => {
    const wrapper = mount(WorkCard, { props: { work } })
    await wrapper.get('[data-testid="work-card"]').trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ n: 3 })
  })

  it('opens the work from the keyboard', async () => {
    const wrapper = mount(WorkCard, { props: { work } })
    const card = wrapper.get('[data-testid="work-card"]')
    expect(card.attributes('role')).toBe('button')
    expect(card.attributes('tabindex')).toBe('0')
    await card.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('open')).toHaveLength(1)
  })

  it('leaves the passage triggers clickable inside the card', async () => {
    const wrapper = mount(WorkCard, {
      props: { work },
      slots: { passages: '<button data-passage="3">[3]</button>' },
    })
    const inner = wrapper.get('[data-passage="3"]')
    expect(inner.exists()).toBe(true)
    await inner.trigger('click')
    expect(wrapper.emitted('open')).toBeUndefined()
  })
})
