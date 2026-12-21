// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchScopePanel from './ResearchScopePanel.vue'

const methods = [
  { name: 'literature-review', description: 'Survey the range of positions.', works_mode: 'add' as const },
  {
    name: 'compare-sources',
    description: 'Set sources beside each other.',
    works_mode: 'filter' as const,
    requirement: 'At least 2 works',
  },
  { name: 'build-a-timeline', description: 'Order by period.', needs_range: true },
  { name: 'simple-retrieval', description: 'Answer directly from the corpus.' },
]

const kinds = [
  { kind: 'article', count: 12 },
  { kind: 'book', count: 4 },
  { kind: 'other', count: 2 },
]

class ResizeObserverStub {
  observe() { }
  unobserve() { }
  disconnect() { }
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  document.body.innerHTML = ''
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

function mountPanel(overrides: Record<string, unknown> = {}) {
  return mount(ResearchScopePanel, {
    attachTo: document.body,
    props: {
      methods,
      kinds,
      method: 'literature-review',
      selectedKinds: ['article', 'book'],
      newsMode: 'all',
      works: [],
      ...overrides,
    },
  })
}

/** body is the portalled panel, which a wrapper query cannot reach. */
function body(testid: string): HTMLElement | null {
  return document.querySelector(`[data-testid="${testid}"]`)
}

async function openPanel(wrapper: ReturnType<typeof mountPanel>) {
  await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
  await flushPromises()
}

/** chooseMethod picks a method from the segmented control the panel shows in place of a
 * dropdown. */
async function chooseMethod(method: string) {
  ;(body(`method-choice-${method}`) as HTMLElement).click()
  await flushPromises()
}

describe('ResearchScopePanel', () => {
  it('starts collapsed and names itself without covering the page', () => {
    const wrapper = mountPanel()
    expect(wrapper.get('[data-testid="scope-panel-toggle"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.text()).toContain('Research setup')
    expect(body('scope-panel-float')).toBeNull()
    expect(body('scope-panel-overlay')).toBeNull()
    wrapper.unmount()
  })

  it('leaves the composer under the blur, so only the app chrome stays crisp', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const strip = wrapper.get('[data-testid="scope-panel-strip"]')
    expect(strip.classes()).not.toContain('z-40')
    const overlay = body('scope-panel-overlay') as HTMLElement
    expect(overlay.className).toContain('z-30')
    wrapper.unmount()
  })

  it('opens a floating body over the page, with a blurred overlay behind it', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    expect(wrapper.get('[data-testid="scope-panel-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(body('scope-panel-float')).not.toBeNull()
    expect(body('scope-panel-overlay')).not.toBeNull()
    expect(wrapper.element.contains(body('scope-panel-float'))).toBe(true)
    wrapper.unmount()
  })

  it('keeps the strip attached to the composer with square bottom corners', () => {
    const wrapper = mountPanel()
    const classes = wrapper.get('[data-testid="scope-panel-strip"]').classes()
    expect(classes).toContain('rounded-t-lg')
    expect(classes).toContain('border-b')
    expect(classes).not.toContain('rounded-b-lg')
    wrapper.unmount()
  })

  it('makes the whole strip one control, with the hover on the band itself', () => {
    const wrapper = mountPanel()
    const strip = wrapper.get('[data-testid="scope-panel-strip"]')
    expect(strip.classes()).toContain('hover:bg-muted')
    const toggle = wrapper.get('[data-testid="scope-panel-toggle"]')
    expect(toggle.classes()).toContain('absolute')
    expect(toggle.classes()).toContain('inset-0')
    const inertLabel = strip.get('.pointer-events-none')
    expect(inertLabel.classes()).toContain('pointer-events-none')
    wrapper.unmount()
  })

  it('offers the method picker inside, and the kind pills from the corpus, excluding other', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    expect(body('method-picker')).not.toBeNull()
    const pills = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
    expect(pills.map((pill) => pill.textContent?.trim())).toEqual(['Articles', 'Books'])
    wrapper.unmount()
  })

  it('labels kinds as media types and says what deselecting one does', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const text = body('scope-kinds')?.textContent ?? ''
    expect(text).toContain('Media Types')
    expect(text).toContain('What media types to include in the research')
    expect(text).toContain('Deselected media types will be excluded')
    wrapper.unmount()
  })

  it('names the current media-type selection as the pills change', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    expect(body('scope-kinds-status')?.textContent?.trim()).toBe('All media types')

    const books = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    books.click()
    await flushPromises()
    expect(body('scope-kinds-status')?.textContent?.trim()).toBe('Articles only')

    expect(wrapper.emitted('save')).toBeUndefined()
    wrapper.unmount()
  })

  it('shows the media-type selection read-only in a thread', async () => {
    const wrapper = mountPanel({ mode: 'thread', selectedKinds: ['book'] })
    await openPanel(wrapper)
    expect(body('scope-kinds-status')?.textContent?.trim()).toBe('Books only')
    wrapper.unmount()
  })

  it('fills a selected pill and leaves the rest on a dark surface with a border', async () => {
    const wrapper = mountPanel({ selectedKinds: ['article'] })
    await openPanel(wrapper)
    const pills = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]')) as HTMLElement[]
    const selected = pills.find((pill) => pill.getAttribute('aria-pressed') === 'true')
    const unselected = pills.find((pill) => pill.getAttribute('aria-pressed') === 'false')
    expect(selected?.className).toContain('bg-orange-100')
    expect(unselected?.className).toContain('bg-muted')
    expect(unselected?.className).toContain('border')
    wrapper.unmount()
  })

