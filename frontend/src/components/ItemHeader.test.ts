// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ItemHeader from './ItemHeader.vue'

const full = {
  title: 'River Notes',
  kind: 'book',
  publication: 'Public Domain Shelf',
  authors: 'Ada Rivera, Bo Chen',
  date: '17 March 2026',
  citedFor: 'a methodology would be independent of time and place',
  favourite: true,
  favouriteLabel: 'Favourited',
}

function rows(wrapper: ReturnType<typeof mount>) {
  return wrapper.findAll('[data-header-row]').map((row) => row.attributes('data-header-row'))
}

describe('ItemHeader', () => {
  it('reads the five rows top-down', () => {
    const wrapper = mount(ItemHeader, { props: full })
    expect(rows(wrapper)).toEqual(['title', 'publication', 'author-date', 'cited-for', 'actions'])
  })

  it('omits an absent row without reserving space', () => {
    const wrapper = mount(ItemHeader, {
      props: { title: 'River Notes', kind: 'article', favourite: false },
    })
    expect(rows(wrapper)).toEqual(['title', 'actions'])
  })

  it('puts the title, the type badge and the favourite control on the first row', () => {
    const wrapper = mount(ItemHeader, { props: full })
    const title = wrapper.get('[data-header-row="title"]')
    expect(title.text()).toContain('River Notes')
    expect(title.text()).toContain('Book')
    expect(title.find('[data-testid="item-header-favourite"]').exists()).toBe(true)
  })

  it('joins the author and the date on one row', () => {
    const wrapper = mount(ItemHeader, { props: full })
    const row = wrapper.get('[data-header-row="author-date"]')
    expect(row.text()).toContain('Ada Rivera, Bo Chen')
    expect(row.text()).toContain('17 March 2026')
  })

  it('tints the cited-for panel blue', () => {
    const wrapper = mount(ItemHeader, { props: full })
    const row = wrapper.get('[data-header-row="cited-for"]')
    expect(row.classes()).toContain('bg-blue-50/70')
    expect(row.classes()).toContain('border-blue-300/70')
  })

  it('wraps the cited-for note in a bordered panel', () => {
    const wrapper = mount(ItemHeader, { props: full })
    const row = wrapper.get('[data-header-row="cited-for"]')
    expect(row.text()).toContain('Cited for')
    expect(row.classes()).toContain('border')
    expect(row.classes()).toContain('rounded-md')
  })

  it('renders the actions it is given, in the order it is given them', () => {
    const wrapper = mount(ItemHeader, {
      props: full,
      slots: {
        actions: '<button data-action="context">Show in Context</button><button data-action="full">Show Full Screen</button>',
      },
    })
    const actions = wrapper.get('[data-header-row="actions"]')
    expect(actions.findAll('button').map((button) => button.attributes('data-action'))).toEqual(['context', 'full'])
  })

  it('separates the header from the passage with a bottom border and a shadow', () => {
    const wrapper = mount(ItemHeader, { props: full })
    const root = wrapper.get('[data-testid="item-header"]')
    expect(root.classes()).toContain('border-b')
    expect(root.classes()).toContain('shadow-sm')
  })

  it('renders a subheader between the author/date row and the cited-for row', () => {
    const wrapper = mount(ItemHeader, {
      props: full,
      slots: { subheader: '<nav data-testid="chapter-nav">Chapter 1</nav>' },
    })
    expect(rows(wrapper)).toEqual([
      'title',
      'publication',
      'author-date',
      'subheader',
      'cited-for',
      'actions',
    ])
    expect(wrapper.get('[data-header-row="subheader"]').text()).toBe('Chapter 1')
  })

  it('reserves no space when the subheader slot is empty', () => {
    const wrapper = mount(ItemHeader, { props: full })
    expect(rows(wrapper)).toEqual(['title', 'publication', 'author-date', 'cited-for', 'actions'])
  })

  it('renders no favourite control when the caller has none to offer', () => {
    const wrapper = mount(ItemHeader, {
      props: { title: 'River Notes', kind: 'article', showFavourite: false },
    })
    expect(wrapper.find('[data-testid="item-header-favourite"]').exists()).toBe(false)
  })
})
