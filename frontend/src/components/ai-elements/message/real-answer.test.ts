// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { h, provide } from 'vue'

import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import type { CitationPayload } from '@/lib/api'
import MessageResponse from './MessageResponse.vue'

// The real answer text, copied verbatim from the stored message that a reader
// reported could not be clicked. Kept as a fixture because the failure depends
// on syntax the short test strings do not contain: LaTeX spans, two-digit
// markers, curly quotes and a marker inside a sentence about a ratio.
const realAnswer = [
  'The passages point to a relation of co-development under capitalist command, not identity.',
  '',
  '## The passages distinguish a relation among workers from a ratio of capital',
  '',
  'In [7], socialisation appears as the "collective worker". Organic composition is something else: [2] defines it as "the proportion of constant to variable capital," based on the technical composition of labour-power and means of production.',
  '',
  'This is why the passages do not support a simple equation. [10] distinguishes changes in the organic/technical composition from changes in the value of constant or variable capital, and [8] similarly separates changes in the method of production from mere value changes. A rise in \\(c/v\\) can therefore occur without a new socialisation of labour.',
  '',
  'The main tendency the passages trace is co-development through technical transformation. [7] argues that relative surplus value depends on changing the methods of production.',
  '',
  'The connection is not merely quantitative. [1], citing Marx on the "general intellect," describes the knowledge and skill of the "social brain" as being "absorbed into capital".',
  '',
  'Rising OCC does not mean that machines become the source of value. [5] links technological change to displacement. [6] insists on the centrality of labour.',
].join('\n')

const citations: CitationPayload[] = [
  { n: 1, quote: '', title: 'Encountering Education', source_name: 'A Shelf' },
  { n: 2, quote: '', title: 'Unequal Exchange', source_name: 'A Shelf' },
  { n: 5, quote: '', title: 'A Fifth Work', source_name: 'A Shelf' },
  { n: 6, quote: '', title: 'A Sixth Work', source_name: 'A Shelf' },
  { n: 7, quote: '', title: 'A Seventh Work', source_name: 'A Shelf' },
  { n: 8, quote: '', title: 'An Eighth Work', source_name: 'A Shelf' },
  { n: 10, quote: '', title: 'A Tenth Work', source_name: 'A Shelf' },
]

async function mountReal(content: string) {
  const opened: number[] = []
  const context: CitationContext = {
    citations,
    open: (citation) => { opened.push(citation.n) },
  }
  // The production path: CitedAnswer links the markers, then MessageResponse
  // renders the result and swaps each link for a chip.
  const wrapper = mount(
    {
      setup() {
        provide(citationContextKey, context)
        return () => h(MessageResponse, { content: linkCitationMarkers(content) })
      },
    },
    { attachTo: document.body },
  )
  await flushPromises()
  await vi.waitFor(() => expect(wrapper.text().length).toBeGreaterThan(0))
  await flushPromises()
  return { wrapper, opened }
}

describe('real answer citation rendering', () => {
  it('renders every in-range marker as a numbered chip', async () => {
    const { wrapper } = await mountReal(realAnswer)
    const buttons = wrapper.findAll('button')
    const labels = buttons.map((b) => b.text())
    // Numbers, in the order the answer cites them, and never a work's title: a
    // report citing one book repeatedly would otherwise repeat the title after
    // every passage.
    expect(labels).toEqual(['[7]', '[2]', '[10]', '[8]', '[7]', '[1]', '[5]', '[6]'])
    wrapper.unmount()
  })

  it('keeps the math span from swallowing the surrounding text', async () => {
    const { wrapper } = await mountReal(realAnswer)
    const text = wrapper.text()
    // If the LaTeX delimiters break the parser, everything after them disappears
    // and the reader sees a truncated answer with no later chips.
    expect(text).toContain('The main tendency the passages trace')
    expect(text).toContain('does not mean that machines become the source of value')
    wrapper.unmount()
  })

  it('opens each chip', async () => {
    const { wrapper } = await mountReal(realAnswer)
    const buttons = wrapper.findAll('button')
    expect(buttons.length).toBe(8)
    // The chip opens a detail panel rather than emitting "open". Close it with its
    // own control between clicks, because a popover that stays open makes the next
    // click toggle the same panel instead of opening another.
    for (const button of buttons) {
      await button.trigger('click')
      await flushPromises()
      expect(document.body.querySelector('[data-testid="citation-panel"]'), `chip ${button.text()}`).toBeTruthy()
      const close = document.body.querySelector('[aria-label="Close"]')
      expect(close, `no close button after ${button.text()}`).toBeTruthy()
      ;(close as HTMLElement).click()
      await flushPromises()
    }
    wrapper.unmount()
  })
})