  it('stages a pill change in the draft, not in the saved answer', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const book = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    book.click()
    await flushPromises()
    expect(wrapper.emitted('save')).toBeUndefined()
    expect(body('scope-dirty')).not.toBeNull()
    wrapper.unmount()
  })

  it('hands the whole answer to Save and closes', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const book = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    book.click()
    await flushPromises()
    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('save')?.[0]).toEqual([
      {
        method: 'literature-review',
        selectedKinds: ['article'],
        newsMode: 'all',
        works: [],
        workKinds: {},
        focusOnly: false,
      },
    ])
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([false])
    wrapper.unmount()
  })

  it('will not save until something changed', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    expect((body('scope-save') as HTMLElement).hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('asks before discarding a draft', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const book = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    book.click()
    await flushPromises()
    ;(body('scope-discard') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([true])
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog?.textContent).toContain('Discard your research setup?')
    wrapper.unmount()
  })

  it('discards back to the saved answer once the reader confirms', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const book = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    book.click()
    await flushPromises()
    ;(body('scope-discard') as HTMLElement).click()
    await flushPromises()
    ;(body('scope-discard-confirm') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([false])
    expect(wrapper.emitted('save')).toBeUndefined()
    await openPanel(wrapper)
    const books = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books')
    expect(books?.getAttribute('aria-pressed')).toBe('true')
    wrapper.unmount()
  })

  it('closes without a question when nothing was staged', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    ;(body('scope-discard') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([false])
    wrapper.unmount()
  })

  it('blocks a question with every kind off', async () => {
    const wrapper = mountPanel({ selectedKinds: [] })
    await openPanel(wrapper)
    expect(body('scope-panel-blocked')?.textContent).toContain('at least one type of work')
    wrapper.unmount()
  })

  it('shows the requirement and blocks a comparison with one work', async () => {
    const wrapper = mountPanel({ method: 'compare-sources', works: ['A Study of Uneven Growth'] })
    await openPanel(wrapper)
    expect(body('method-requirement')?.textContent).toContain('At least 2 works')
    expect(body('scope-panel-blocked')?.textContent).toContain('two works')
    wrapper.unmount()
  })

  it('stops blocking once a second work is chosen', async () => {
    const wrapper = mountPanel({
      method: 'compare-sources',
      works: ['A Study of Uneven Growth', 'Economic Development'],
    })
    await openPanel(wrapper)
    expect(body('scope-panel-blocked')).toBeNull()
    wrapper.unmount()
  })

  it('summarises the departures from the default when collapsed, with the method as a badge', () => {
    const wrapper = mountPanel({ method: 'compare-sources', newsMode: 'exclude' })
    const summary = wrapper.get('[data-testid="scope-panel-summary"]').text()
    expect(summary).toContain('News excluded')
    expect(summary).not.toContain('Compare Sources')
    const strip = wrapper.get('[data-testid="scope-panel-strip"]')
    const badge = strip.get('[data-testid="scope-panel-method-label"]')
    expect(badge.text()).toBe('Compare Sources')
    wrapper.unmount()
  })

  it('wears the drafted method in the badge, and neither method in the summary', async () => {
    const wrapper = mountPanel({ method: 'literature-review', works: ['A Book Of Essays'] })
    expect(wrapper.get('[data-testid="scope-panel-method-label"]').text()).toBe('Literature Review')

    await openPanel(wrapper)
    await chooseMethod('compare-sources')
    await wrapper.get('[data-testid="scope-panel-toggle"]').trigger('click')
    await flushPromises()

    const strip = wrapper.get('[data-testid="scope-panel-strip"]')
    expect(strip.get('[data-testid="scope-panel-method-label"]').text()).toBe('Compare Sources')
    const summary = strip.get('[data-testid="scope-panel-summary"]').text()
    expect(summary).toContain('1 work')
    expect(summary).not.toContain('Compare Sources')
    expect(summary).not.toContain('Literature Review')
    wrapper.unmount()
  })

  it('offers the middle news answer the old switch could not express', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const options = Array.from((body('scope-news-select') as HTMLSelectElement).options)
    expect(options.map((o) => o.textContent?.trim())).toEqual([
      'All',
      'News only',
      'Exclude News',
    ])
    wrapper.unmount()
  })

  it('says what the chosen news answer does, in a sentence that follows it', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const select = body('scope-news-select') as HTMLSelectElement
    expect(body('scope-news-hint')?.textContent).toContain('Every outlet the library holds')

    select.value = 'only'
    select.dispatchEvent(new Event('change'))
    await flushPromises()
    expect(body('scope-news-hint')?.textContent).toContain('Reads only the outlets marked as journalism')

    select.value = 'exclude'
    select.dispatchEvent(new Event('change'))
    await flushPromises()
    expect(body('scope-news-hint')?.textContent).toContain('Drops every outlet marked as journalism')
    wrapper.unmount()
  })

  it('sends news only as the mode, so the middle answer reaches the server', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const select = body('scope-news-select') as HTMLSelectElement
    select.value = 'only'
    select.dispatchEvent(new Event('change'))
    await flushPromises()
    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()

    const emitted = wrapper.emitted('save') as [[{ newsMode: string }]]
    expect(emitted[0][0].newsMode).toBe('only')
    wrapper.unmount()
  })

  it('disables the news choice when the corpus has no journalism and resets it to all', async () => {
    const wrapper = mountPanel({ method: 'literature-review', journalismCount: 0, newsMode: 'only' })
    await openPanel(wrapper)
    const select = body('scope-news-select') as HTMLSelectElement
    expect(select.disabled).toBe(true)
    expect(body('scope-news-hint')?.textContent).toContain('No documents in this library are marked as journalism')
    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()
    const emitted = wrapper.emitted('save') as [[{ newsMode: string }]]
    expect(emitted[0][0].newsMode).toBe('all')
    wrapper.unmount()
  })

  it('keeps the news choice available when the corpus has journalism', async () => {
    const wrapper = mountPanel({ method: 'literature-review', journalismCount: 3, newsMode: 'all' })
    await openPanel(wrapper)
    const select = body('scope-news-select') as HTMLSelectElement
    expect(select.disabled).toBe(false)
    wrapper.unmount()
  })

  it('disables the news choice when every selected kind is a book, and leaves it out', async () => {
    const wrapper = mountPanel({ method: 'literature-review', selectedKinds: ['book'] })
    await openPanel(wrapper)
    const select = body('scope-news-select') as HTMLSelectElement
    expect(select.disabled).toBe(true)
    expect(body('scope-news-hint')?.textContent).toContain('a book cannot be news')

    const articles = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Articles') as HTMLElement
    articles.click()
    await flushPromises()
    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()

    const emitted = wrapper.emitted('save') as [[{ newsMode: string; selectedKinds: string[] }]]
    expect(emitted[0][0].selectedKinds).toEqual(['book', 'article'])
    expect(emitted[0][0].newsMode).toBe('all')
    wrapper.unmount()
  })

  it('keeps method, types and news for simple-retrieval and hides sources and the date range', async () => {
    const wrapper = mountPanel({ method: 'simple-retrieval' })
    await openPanel(wrapper)
    expect(body('method-picker')).not.toBeNull()
    expect(body('scope-kinds')).not.toBeNull()
    expect(body('scope-news')).not.toBeNull()
    expect(body('scope-works')).toBeNull()
    expect(body('scope-range')).toBeNull()
    const order = Array.from(
      (body('scope-panel-float') as HTMLElement).querySelectorAll(
        '[data-testid="method-picker"], [data-testid="scope-kinds"], [data-testid="scope-news"], [data-testid="scope-works"], [data-testid="scope-range"]',
      ),
    ).map((el) => el.getAttribute('data-testid'))
    expect(order).toEqual(['method-picker', 'scope-kinds', 'scope-news'])
    wrapper.unmount()
  })

  it('wears the works control the method declares, and no other', async () => {
    const compare = mountPanel({ method: 'compare-sources' })
    await openPanel(compare)
    expect(body('scope-works')?.textContent).toContain('Works to compare')
    compare.unmount()

    const survey = mountPanel({ method: 'literature-review' })
    await openPanel(survey)
    expect(body('scope-works')?.textContent).toContain('Include specific sources')
    survey.unmount()

    const timeline = mountPanel({ method: 'build-a-timeline' })
    await openPanel(timeline)
    expect(body('scope-works')).toBeNull()
    timeline.unmount()
  })

  it('places the comparison works directly under the method, and a survey last', async () => {
    const order = () => Array.from((body('scope-panel-float') as HTMLElement).querySelectorAll('[data-testid="method-picker"], [data-testid="scope-works"], [data-testid="scope-kinds"]'))
      .map((el) => el.getAttribute('data-testid'))

    const compare = mountPanel({ method: 'compare-sources' })
    await openPanel(compare)
    expect(order()).toEqual(['method-picker', 'scope-works', 'scope-kinds'])
    compare.unmount()

    const survey = mountPanel({ method: 'literature-review' })
    await openPanel(survey)
    expect(order()).toEqual(['method-picker', 'scope-kinds', 'scope-works'])
    survey.unmount()
  })

  it('follows the method being chosen, not the one last saved', async () => {
    const order = () => Array.from((body('scope-panel-float') as HTMLElement).querySelectorAll('[data-testid="method-picker"], [data-testid="scope-works"], [data-testid="scope-kinds"], [data-testid="scope-range"]'))
      .map((el) => el.getAttribute('data-testid'))

    const wrapper = mountPanel({ method: 'literature-review' })
    await openPanel(wrapper)
    expect(order()).toEqual(['method-picker', 'scope-kinds', 'scope-works'])

    await chooseMethod('compare-sources')
    expect(order()).toEqual(['method-picker', 'scope-works', 'scope-kinds'])
    wrapper.unmount()
  })

  it('puts a timeline period directly under the method', async () => {
    const order = () => Array.from((body('scope-panel-float') as HTMLElement).querySelectorAll('[data-testid="method-picker"], [data-testid="scope-range"], [data-testid="scope-kinds"]'))
      .map((el) => el.getAttribute('data-testid'))

    const wrapper = mountPanel({ method: 'build-a-timeline' })
    await openPanel(wrapper)
    expect(order()).toEqual(['method-picker', 'scope-range', 'scope-kinds'])
    wrapper.unmount()
  })

  it('marks the method requirement on its required input, and edges it while unmet', async () => {
    const wrapper = mountPanel({ method: 'compare-sources' })
    await openPanel(wrapper)
    const card = body('scope-required')!
    expect(card).not.toBeNull()
    expect(card.className).toContain('bg-muted')
    expect(card.querySelector('[data-testid="scope-required-caption"]')?.textContent).toContain('At least 2 works')
    expect(card.className).toContain('border-l-destructive')
    wrapper.unmount()
  })

  it('offers a way to add a work, so a comparison can be satisfied', async () => {
    const wrapper = mountPanel({ method: 'compare-sources' })
    await openPanel(wrapper)
    expect(body('scope-panel-blocked')?.textContent).toContain('two works')

    ;(body('scope-choose-works') as HTMLElement).click()
    await flushPromises()
    expect(body('works-dialog')).not.toBeNull()

    const search = body('works-dialog-search') as HTMLInputElement
    search.value = 'Uneven'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(body('works-dialog-search-button') as HTMLElement).click()
    await vi.waitFor(() => {
      expect(wrapper.emitted('searchSources')?.[0]).toEqual(['Uneven', ['article', 'book'], 1])
    })

    await wrapper.setProps({ sourceResults: [{ id: 781, title: 'A Study of Uneven Growth' }] })
    await flushPromises()
    ;(body('works-dialog-result') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('save')).toBeUndefined()
    expect(body('scope-works-chosen')?.textContent).toContain('A Study of Uneven Growth')
    wrapper.unmount()
  })

  it('warns that a chosen book goes when Books is deselected', async () => {
    const wrapper = mountPanel({ method: 'literature-review' })
    await openPanel(wrapper)
    ;(body('scope-choose-works') as HTMLElement).click()
    await flushPromises()
    await wrapper.setProps({ sourceResults: [{ id: 9, title: 'A Book Of Essays', kind: 'book' }] })
    await flushPromises()
    const search = body('works-dialog-search') as HTMLInputElement
    search.value = 'essays'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(body('works-dialog-search-button') as HTMLElement).click()
    await vi.waitFor(() => expect(wrapper.emitted('searchSources')).toBeTruthy())
    ;(body('works-dialog-result') as HTMLElement).click()
    await flushPromises()
    ;(body('works-dialog-done') as HTMLElement).click()
    await flushPromises()

    const books = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    books.click()
    await flushPromises()

    const warning = body('scope-drop-warning')
    expect(warning).not.toBeNull()
    expect(warning?.textContent).toContain('1 chosen work will be removed')
    expect(warning?.textContent).toContain('Books are deselected')
    expect(warning?.className).toContain('text-amber-700')
    expect(body('scope-dirty')).toBeNull()
    wrapper.unmount()
  })

  it('warns about the media type on the other side too, so articles get the same sentence', async () => {
    const wrapper = mountPanel({ method: 'literature-review' })
    await openPanel(wrapper)
    ;(body('scope-choose-works') as HTMLElement).click()
    await flushPromises()
    await wrapper.setProps({ sourceResults: [{ id: 11, title: 'A News Piece', kind: 'article' }] })
    await flushPromises()
    const search = body('works-dialog-search') as HTMLInputElement
    search.value = 'piece'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(body('works-dialog-search-button') as HTMLElement).click()
    await vi.waitFor(() => expect(wrapper.emitted('searchSources')).toBeTruthy())
    ;(body('works-dialog-result') as HTMLElement).click()
    await flushPromises()
    ;(body('works-dialog-done') as HTMLElement).click()
    await flushPromises()

    const articles = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Articles') as HTMLElement
    articles.click()
    await flushPromises()

    expect(body('scope-drop-warning')?.textContent).toContain('Articles are deselected')
    wrapper.unmount()
  })

  it('drops the work a deselected media type cannot search when saving', async () => {
    const wrapper = mountPanel({
      method: 'literature-review',
      works: ['A Book Of Essays'],
      workKinds: { 'A Book Of Essays': 'book' },
    })
    await openPanel(wrapper)
    const books = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    books.click()
    await flushPromises()
    expect(body('scope-drop-warning')).not.toBeNull()

    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()
    const emitted = wrapper.emitted('save') as [[{ works: string[] }]]
    expect(emitted[0][0].works).toEqual([])
    wrapper.unmount()
  })

  it('says nothing about removal while every chosen work keeps its media type', async () => {
    const wrapper = mountPanel({
      method: 'literature-review',
      works: ['A Book Of Essays'],
      workKinds: { 'A Book Of Essays': 'book' },
    })
    await openPanel(wrapper)
    expect(body('scope-drop-warning')).toBeNull()
    wrapper.unmount()
  })

  it('offers the include-only choice once a survey has works to confine', async () => {
    const wrapper = mountPanel({ method: 'literature-review', works: ['A Book Of Essays'] })
    await openPanel(wrapper)
    const toggle = body('scope-focus-only') as HTMLElement
    expect(toggle.getAttribute('role')).toBe('switch')
    expect(toggle.getAttribute('aria-checked')).toBe('false')
    expect(body('scope-focus-only-label')?.textContent).toContain('Include these works')
    expect(body('scope-focus-only-hint')?.textContent).toContain('Searches the whole library')

    toggle.click()
    await flushPromises()
    expect(body('scope-focus-only-label')?.textContent).toContain('Only include these works')
    expect(body('scope-focus-only-hint')?.textContent).toContain('these works and nothing else')
    wrapper.unmount()
  })

  it('sends the include-only answer with everything else Save carries', async () => {
    const wrapper = mountPanel({ method: 'literature-review', works: ['A Book Of Essays'] })
    await openPanel(wrapper)
    ;(body('scope-focus-only') as HTMLElement).click()
    await flushPromises()
    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()

    const emitted = wrapper.emitted('save') as [[{ focusOnly: boolean; works: string[] }]]
    expect(emitted[0][0].focusOnly).toBe(true)
    expect(emitted[0][0].works).toEqual(['A Book Of Essays'])
    wrapper.unmount()
  })

  it('has no switch under a comparison, whose works already are the shelf', async () => {
    const wrapper = mountPanel({ method: 'compare-sources', works: ['A Study of Uneven Growth', 'Economic Development'] })
    await openPanel(wrapper)
    expect(body('scope-focus-only')).toBeNull()
    wrapper.unmount()
  })

  it('says "only" on the collapsed strip when the works are the whole shelf', () => {
    const wrapper = mountPanel({ method: 'literature-review', works: ['A Book Of Essays'], focusOnly: true })
    expect(wrapper.get('[data-testid="scope-panel-summary"]').text()).toContain('1 work only')
    wrapper.unmount()
  })

  it('keeps a chosen work out of the results rather than offering it twice', async () => {
    const wrapper = mountPanel({
      method: 'compare-sources',
      works: ['A Study of Uneven Growth'],
      sourceResults: [{ id: 781, title: 'A Study of Uneven Growth' }],
    })
    await openPanel(wrapper)
    ;(body('scope-choose-works') as HTMLElement).click()
    await flushPromises()
    const search = body('works-dialog-search') as HTMLInputElement
    search.value = 'Uneven'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(body('works-dialog-search-button') as HTMLElement).click()
    await vi.waitFor(() => expect(wrapper.emitted('searchSources')).toBeTruthy())
    expect(body('works-dialog-result')).toBeNull()
    wrapper.unmount()
  })

  it('explains itself from a help control on the strip', () => {
    const wrapper = mountPanel()
    const help = wrapper.get('[aria-label="About research setup"]')
    expect(help.element.tagName).toBe('BUTTON')
    wrapper.unmount()
  })

  it('reads a thread job as a locked summary and only lets the method change', async () => {
    const wrapper = mountPanel({
      mode: 'thread',
      method: 'compare-sources',
      selectedKinds: ['book'],
      threadScope: { kinds: ['book'], include_journalism: false },
    })
    const strip = wrapper.get('[data-testid="scope-panel-strip"]')
    expect(strip.get('[data-testid="scope-panel-method-label"]').text()).toBe('Compare Sources')
    const summary = wrapper.get('[data-testid="scope-panel-summary"]').text()
    expect(summary).not.toContain('Compare Sources')
    expect(summary).toContain('Books only')
    expect(summary).toContain('News excluded')

    await openPanel(wrapper)
    const pills = Array.from(document.querySelectorAll('[data-testid="scope-kind-pill"]')) as HTMLElement[]
    expect(pills.every((pill) => pill.hasAttribute('disabled'))).toBe(true)
    expect(body('scope-save')).toBeNull()
    expect(body('scope-discard')).toBeNull()
    expect(body('method-picker')).not.toBeNull()
    wrapper.unmount()
  })

  it('closes from a control in the panel\'s own top corner', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    ;(body('scope-panel-close') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('update:open')?.at(-1)).toEqual([false])
    wrapper.unmount()
  })

  it('centres itself in the space below the header, not on the strip it hangs from', async () => {
    const stripRect = new DOMRect(200, 700, 720, 40)
    const stub = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(stripRect)
    const wrapper = mountPanel()
    await openPanel(wrapper)
    const float = body('scope-panel-float') as HTMLElement

    const width = parseFloat(float.style.width)
    expect(width).toBeCloseTo(720 * 1.15, 0)
    expect(parseFloat(float.style.left)).toBeCloseTo((window.innerWidth - width) / 2, 0)
    const height = parseFloat(float.style.height)
    expect(
      parseFloat(float.style.top),
      'this DOM has no app header, so the panel centres on the whole window',
    ).toBeCloseTo((window.innerHeight - height) / 2, 0)
    stub.mockRestore()
    wrapper.unmount()
  })

  it('holds one height whichever method is chosen', async () => {
    const stub = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect')
      .mockReturnValue(new DOMRect(200, 600, 720, 40))
    const heights = () => (body('scope-panel-float') as HTMLElement).style.height

    const wrapper = mountPanel({ method: 'literature-review' })
    await openPanel(wrapper)
    const survey = heights()
    expect(survey).not.toBe('')

    for (const method of ['compare-sources', 'build-a-timeline']) {
      await wrapper.setProps({ method })
      await flushPromises()
      expect(heights(), `${method} must not resize the panel`).toBe(survey)
    }
    stub.mockRestore()
    wrapper.unmount()
  })
})

