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
    source_name: 'River Press',
    authors: ['A. Example', 'B. Writer'],
    source_link: 'https://example.test/river-book',
    published_at: '1972-01-01T00:00:00Z',
  },
  {
    n: 2,
    quote: 'The canal grew towns.',
    title: 'Canal Article',
    kind: 'article',
    document_id: 43,
    chunk_id: 10,
    source_name: 'Canal Gazette',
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

  it('renders each work as a hoverable card that opens it in the reader', async () => {
    const wrapper = await mountView()
    const card = wrapper.findAll('[data-testid="simple-item-card"]')[0]!
    expect(card.classes()).toContain('border')
    expect(card.classes()).toContain('rounded-lg')
    expect(card.classes().join(' ')).toContain('hover:')
    expect(card.attributes('role')).toBe('button')
    expect(card.attributes('tabindex')).toBe('0')
    await card.trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toEqual(citations[0])
    wrapper.unmount()
  })

  it('offers open-in-context and open-original actions on the card', async () => {
    const wrapper = await mountView()
    const card = wrapper.findAll('[data-testid="simple-item-card"]')[0]!
    const context = card.get('[data-testid="simple-item-context"]')
    expect(context.text()).toContain('Show in Context')
    await context.trigger('click')
    expect(wrapper.emitted('open')).toHaveLength(1)

    const canonical = card.get('[data-testid="simple-item-canonical"]')
    expect(canonical.attributes('href')).toBe('https://example.test/river-book')
    expect(canonical.attributes('target')).toBe('_blank')
    expect(canonical.text()).toBe('Open Original')
    wrapper.unmount()
  })

  it('shows a source and author subheader under the title row', async () => {
    const wrapper = await mountView()
    const subheaders = wrapper.findAll('[data-testid="simple-item-subheader"]').map((item) => item.text())
    expect(subheaders).toEqual(['A. Example, B. Writer · River Press', 'Canal Gazette'])
    wrapper.unmount()
  })

  it('shows the book or article badge beside the date', async () => {
    const wrapper = await mountView()
    const badges = wrapper.findAll('[data-testid="simple-item-kind"]')
    expect(badges.length).toBeGreaterThan(0)
    expect(['Book', 'Article']).toContain(badges[0]!.text())
    const row = badges[0]!.element.parentElement
    expect(row?.querySelector('[data-testid="simple-item-date"]')).not.toBeNull()
    wrapper.unmount()
  })

  it('shows the publication date in an outlined bubble when known', async () => {
    const wrapper = await mountView()
    const dates = wrapper.findAll('[data-testid="simple-item-date"]')
    expect(dates).toHaveLength(1)
    expect(dates[0]!.text()).toContain('1972')
    expect(dates[0]!.classes().join(' ')).toContain('rounded-full')
    expect(dates[0]!.classes().join(' ')).toContain('border-border')
    expect(dates[0]!.classes().join(' ')).not.toContain('emerald')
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

  it('shows disagreements with both works named and their citations', async () => {
    const wrapper = await mountView({
      payload: {
        ...payload,
        contradictions: [
          { claim_a: 'The river changed [1].', evidence_a: 1, claim_b: 'The canal grew towns [2].', evidence_b: 2, note: 'Scale' },
        ],
        open_questions: ['Which gauge settles it?'],
      },
    })
    const disagreements = wrapper.findAll('[data-testid="simple-disagreement"]')
    expect(disagreements).toHaveLength(1)
    const text = disagreements[0]?.text() ?? ''
    expect(text).toContain('River Book')
    expect(text).toContain('Canal Article')
    expect(text).toContain('The river changed')
    expect(text).toContain('The canal grew towns')
    expect(wrapper.get('[data-testid="simple-open-questions"]').text()).toContain('Which gauge settles it?')
    wrapper.unmount()
  })

  it('shows no disagreement or open-question blocks when a simple answer has none', async () => {
    const wrapper = await mountView()
    expect(wrapper.find('[data-testid="simple-disagreements"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="simple-open-questions"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
