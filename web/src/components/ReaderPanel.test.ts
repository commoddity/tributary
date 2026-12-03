// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import ReaderPanel from './ReaderPanel.vue'

const documentJson = {
  id: 42,
  title: 'River Notes',
  kind: 'book',
  authors: [],
  source: { id: 'pg-1', name: 'Public Domain Shelf' },
  published_at: '1912-01-01T00:00:00Z',
  language: 'en',
  canonical_url: 'https://example.com/river',
  media_url: '',
}

const spanProps = {
  documentId: 42,
  chunkId: 9,
  sectionPath: ['Part I', 'Chapter 2'],
  charStart: 6,
  charEnd: 10,
}

const requests: { url: string; headers: Headers }[] = []

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function stubFetch(content: unknown, documentStatus = 200) {
  requests.length = 0
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    const target = String(url)
    requests.push({ url: target, headers: new Headers(init?.headers) })
    if (target.includes('/content')) {
      return jsonResponse(content)
    }
    return jsonResponse(documentJson, documentStatus)
  }))
}

describe('ReaderPanel', () => {
  beforeEach(() => {
    setToken('dev')
    if (!Element.prototype.scrollIntoView) {
      Element.prototype.scrollIntoView = () => {}
    }
    vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('loads the document and content and marks the cited span', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma',
      truncated: false,
      deep_link: 'https://example.com/river#:~:text=beta',
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(wrapper.get('mark').text()).toBe('beta')
    const urls = requests.map((r) => r.url)
    expect(urls.some((url) => new URL(url, 'http://local').pathname === '/v1/documents/42')).toBe(true)
    const contentUrl = urls.find((url) => url.includes('/content'))
    expect(contentUrl).toBeTruthy()
    const parsed = new URL(contentUrl!, 'http://local')
    expect(parsed.pathname).toBe('/v1/documents/42/content')
    expect(parsed.searchParams.getAll('section')).toEqual(['Part I', 'Chapter 2'])
    expect(parsed.searchParams.get('max_chars')).toBe('20000')
    expect(parsed.searchParams.get('offset')).toBeNull()
    expect(parsed.searchParams.has('chunk_id')).toBe(false)
    expect(urls.some((url) => url.includes('/v1/expand'))).toBe(false)
    for (const request of requests) {
      expect(request.headers.get('Authorization')).toBe('Bearer dev')
    }
    expect(wrapper.text()).toContain('River Notes')
    const anchor = wrapper.get('a')
    expect(anchor.text()).toBe('Open original')
    expect(anchor.attributes('href')).toBe(content.deep_link)
    expect(Element.prototype.scrollIntoView).toHaveBeenCalled()
    expect(wrapper.html()).not.toMatch(/<script/i)
  })

  it('says the passage was shortened and falls back to the canonical URL', async () => {
    stubFetch({
      document_id: 42,
      section: null,
      offset: 0,
      text: 'alpha beta',
      truncated: true,
      deep_link: '/read/42?chunk_id=9',
    })
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(wrapper.text()).toContain('This passage was shortened.')
    expect(wrapper.get('mark').text()).toBe('alpha beta')
    const href = wrapper.get('a').attributes('href')
    expect(href).toBe('https://example.com/river')
    expect(href).not.toBe('/read/42')
  })

  it('drops unsafe links and renders passage text as text', async () => {
    const unsafeDoc = { ...documentJson, canonical_url: 'javascript:alert(1)' }
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      requests.push({ url: String(url), headers: new Headers(init?.headers) })
      if (String(url).includes('/content')) {
        return jsonResponse({
          document_id: 42,
          section: null,
          offset: 0,
          text: '<script>alert(1)</script>',
          truncated: true,
          deep_link: 'javascript:alert(1)',
        })
      }
      return jsonResponse(unsafeDoc)
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(wrapper.find('a').exists()).toBe(false)
    expect(wrapper.html()).not.toMatch(/javascript:/i)
    expect(wrapper.text()).toContain('This passage was shortened.')
    expect(wrapper.html()).not.toMatch(/<script/i)
    expect(wrapper.text()).toContain('alert(1)')
  })

  it('shows the API message when the document is missing', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      requests.push({ url: String(url), headers: new Headers(init?.headers) })
      return jsonResponse({ error: 'not_found', message: 'document not found' }, 404)
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('document not found')
    expect(wrapper.find('mark').exists()).toBe(false)
  })

  it('does not fetch when the document id is missing', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, documentId: null },
    })
    await flushPromises()
    expect(fetchMock).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('No document id in this URL.')
  })
})
