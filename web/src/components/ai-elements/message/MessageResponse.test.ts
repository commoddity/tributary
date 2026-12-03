// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { h, provide, ref } from 'vue'

import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import MessageResponse from './MessageResponse.vue'

const citations = [{ n: 1, quote: 'quoted span', title: 'River Notes', source: 'pg-1' }]

async function mountWithContext(content: string) {
  const opened = ref<string>('')
  const context: CitationContext = {
    citations,
    open: (citation) => {
      opened.value = `[${citation.n}] ${citation.title}`
    },
  }
  const wrapper = mount({
    setup() {
      provide(citationContextKey, context)
      return () => h(MessageResponse, { content })
    },
  })
  await flushPromises()
  await vi.waitFor(() => {
    expect(wrapper.text().length).toBeGreaterThan(0)
  })
  await flushPromises()
  return { wrapper, opened }
}

describe('MessageResponse citation links', () => {
  it('swaps a citation link for a chip inside the prose', async () => {
    const { wrapper, opened } = await mountWithContext('See [1](#cite-1) now.')
    const button = wrapper.get('button')
    expect(button.text()).toBe('[1]')
    await button.trigger('click')
    expect(opened.value).toBe('[1] River Notes')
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
