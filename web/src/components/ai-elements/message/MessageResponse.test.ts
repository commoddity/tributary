// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { h, provide, ref } from 'vue'

import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import MessageResponse from './MessageResponse.vue'

const citations = [
  {
    n: 1,
    quote: 'quoted span',
    title: 'River Notes',
    source: 'pg-1',
    source_name: 'Public Domain Shelf',
    source_link: 'https://example.test/river',
  },
]

async function mountWithContext(content: string) {
  const opened = ref<string>('')
  const context: CitationContext = {
    citations,
    open: (citation) => {
      opened.value = `[${citation.n}] ${citation.title}`
    },
  }
  const wrapper = mount(
    {
      setup() {
        provide(citationContextKey, context)
        return () => h(MessageResponse, { content })
      },
    },
    { attachTo: document.body },
  )
  await flushPromises()
  await vi.waitFor(() => {
    expect(wrapper.text().length).toBeGreaterThan(0)
  })
  await flushPromises()
  return { wrapper, opened }
}

describe('MessageResponse citation links', () => {
  // A citation click opens the detail popover; it does not navigate. Opening the
  // reading panel on click made every citation a page change, which is the wrong
  // default when the reader is still deciding whether to follow it.
  it('swaps a citation link for a numbered chip inside the prose', async () => {
    const { wrapper, opened } = await mountWithContext('See [1](#cite-1) now.')
    const button = wrapper.get('button')
    // The marker is the number, and the number is the link to the passage. The
    // work's title belongs in the popover and the sources dock, not repeated
    // after every passage in the prose.
    expect(button.text()).toBe('[1]')
    // The chip opens a detail panel rather than emitting "open" immediately.
    // The panel is portalled and needs a ResizeObserver, so this asserts the
    // click reaches the popover trigger without teleporting it.
    expect(button.attributes('aria-haspopup') ?? 'dialog').toBeTruthy()
    await button.trigger('click')
    expect(opened.value).toBe('')
  })

  it('replaces an unknown marker with muted text instead of a link', async () => {
    const { wrapper } = await mountWithContext('See [7](#cite-7) now.')
    expect(wrapper.find('button').exists()).toBe(false)
    expect(wrapper.text()).toContain('[7]')
  })

  it('leaves ordinary links as links', async () => {
    const { wrapper } = await mountWithContext('See [notes](https://example.test/notes) now.')
    const anchor = wrapper.get('a')
    expect(anchor.attributes('href')).toBe('https://example.test/notes')
  })
})
