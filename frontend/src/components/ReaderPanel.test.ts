// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import ReaderPanel from './ReaderPanel.vue'

const documentJson = {
  id: 42,
  title: 'River Notes',
  kind: 'book',
  authors: ['A. Example'],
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
      Element.prototype.scrollIntoView = () => { }
    }
    vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(() => { })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('renders one <p> per paragraph when paragraph_starts is present and keeps highlight within each', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, charStart: 6, charEnd: 16 } })
    await flushPromises()
    const paragraphs = wrapper.findAll('p.leading-relaxed')
    expect(paragraphs).toHaveLength(2)
    expect(paragraphs[0]!.text()).toBe('alpha beta')
    expect(paragraphs[0]!.find('mark').text()).toBe('beta')
    expect(paragraphs[1]!.element.textContent).toBe(' gamma delta')
    expect(paragraphs[1]!.find('mark').element.textContent).toBe(' gamma')
  })

  it('renders heading paragraphs with heading styling and body paragraphs unchanged', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'Alpha heading Second paragraph here.',
      paragraph_starts: [0, 14],
      heading_starts: [0],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, charStart: undefined, charEnd: undefined },
    })
    await flushPromises()
    const paragraphs = wrapper.findAll('p')
    const heading = paragraphs.find((p) => p.attributes('data-heading') === 'true')
    expect(heading).toBeTruthy()
    expect(heading!.text()).toBe('Alpha heading')
    expect(heading!.classes()).toContain('reader-heading')
    const bodyText = paragraphs.find((p) => p.attributes('data-heading') === undefined && p.text().includes('Second paragraph'))
    expect(bodyText).toBeTruthy()
    expect(bodyText!.attributes('data-heading')).toBeUndefined()
    expect(bodyText!.classes()).toContain('leading-relaxed')
  })

  it('renders paragraphs without a highlight when opened without a citation range', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, charStart: undefined, charEnd: undefined },
    })
    await flushPromises()
    const paragraphs = wrapper.findAll('p.leading-relaxed')
    expect(paragraphs).toHaveLength(2)
    expect(paragraphs[0]!.text()).toBe('alpha beta')
    expect(paragraphs[1]!.element.textContent).toBe(' gamma delta')
    expect(wrapper.find('mark').exists()).toBe(false)
  })

  it('marks no text when the page is truncated but no citation range was supplied', async () => {
    stubFetch({
      document_id: 42,
      section: null,
      offset: 0,
      text: 'alpha beta',
      truncated: true,
      deep_link: '',
    })
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, charStart: undefined, charEnd: undefined },
    })
    await flushPromises()
    expect(wrapper.find('mark').exists()).toBe(false)
    expect(wrapper.text()).toContain('This passage was shortened.')
  })

  it('highlights the citation quote rather than the wider locator span', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta epsilon',
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, charStart: 0, charEnd: 30, quote: 'beta gamma' },
    })
    await flushPromises()
    expect(wrapper.get('mark').text()).toBe('beta gamma')
    wrapper.unmount()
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
    const passageEl = wrapper.get('mark').element.parentElement
    expect(passageEl?.childNodes[0]?.textContent).toBe('alpha ')
    expect(passageEl?.childNodes[1]?.nodeName).toBe('MARK')
    expect(passageEl?.childNodes[2]?.textContent).toBe(' gamma')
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
    expect(wrapper.text()).toContain('A. Example')
    expect(wrapper.text()).toContain('Book')
    expect(wrapper.text()).toContain('Public Domain Shelf')
    expect(wrapper.text()).toContain('1912')
    const header = wrapper.get('[data-testid="item-header"]')
    expect(header.text()).toContain('River Notes')
    expect(header.text()).toContain('A. Example')
    const anchor = wrapper.findAll('a').find((item) => item.text() === 'Show Original')
    expect(anchor?.attributes('href')).toBe(content.deep_link)
    expect(Element.prototype.scrollIntoView).toHaveBeenCalledWith({ block: 'center' })
    expect(wrapper.html()).not.toMatch(/<script/i)
    expect(wrapper.find('audio').exists()).toBe(false)
    expect(wrapper.find('video').exists()).toBe(false)
    expect(wrapper.find('iframe').exists()).toBe(false)
  })

  it('requests content only after the document returns', async () => {
    let release: (response: Response) => void = () => { }
    const document = new Promise<Response>((resolve) => {
      release = resolve
    })
    requests.length = 0
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      requests.push({ url: target, headers: new Headers(init?.headers) })
      if (target.includes('/content')) {
        return jsonResponse({
          document_id: 42,
          section: ['Part I', 'Chapter 2'],
          offset: 0,
          text: 'alpha beta gamma',
          truncated: false,
          deep_link: '',
        })
      }
      return document
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(requests.some((request) => request.url.includes('/content'))).toBe(false)
    release(jsonResponse(documentJson))
    await flushPromises()
    expect(requests.some((request) => request.url.includes('/content'))).toBe(true)
    expect(wrapper.get('mark').text()).toBe('beta')
  })

  it('discards a document response from an older load', async () => {
    let releaseFirst: (response: Response) => void = () => { }
    const first = new Promise<Response>((resolve) => {
      releaseFirst = resolve
    })
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const path = new URL(String(url), 'http://local').pathname
      if (path === '/v1/documents/42') {
        return first
      }
      if (path === '/v1/documents/43') {
        return jsonResponse({ ...documentJson, id: 43, title: 'Second Notes' })
      }
      if (path.endsWith('/content')) {
        const id = path.includes('/43/') ? 43 : 42
        return jsonResponse({
          document_id: id,
          section: [],
          offset: 0,
          text: id === 43 ? 'second passage' : 'first passage',
          truncated: true,
          deep_link: '',
        })
      }
      return jsonResponse(documentJson)
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    await wrapper.setProps({ documentId: 43 })
    await flushPromises()
    expect(wrapper.text()).toContain('Second Notes')
    expect(wrapper.get('mark').text()).toBe('second passage')
    releaseFirst(jsonResponse({ ...documentJson, title: 'Stale Notes' }))
    await flushPromises()
    expect(wrapper.text()).toContain('Second Notes')
    expect(wrapper.text()).not.toContain('Stale Notes')
    expect(wrapper.text()).not.toContain('first passage')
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
    const href = wrapper.findAll('a').find((item) => item.text() === 'Show Original')?.attributes('href')
    expect(href).toBe('https://example.com/river')
    expect(href).not.toBe('/read/42')
    expect(wrapper.find('audio').exists()).toBe(false)
    expect(wrapper.find('video').exists()).toBe(false)
    expect(wrapper.find('iframe').exists()).toBe(false)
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
    expect(wrapper.find('audio').exists()).toBe(false)
    expect(wrapper.find('video').exists()).toBe(false)
    expect(wrapper.find('iframe').exists()).toBe(false)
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

  const passage = {
    document_id: 42,
    section: ['Part I', 'Chapter 2'],
    offset: 0,
    text: 'alpha beta gamma',
    truncated: false,
    deep_link: '',
  }

  function mediaDocument(kind: string, mediaUrl: string, id = 42) {
    return { ...documentJson, id, kind, media_url: mediaUrl }
  }

  function stubMedia(docs: Record<number, unknown>) {
    requests.length = 0
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      requests.push({ url: target, headers: new Headers(init?.headers) })
      const path = new URL(target, 'http://local').pathname
      if (path.endsWith('/content')) {
        return jsonResponse(passage)
      }
      const match = /\/v1\/documents\/(\d+)$/.exec(path)
      const id = match ? Number(match[1]) : 0
      return jsonResponse(docs[id] ?? documentJson)
    }))
  }

  function documentGets(id: number) {
    return requests.filter((request) => new URL(request.url, 'http://local').pathname === `/v1/documents/${id}`)
  }

  it('seeks a podcast and plays from here again', async () => {
    stubMedia({
      42: mediaDocument('podcast_episode', 'https://cdn.example.com/ep.mp3'),
      43: mediaDocument('video', 'https://cdn.example.com/other.mp4', 43),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 12000 } })
    await flushPromises()
    const audio = wrapper.get('audio').element as HTMLAudioElement
    expect(audio.currentTime).toBe(0)
    audio.dispatchEvent(new Event('loadedmetadata'))
    expect(audio.currentTime).toBe(12)
    const passageEl = wrapper.get('mark').element.parentElement
    expect(passageEl?.tagName).toBe('P')
    expect(audio.compareDocumentPosition(passageEl!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(wrapper.find('iframe').exists()).toBe(false)
    const play = wrapper.findAll('button').find((button) => button.text() === 'Play from here')
    expect(play).toBeTruthy()
    audio.currentTime = 0
    await play!.trigger('click')
    expect(audio.currentTime).toBe(12)

    await wrapper.setProps({ startMs: 4000 })
    expect(wrapper.get('audio').element).toBe(audio)
    expect(audio.currentTime).toBe(4)
    expect(documentGets(42)).toHaveLength(1)

    await wrapper.setProps({ documentId: 43 })
    await flushPromises()
    expect(wrapper.find('audio').exists()).toBe(false)
  })

  it('remounts a player when the media URL or video id changes', async () => {
    stubMedia({
      42: mediaDocument('podcast_episode', 'https://cdn.example.com/ep.mp3'),
      43: mediaDocument('podcast_episode', 'https://cdn.example.com/other.mp3', 43),
      44: mediaDocument('video', 'https://www.youtube.com/watch?v=abc123', 44),
      45: mediaDocument('video', 'https://www.youtube.com/watch?v=def456', 45),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 12000 } })
    await flushPromises()
    const audio = wrapper.get('audio').element
    await wrapper.setProps({ startMs: 4000 })
    expect(wrapper.get('audio').element).toBe(audio)
    await wrapper.setProps({ documentId: 43 })
    await flushPromises()
    const nextAudio = wrapper.get('audio').element
    expect(nextAudio).not.toBe(audio)
    expect(nextAudio.getAttribute('src')).toBe('https://cdn.example.com/other.mp3')

    await wrapper.setProps({ documentId: 44, startMs: 45000 })
    await flushPromises()
    const frame = wrapper.get('iframe').element
    expect(frame.getAttribute('src')).toContain('abc123')
    await wrapper.setProps({ startMs: 1000 })
    expect(wrapper.get('iframe').element).toBe(frame)
    await wrapper.setProps({ documentId: 45 })
    await flushPromises()
    const nextFrame = wrapper.get('iframe').element
    expect(nextFrame).not.toBe(frame)
    expect(nextFrame.getAttribute('src')).toContain('def456')
  })

  it('embeds a YouTube citation without a remote script', async () => {
    stubMedia({
      42: mediaDocument('video', 'https://www.youtube.com/watch?v=abc123'),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 45000 } })
    await flushPromises()
    const src = wrapper.get('iframe').attributes('src') ?? ''
    expect(src).toContain('https://www.youtube-nocookie.com/embed/abc123')
    expect(src).toContain('enablejsapi=1')
    expect(wrapper.html().toLowerCase()).not.toContain(`${'iframe'}_${'api'}`)
    expect(wrapper.find('video').exists()).toBe(false)
    wrapper.unmount()
  })

  it('plays a direct video file', async () => {
    stubMedia({
      42: mediaDocument('video', 'https://cdn.example.com/clip.mp4'),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 12000 } })
    await flushPromises()
    expect(wrapper.get('video').attributes('src')).toBe('https://cdn.example.com/clip.mp4')
    expect(wrapper.find('iframe').exists()).toBe(false)
  })

  it('opens another video host at the cited second', async () => {
    stubMedia({
      42: mediaDocument('video', 'https://vimeo.com/12345'),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 30000 } })
    await flushPromises()
    const anchor = wrapper.findAll('a').find((link) => link.text() === 'Open video')!
    expect(anchor).toBeTruthy()
    expect(anchor.attributes('target')).toBe('_blank')
    expect(anchor.attributes('rel')).toBe('noopener noreferrer')
    expect(anchor.attributes('href')).toBe('https://vimeo.com/12345#t=30')
    expect(wrapper.find('video').exists()).toBe(false)
    expect(wrapper.find('iframe').exists()).toBe(false)
    expect(wrapper.findAll('button').some((button) => button.text() === 'Play from here')).toBe(false)
    expect(wrapper.findAll('a').some((link) => link.text() === 'Open original')).toBe(false)
  })

  it('links a cross-origin http podcast instead of playing it', async () => {
    stubMedia({
      42: mediaDocument('podcast_episode', 'http://cdn.example.com/ep.mp3'),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 12000 } })
    await flushPromises()
    expect(wrapper.find('audio').exists()).toBe(false)
    const link = wrapper.findAll('a').find((item) => (item.attributes('href') ?? '').startsWith('http://cdn.example.com'))
    expect(link?.attributes('href')).toBe('http://cdn.example.com/ep.mp3#t=12')
  })

  it('renders nothing for a javascript media URL', async () => {
    stubMedia({
      42: {
        ...mediaDocument('podcast_episode', 'javascript:alert(1)'),
        canonical_url: '',
      },
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 12000 } })
    await flushPromises()
    expect(wrapper.find('audio').exists()).toBe(false)
    expect(wrapper.find('a').exists()).toBe(false)
    expect(wrapper.html()).not.toMatch(/javascript:/i)
  })

  it('plays a same-origin http podcast', async () => {
    stubMedia({
      42: mediaDocument('podcast_episode', `${window.location.origin}/ep.mp3`),
    })
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, startMs: 12000 } })
    await flushPromises()
    expect(wrapper.get('audio').attributes('src')).toMatch(/\/ep\.mp3$/)
  })

  it('loads the work from its start, not from just before the highlight', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, charStart: 9000, charEnd: 9010 },
    })
    await flushPromises()
    const contentUrl = requests.map((r) => r.url).find((url) => url.includes('/content'))
    expect(contentUrl).toBeTruthy()
    expect(new URL(contentUrl!, 'http://local').searchParams.get('offset')).toBeNull()
    wrapper.unmount()
  })

  it('centres the cited passage in the reading view', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(Element.prototype.scrollIntoView).toHaveBeenCalledWith({ block: 'center' })
    wrapper.unmount()
  })

  it('puts the favourite beside the type badge, not in the action row', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: { ...spanProps, favourite: true } })
    await flushPromises()

    const titleRow = wrapper.get('[data-header-row="title"]')
    const star = titleRow.find('[data-testid="item-header-favourite"]')
    expect(star.exists()).toBe(true)
    expect(titleRow.find('[data-testid="item-header-kind"]').exists()).toBe(true)
    expect(star.element.parentElement).toBe(
      titleRow.get('[data-testid="item-header-kind"]').element.parentElement,
    )
    expect(wrapper.get('[data-header-row="actions"]').find('[data-testid="item-header-favourite"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('emits favourite when the header star is pressed', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    await wrapper.get('[data-testid="item-header-favourite"]').trigger('click')
    expect(wrapper.emitted('favourite')).toHaveLength(1)
    wrapper.unmount()
  })

  it('offers Show Original with an external-link icon, like the citation popup', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()

    const original = wrapper.get('[data-testid="reader-original"]')
    expect(original.text()).toBe('Show Original')
    expect(original.find('svg').exists()).toBe(true)
    expect(original.attributes('aria-label')).toBe('Open the original page')
    expect(original.classes()).toContain('rounded-full')
    wrapper.unmount()
  })

  it('renders the shared item header once, with no duplicate title or byline', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()

    const header = wrapper.get('[data-testid="item-header"]')
    expect(header.findAll('h2')).toHaveLength(1)
    expect(header.get('h2').text()).toBe('River Notes')
    expect(header.get('[data-header-row="author-date"]').text()).toContain('A. Example')
    expect(header.get('[data-header-row="author-date"]').text()).toContain('January 1, 1912')
    expect(wrapper.findAll('[data-testid="item-header"]')).toHaveLength(1)
    expect(header.classes()).toContain('border-b')
    expect(header.classes()).toContain('shadow-sm')
  })

  it('drops the Contents control and keeps the chapter nav for a book', async () => {
    const withChapters = {
      ...documentJson,
      sections: [
        { ordinal: 0, path: ['Part I', 'Chapter 1'], title: 'Chapter 1' },
        { ordinal: 1, path: ['Part I', 'Chapter 2'], title: 'Chapter 2' },
      ],
    }
    requests.length = 0
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const path = new URL(String(url), 'http://local').pathname
      if (path.endsWith('/content')) {
        return jsonResponse({
          document_id: 42,
          section: ['Part I', 'Chapter 2'],
          offset: 0,
          text: 'second chapter text',
          truncated: false,
          deep_link: '',
        })
      }
      return jsonResponse(withChapters)
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()

    expect(wrapper.text()).not.toContain('Contents')
    expect(wrapper.find('[data-testid="reader-contents"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="reader-chapter-nav"]').exists()).toBe(true)
  })

  it('keeps no chapter nav for an article', async () => {
    const article = { ...documentJson, kind: 'article', sections: undefined }
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      const path = new URL(String(url), 'http://local').pathname
      if (path.endsWith('/content')) {
        return jsonResponse({
          document_id: 42,
          section: ['Part I', 'Chapter 2'],
          offset: 0,
          text: 'article text',
          truncated: false,
          deep_link: '',
        })
      }
      return jsonResponse(article)
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()

    expect(wrapper.find('[data-testid="reader-chapter-nav"]').exists()).toBe(false)
  })

  it('shows the Cited for panel from the claim prop', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, claim: 'The state is the product of society.' },
    })
    await flushPromises()

    const claim = wrapper.get('[data-testid="citation-claim"]')
    expect(claim.text()).toContain('The state is the product of society.')
    expect(claim.classes()).toContain('border')
  })

  it('renders no Cited for panel without a claim', async () => {
    const content = {
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma delta',
      paragraph_starts: [0, 10],
      truncated: false,
    }
    stubFetch(content)
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    expect(wrapper.find('[data-testid="citation-claim"]').exists()).toBe(false)
  })

  it('lists a book contents and jumps to a section', async () => {
    const withContents = {
      ...documentJson,
      sections: [
        { ordinal: 0, path: ['Part I', 'Chapter 1'], title: 'Chapter 1' },
        { ordinal: 1, path: ['Part I', 'Chapter 2'], title: 'Chapter 2' },
      ],
    }
    requests.length = 0
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      const target = String(url)
      requests.push({ url: target, headers: new Headers(init?.headers) })
      const path = new URL(target, 'http://local').pathname
      if (path.endsWith('/content')) {
        const parsed = new URL(target, 'http://local')
        const section = parsed.searchParams.getAll('section')
        return jsonResponse({
          document_id: 42,
          section,
          offset: 0,
          text: section.includes('Chapter 1') ? 'first chapter text' : 'second chapter text',
          truncated: false,
          deep_link: '',
        })
      }
      return jsonResponse(withContents)
    }))
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    const nav = wrapper.get('[data-testid="reader-chapter-nav"]')
    expect(nav.findAll('option').map((option) => option.text())).toEqual([
      'Part I › Chapter 1',
      'Part I › Chapter 2',
    ])
    const select = wrapper.get('[data-testid="reader-chapter-select"]')
    expect(select.classes()).toContain('appearance-none')
    expect(select.classes()).toContain('pr-8')
    expect(wrapper.get('[data-testid="reader-chapter-chevron"]').classes()).toContain('right-3')
    await select.setValue('1')
    await flushPromises()
    expect(wrapper.emitted('navigate')?.[0]).toEqual([['Part I', 'Chapter 2']])
    const contentRequests = requests.filter((r) => r.url.includes('/content'))
    const last = new URL(contentRequests[contentRequests.length - 1]!.url, 'http://local')
    expect(last.searchParams.get('section_ordinal')).toBe('1')
    expect(last.searchParams.getAll('section')).toEqual([])
    expect(wrapper.text()).toContain('second chapter text')
  })

  it('navigates book chapters one at a time with select, position, and arrows', async () => {
    const withChapters = {
      ...documentJson,
      sections: [
        { ordinal: 0, path: ['Part I', 'Chapter 1'], title: 'Chapter 1' },
        { ordinal: 1, path: ['Part I', 'Chapter 2'], title: 'Chapter 2' },
        { ordinal: 2, path: ['Part II', 'Chapter 3'], title: 'Chapter 3' },
      ],
    }
    const requested: string[][] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, _init?: RequestInit) => {
      const target = String(url)
      const path = new URL(target, 'http://local').pathname
      if (path.endsWith('/content')) {
        const parsed = new URL(target, 'http://local')
        const section = parsed.searchParams.getAll('section')
        const ordinal = parsed.searchParams.get('section_ordinal')
        requested.push(section.length ? section : [`#${ordinal}`])
        return jsonResponse({
          document_id: 42,
          section: section.length ? section : ['Part I', 'Chapter 1'],
          offset: 0,
          text: `text for ${section.join(' / ') || parsed.searchParams.get('section_ordinal') || ''}`,
          truncated: false,
          deep_link: '',
        })
      }
      return jsonResponse(withChapters)
    }))
    const wrapper = mount(ReaderPanel, {
      props: { ...spanProps, sectionPath: ['Part I', 'Chapter 1'], charStart: undefined, charEnd: undefined },
    })
    await flushPromises()
    const scroller = wrapper.get('.overflow-y-auto')
    expect(scroller.element).toBeTruthy()
    ;(scroller.element as HTMLElement).scrollTop = 240
    expect(wrapper.get('[data-testid="reader-chapter-position"]').text()).toBe('1 of 3')
    expect(wrapper.get('[data-testid="reader-chapter-prev"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="reader-chapter-select"]').element.value).toBe('0')

    await wrapper.get('[data-testid="reader-chapter-next"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="reader-chapter-position"]').text()).toBe('2 of 3')
    expect(requested.at(-1)).toEqual(['#1'])
    expect((scroller.element as HTMLElement).scrollTop).toBe(0)

    await wrapper.get('[data-testid="reader-chapter-prev"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="reader-chapter-position"]').text()).toBe('1 of 3')

    ;(scroller.element as HTMLElement).scrollTop = 180
    const select = wrapper.get('[data-testid="reader-chapter-select"]')
    await select.setValue('2')
    await flushPromises()
    expect(wrapper.get('[data-testid="reader-chapter-position"]').text()).toBe('3 of 3')
    expect(requested.at(-1)).toEqual(['#2'])
    expect((scroller.element as HTMLElement).scrollTop).toBe(0)
    expect(wrapper.get('[data-testid="reader-chapter-next"]').attributes('disabled')).toBeDefined()
  })

  it('shows a nested path as a part and a chapter', async () => {
    stubFetch({
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'alpha beta gamma',
      truncated: false,
      deep_link: '',
    })
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    const header = wrapper.get('[data-testid="item-header"]')
    expect(header.text()).not.toContain('Part I')
    expect(header.text()).not.toContain('Chapter 2')
    expect(wrapper.find('[data-testid="reader-chapter-nav"]').exists()).toBe(false)
  })

  it('wraps passage text inside the panel and never opens a horizontal scroll', async () => {
    stubFetch({
      document_id: 42,
      section: ['Part I', 'Chapter 2'],
      offset: 0,
      text: 'campaign to seize territory and secure\naccess to the land',
      truncated: false,
    })
    const wrapper = mount(ReaderPanel, { props: spanProps })
    await flushPromises()
    const root = wrapper.get('[data-testid="reader-panel"]')
    expect(root.classes()).toContain('min-w-0')
    expect(root.classes()).toContain('max-w-full')
    const body = wrapper.get('[data-testid="reader-body"]')
    expect(body.classes()).toContain('min-w-0')
    expect(body.classes()).toContain('max-w-full')
    expect(body.classes()).toContain('overflow-x-hidden')
    expect(body.classes()).toContain('overflow-y-auto')
    const passage = wrapper.get('[data-testid="reader-passage"]')
    expect(passage.classes()).toContain('min-w-0')
    expect(passage.classes()).toContain('max-w-full')
    expect(passage.classes()).toContain('break-words')
    expect(passage.classes()).toContain('whitespace-pre-wrap')
    wrapper.unmount()
  })
})