describe('ResearchScopePanel range', () => {
  it('draws no date control under a method that declares no stated range', async () => {
    const wrapper = mountPanel()
    await openPanel(wrapper)
    expect(body('scope-range')).toBeNull()
    wrapper.unmount()
  })

  it('saves All time for a timeline only once something else changed', async () => {
    const wrapper = mountPanel({ method: 'build-a-timeline' })
    await openPanel(wrapper)
    expect(body('scope-range')).not.toBeNull()
    expect(body('scope-all-time')?.getAttribute('aria-checked')).toBe('true')
    expect(body('scope-range-from')).toBeNull()

    const select = body('scope-news-select') as HTMLSelectElement
    select.value = 'only'
    select.dispatchEvent(new Event('change'))
    await flushPromises()
    ;(body('scope-save') as HTMLElement).click()
    await flushPromises()

    const saved = wrapper.emitted('save')?.[0]?.[0] as Record<string, unknown>
    expect(saved.allTime).toBe(true)
    expect(saved.publishedAfter).toBeUndefined()
    wrapper.unmount()
  })

  it('blocks the save with a sentence when a period has no dates yet', async () => {
    const wrapper = mountPanel({ method: 'build-a-timeline' })
    await openPanel(wrapper)
    ;(body('scope-all-time') as HTMLElement).click()
    await flushPromises()

    expect(body('scope-range-from')).not.toBeNull()
    expect(body('scope-panel-blocked')?.textContent).toContain('first year')
    expect((body('scope-save') as HTMLElement).hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('names the chosen period on the collapsed strip and sends its bounds', async () => {
    const wrapper = mountPanel({
      method: 'build-a-timeline',
      allTime: false,
      publishedAfter: '2010-03-01T00:00:00Z',
      publishedBefore: '2020-06-30T23:59:59.999Z',
    })
    expect(wrapper.get('[data-testid="scope-panel-summary"]').text()).toContain('2010–2020')

    await openPanel(wrapper)
    expect(body('scope-all-time')?.getAttribute('aria-checked')).toBe('false')
    expect(body('scope-range-from')?.textContent).toContain('1 March 2010')
    expect(body('scope-range-to')?.textContent).toContain('30 June 2020')
    wrapper.unmount()
  })
})
