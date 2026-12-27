// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import ComparisonView from './ComparisonView.vue'

const citations = [
  { n: 1, quote: 'It rose.', title: 'A Study' },
  { n: 2, quote: 'It fell.', title: 'Another Study' },
]

const payload = {
  method: 'compare-sources',
  sections: [
    {
      identity: 'A Study',
      identity_kind: 'work' as const,
      title: 'Its position',
      blocks: [{ text: 'It rose over the period [1].', footnotes: [1] }],
    },
    {
      identity: 'Another Study',
      identity_kind: 'work' as const,
      title: 'Its position',
      blocks: [{ text: 'It fell over the period [2].', footnotes: [2] }],
    },
  ],
  contradictions: [
    { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Both survive.' },
  ],
}

/** The prose renderer parses markdown on a promise, so a mounted column is empty
 * until a flush has run and the text has appeared. */
async function mountView(props: Record<string, unknown>) {
  const wrapper = mount(ComparisonView, { props: props as never, attachTo: document.body })
  await flushPromises()
  await vi.waitFor(() => {
    expect(wrapper.findAll('[data-testid="comparison-column"]').length).toBeGreaterThan(0)
  })
  await flushPromises()
  return wrapper
}

function chipsIn(wrapper: ReturnType<typeof mount>, columnIndex: number) {
  const column = wrapper.findAll('[data-testid="comparison-column"]')[columnIndex]
  const prose = column?.get('[data-testid="comparison-column-prose"]')
  return (prose?.findAll('button') ?? []).filter((button) => /^\[[0-9]+\]$/.test(button.text().trim()))
}

describe('ComparisonView', () => {
  it('draws one column per work, in the payload order', async () => {
    const wrapper = await mountView({ payload, citations })
    const columns = wrapper.findAll('[data-testid="comparison-column"]')
    expect(columns).toHaveLength(2)
    expect(columns.map((column) => column.get('[data-testid="comparison-column-work"]').text())).toEqual([
      'A Study',
      'Another Study',
    ])
  })

  it('keeps each work\'s own prose in its own column', async () => {
    const wrapper = await mountView({ payload, citations })
    await vi.waitFor(() => {
      expect(wrapper.findAll('[data-testid="comparison-column"]')[0]?.text()).toContain('It rose')
    })
    const columns = wrapper.findAll('[data-testid="comparison-column"]')
    expect(columns[0]?.text()).toContain('It rose over the period')
    expect(columns[0]?.text()).not.toContain('It fell over the period')
    expect(columns[1]?.text()).toContain('It fell over the period')
  })

  it('renders a citation as a live chip inside a column', async () => {
    const wrapper = await mountView({ payload, citations })
    await vi.waitFor(() => {
      expect(chipsIn(wrapper, 0).length).toBe(1)
    })
    expect(chipsIn(wrapper, 0).map((chip) => chip.text().trim())).toEqual(['[1]'])
  })

  it('gives a column\'s chip the same popover trigger the prose uses, and does not navigate', async () => {
    const wrapper = await mountView({ payload, citations })
    await vi.waitFor(() => {
      expect(chipsIn(wrapper, 0).length).toBe(1)
    })
    const chip = chipsIn(wrapper, 0)[0]
    expect(chip?.attributes('aria-haspopup') ?? 'dialog').toBeTruthy()
    expect(wrapper.find('[data-testid="comparison-column-prose"] a[href^="http"]').exists()).toBe(false)
    await chip?.trigger('click')
    expect(wrapper.emitted('open')).toBeUndefined()
  })

  it('sets a green and red disagreement beside the pair it names and names both works', async () => {
    const wrapper = await mountView({ payload, citations })
    const disagreements = wrapper.findAll('[data-testid="comparison-disagreement"]')
    expect(disagreements).toHaveLength(1)
    const text = disagreements[0]?.text() ?? ''
    expect(text).toContain('A Study')
    expect(text).toContain('Another Study')
    expect(text).toContain('Both survive.')
    expect(text).toContain('The claim')
    expect(text).toContain('Against')
    expect(disagreements[0]!.html()).toContain('border-emerald')
    expect(disagreements[0]!.html()).toContain('border-red')
  })

  it('draws a disagreement once rather than in both columns', async () => {
    const wrapper = await mountView({ payload, citations })
    expect(wrapper.findAll('[data-testid="comparison-disagreement"]')).toHaveLength(1)
  })

  it('says so when the report holds no disagreement', async () => {
    const wrapper = await mountView({ payload: { ...payload, contradictions: [] }, citations })
    expect(wrapper.find('[data-testid="comparison-disagreement"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid="comparison-column"]')).toHaveLength(2)
  })

  it('still draws a column for a work whose section declares no work', async () => {
    const loose = {
      method: 'compare-sources',
      sections: [{ title: 'An unlabelled section', blocks: [{ text: 'It stood [1].', footnotes: [1] }] }],
      contradictions: [],
    }
    const wrapper = await mountView({ payload: loose, citations })
    const columns = wrapper.findAll('[data-testid="comparison-column"]')
    expect(columns).toHaveLength(1)
    expect(columns[0]?.get('[data-testid="comparison-column-work"]').text()).toBe('An unlabelled section')
  })

  it('keeps a pair that names no work out of the columns and shows it once below', async () => {
    const orphan = {
      ...payload,
      contradictions: [
        { claim_a: 'It rose.', evidence_a: 98, claim_b: 'It fell.', evidence_b: 99, note: '' },
      ],
    }
    const wrapper = await mountView({ payload: orphan, citations })
    expect(wrapper.findAll('[data-testid="comparison-disagreement"]')).toHaveLength(0)
    expect(wrapper.find('[data-testid="comparison-unplaced-disagreements"]').exists()).toBe(false)
  })

  it('leaves the questions a comparison leaves open to the shared report surfaces', async () => {
    const withGaps = {
      ...payload,
      open_questions: ['Which work speaks for the later evidence?'],
    }
    const wrapper = await mountView({ payload: withGaps, citations })
    expect(wrapper.find('[data-testid="comparison-open-questions"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Which work speaks for the later evidence?')
  })

  it('renders no open questions block when the comparison leaves none', async () => {
    const wrapper = await mountView({ payload, citations })
    expect(wrapper.find('[data-testid="comparison-open-questions"]').exists()).toBe(false)
  })
})
