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
  it('omits the left add-focus tab when the work is not a focus work yet', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true, added: false },
    })
    expect(wrapper.find('[data-testid="document-card-add"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="document-card-added"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="document-card"]').classes()).toContain('pl-3')
  })

  it('renders a green checkmark tab when the doc is already added', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true, added: true },
    })
    const tab = wrapper.get('[data-testid="document-card-added"]')
    expect(tab.text()).toBe('✓')
    expect(tab.classes().some((c) => c.startsWith('bg-emerald'))).toBe(true)
    expect(tab.attributes('aria-pressed')).toBe('true')
    expect(tab.attributes('disabled')).toBeDefined()
    expect(tab.classes()).toContain('absolute')
    expect(tab.classes()).toContain('top-0')
    expect(tab.classes()).toContain('bottom-0')
    expect(tab.classes()).toContain('left-0')
    expect(wrapper.get('[data-testid="document-card"]').classes()).toContain('pl-11')
  })

  it('hides the add tab when the active context does not accept works', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: false },
    })
    expect(wrapper.find('[data-testid="document-card-add"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="document-card-added"]').exists()).toBe(false)
  })
})

describe('DocumentCard research row', () => {
  it('renders paired focus and exclude pills under the metadata', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true },
    })
    const row = wrapper.get('[data-testid="document-card-research-row"]')
    expect(row.text()).toContain('Research')
    expect(wrapper.get('[data-testid="document-card-focus"]').text()).toBe('+ Focus')
    expect(wrapper.get('[data-testid="document-card-exclude"]').text()).toBe('− Exclude')
  })

  it('stages focus and exclude clicks', async () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true },
    })
    await wrapper.get('[data-testid="document-card-focus"]').trigger('click')
    await wrapper.get('[data-testid="document-card-exclude"]').trigger('click')
    expect(wrapper.emitted('add')?.[0]).toEqual([doc])
    expect(wrapper.emitted('exclude')?.[0]).toEqual([doc])
  })

  it('colours an excluded card red and marks the pill', () => {
    const wrapper = mount(DocumentCard, {
      props: { document: doc, canAdd: true, excluded: true },
    })
    expect(wrapper.get('[data-testid="document-card"]').classes().some((c) => c.includes('red'))).toBe(true)
    expect(wrapper.get('[data-testid="document-card-exclude"]').text()).toBe('✕ Excluded')
    expect(wrapper.get('[data-testid="document-card-exclude"]').attributes('aria-pressed')).toBe('true')
  })
})
