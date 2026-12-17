// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import SimpleRetrievalView from './SimpleRetrievalView.vue'

const citations = [
  {
    n: 1,
    quote: 'The river changed.',
    title: 'River Book',
    kind: 'book',
    document_id: 42,
    chunk_id: 9,
    source_link: 'https://example.test/river-book',
  },
  {
    n: 2,
    quote: 'The canal grew towns.',
    title: 'Canal Article',
    kind: 'article',
    document_id: 43,
    chunk_id: 10,
    source_link: 'https://example.test/canal-article',
  },
]

const payload = {
  job_id: 'job-1',
  method: 'simple-retrieval',
  summary: 'These works answer it [1].',
  sections: [
    {
      identity: 'River Book',
      identity_kind: 'work' as const,
      title: 'River Book',
      blocks: [{ text: 'The book explains the river [1].', footnotes: [1] }],
    },
    {
      identity: 'Canal Article',
      identity_kind: 'work' as const,
      title: 'Canal Article',
      blocks: [{ text: 'The article argues about towns [2].', footnotes: [2] }],
    },
  ],
}

async function mountView(props: Record<string, unknown> = {}) {
  const wrapper = mount(SimpleRetrievalView, {
    props: { payload, citations, ...props } as never,
    attachTo: document.body,
  })
  await flushPromises()
  await vi.waitFor(() => {
    expect(wrapper.findAll('[data-testid="simple-item"]').length).toBeGreaterThan(0)
  })
  await flushPromises()
  return wrapper
}

describe('SimpleRetrievalView', () => {
  it('renders Books and Articles lists with one entry per work', async () => {
    const wrapper = await mountView()
    expect(wrapper.find('[data-testid="simple-group-books"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="simple-group-articles"]').exists()).toBe(true)
    const heading = wrapper.findAll('[data-testid="simple-group-heading"]').map((h) => h.text())
    expect(heading).toEqual(['Books', 'Articles'])
    expect(wrapper.findAll('[data-testid="simple-item"]')).toHaveLength(2)
    wrapper.unmount()
  })

  it('omits a list for a kind with no matches', async () => {
    const wrapper = await mountView({
      payload: { ...payload, sections: [payload.sections[0]] },
      citations,
    })
    expect(wrapper.find('[data-testid="simple-group-books"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="simple-group-articles"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('links the title to the reader view and the canonical URL, and opens on click', async () => {
    const wrapper = await mountView()
    const title = wrapper.findAll('[data-testid="simple-item-title"]')[0]!
    expect(title.attributes('href')).toContain('/read/42')
    await title.trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toEqual(citations[0])

    const canonical = wrapper.findAll('[data-testid="simple-item-canonical"]')[0]!
    expect(canonical.attributes('href')).toBe('https://example.test/river-book')
    expect(canonical.attributes('target')).toBe('_blank')
    wrapper.unmount()
  })

  it('renders the explanation with interactive citation markers', async () => {
    const wrapper = await mountView()
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('The book explains the river')
    })
    const chips = wrapper.findAll('button').filter((button) => /^\[[0-9]+\]$/.test(button.text().trim()))
    expect(chips.map((chip) => chip.text().trim())).toEqual(['[1]', '[2]'])
    wrapper.unmount()
  })
})
