// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import CitationChip from './CitationChip.vue'
import type { CitationPayload } from '@/lib/api'

const base: CitationPayload = { n: 1, quote: 'A quoted sentence.', title: 'River Notes', source: 'Example' }

// The card body is a reka-ui hover card: its content is portalled and only
// mounts on a real pointer interaction, which jsdom does not simulate. The
// chip's own contract is what these tests cover, so the body is stubbed and its
// rendered output asserted through the slot content the chip passes down.
function render(citation: CitationPayload) {
  return mount(CitationChip, {
    props: { citation },
    global: {
      stubs: {
        InlineCitation: { template: '<div><slot /></div>' },
        InlineCitationCard: { template: '<div><slot /></div>' },
        InlineCitationCardTrigger: {
          props: ['label'],
          template: '<button>{{ label }}</button>',
        },
        InlineCitationCardBody: { template: '<div data-test="card-body"><slot /></div>' },
        InlineCitationSource: {
          props: ['title', 'description'],
          template: '<div>{{ title }} {{ description }}</div>',
        },
        InlineCitationQuote: { template: '<blockquote><slot /></blockquote>' },
      },
    },
  })
}

describe('CitationChip source link', () => {
  it('renders an Open original link when the server supplied one', () => {
    const wrapper = render({ ...base, source_link: 'https://example.org/articles/river' })

    const link = wrapper.find('a[href="https://example.org/articles/river"]')
    expect(link.exists()).toBe(true)
    expect(link.text()).toContain('Open original')
    expect(link.attributes('rel')).toBe('noopener noreferrer')
    expect(link.attributes('target')).toBe('_blank')
  })

  it('renders no link when the source link is empty', () => {
    const wrapper = render({ ...base, source_link: '' })

    expect(wrapper.find('a[target="_blank"]').exists()).toBe(false)
  })

  it('shows the chapter for a book citation', () => {
    const wrapper = render({
      ...base,
      kind: 'book',
      title: 'A Book',
      locator: { document_id: 3, section_path: ['Part I', 'Chapter 2'] },
    })

    expect(wrapper.text()).toContain('Chapter 2')
  })

  it('never builds a link from a canonical url the client received', () => {
    const wrapper = render({
      ...base,
      source_link: undefined,
      canonical_url: 'https://example.org/should-not-render',
    } as CitationPayload)

    expect(wrapper.html()).not.toContain('should-not-render')
  })
})
