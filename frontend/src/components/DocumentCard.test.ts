// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import DocumentCard from './DocumentCard.vue'
import type { BrowseDocument } from '@/lib/api'

const doc: BrowseDocument = {
  id: 1,
  title: 'The Accumulation of Waste Companion',
  authors: ['Ali Kadri'],
  kind: 'book',
  published_at: '2026-12-04T00:00:00Z',
}

describe('DocumentCard add tab', () => {
  it('renders a full-height left bordered faded-blue tab with rotated ADD FOCUS text and a tooltip', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true, added: false },
    })
    const tab = wrapper.get('[data-testid="document-card-add"]')
    expect(tab.text()).toBe('+ ADD FOCUS')
    expect(tab.find('span.rotate-90 span').text()).toBe('+')
    expect(tab.attributes('title')).toBe(`Add ${doc.title} as a focus work`)
    expect(tab.attributes('aria-label')).toBe(`Add ${doc.title} as a focus work`)
    expect(tab.classes()).toContain('absolute')
    expect(tab.classes()).toContain('top-0')
    expect(tab.classes()).toContain('bottom-0')
    expect(tab.classes()).toContain('left-0')
    expect(tab.classes()).toContain('border-r')
    expect(tab.classes().some((c) => c.startsWith('bg-blue'))).toBe(true)
    expect(tab.find('span.rotate-90').exists()).toBe(true)
    expect(tab.attributes('aria-pressed')).toBe('false')
    expect(tab.attributes('disabled')).toBeUndefined()
  })

  it('renders a green left tab with a check when the doc is already added', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true, added: true },
    })
    const tab = wrapper.get('[data-testid="document-card-added"]')
    expect(tab.text()).toBe('✓')
    expect(tab.classes().some((c) => c.startsWith('bg-emerald'))).toBe(true)
    expect(tab.attributes('aria-pressed')).toBe('true')
    expect(tab.attributes('disabled')).toBeDefined()
  })

  it('emits add when the tab is clicked', async () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true, added: false },
    })
    await wrapper.get('[data-testid="document-card-add"]').trigger('click')
    expect(wrapper.emitted('add')?.[0]).toEqual([doc])
  })

  it('hides the add tab when the active context does not accept works', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: false },
    })
    expect(wrapper.find('[data-testid="document-card-add"]').exists()).toBe(false)
  })
})
