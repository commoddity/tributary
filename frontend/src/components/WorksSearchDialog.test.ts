// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import WorksSearchDialog from './WorksSearchDialog.vue'

const kinds = [
  { kind: 'article', count: 12 },
  { kind: 'book', count: 4 },
  { kind: 'other', count: 2 },
]

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
})

async function mountDialog(overrides: Record<string, unknown> = {}) {
  const wrapper = mount(WorksSearchDialog, {
    attachTo: document.body,
    props: {
      open: true,
      kinds,
      selectedKinds: ['article', 'book'],
      works: [],
      ...overrides,
    },
  })
  // The dialog renders through a portal, which mounts one tick later.
  await flushPromises()
  return wrapper
}

function body(testid: string): HTMLElement | null {
  return document.querySelector(`[data-testid="${testid}"]`)
}

async function type(text: string) {
  const input = body('works-dialog-search') as HTMLInputElement
  input.value = text
  input.dispatchEvent(new Event('input'))
  await flushPromises()
}

/** search types a query and presses the Search button, which is the only thing that asks. */
async function search(text: string) {
  await type(text)
  ;(body('works-dialog-search-button') as HTMLElement).click()
  await flushPromises()
}

describe('WorksSearchDialog', () => {
  it('names the works control by the label the caller gives it', async () => {
    const compare = await mountDialog({ required: true })
    expect(body('works-dialog')?.textContent).toContain('Works to compare')
    compare.unmount()

    const survey = await mountDialog({ required: false, label: 'Include specific sources' })
    expect(body('works-dialog')?.textContent).toContain('Include specific sources')
    survey.unmount()
  })

  it('hides the media-type filter where the scope is already fixed', async () => {
    const plan = await mountDialog({ required: false, label: 'Focus works', filterable: false })
    expect(body('works-dialog-kinds')).toBeNull()
    expect(body('works-dialog-no-kinds')).toBeNull()
    plan.unmount()

    const setup = await mountDialog({})
    expect(body('works-dialog-kinds')).not.toBeNull()
    setup.unmount()
  })

  it('says what the two modes do with the works', async () => {
    const compare = await mountDialog({ required: true })
    expect(body('works-dialog')?.textContent).toContain('The comparison reads these and nothing else')
    compare.unmount()

    const survey = await mountDialog()
    expect(body('works-dialog')?.textContent).toContain('must be included in the research')
    survey.unmount()
  })

  it('asks only when the reader presses Search, not on every keystroke', async () => {
    const wrapper = await mountDialog()
    await type('growth')
    expect(wrapper.emitted('search')).toBeUndefined()

    ;(body('works-dialog-search-button') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('search')).toHaveLength(1)
    expect(wrapper.emitted('search')?.[0]).toEqual(['growth', 1])
    wrapper.unmount()
  })

  it('will not search an empty query', async () => {
    const wrapper = await mountDialog()
    expect((body('works-dialog-search-button') as HTMLElement).hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('searches on Enter as well as the button, so a typed question submits', async () => {
    const wrapper = await mountDialog()
    await type('growth')
    const input = body('works-dialog-search') as HTMLInputElement
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('search')?.[0]).toEqual(['growth', 1])
    wrapper.unmount()
  })

  it('names the author, publication, year and kind so two titles can be told apart', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{
        id: 7,
        title: 'Economic Development',
        authors: ['A. Writer'],
        source_name: 'Monthly Review',
        year: 2022,
        kind: 'article',
      }],
    })
    await search('development')
    const result = body('works-dialog-result')
    expect(result?.textContent).toContain('A. Writer')
    expect(result?.textContent).toContain('Monthly Review')
    expect(result?.textContent).toContain('2022')
    expect(result?.textContent).toContain('Articles')
    wrapper.unmount()
  })

  it('adds a work when a result is picked', async () => {
    const wrapper = await mountDialog({ sourceResults: [{ id: 7, title: 'Economic Development', kind: 'book' }] })
    await search('development')
    ;(body('works-dialog-result') as HTMLElement).click()
    expect(wrapper.emitted('add-work')?.[0]).toEqual([
      { id: 7, title: 'Economic Development', kind: 'book' },
    ])
    wrapper.unmount()
  })

  it('shows the chosen works as removable chips', async () => {
    const wrapper = await mountDialog({ works: ['Economic Development'] })
    expect(body('works-dialog-chosen')?.textContent).toContain('Economic Development')
    const remove = body('works-dialog-chosen')?.querySelector('button') as HTMLElement
    remove.click()
    expect(wrapper.emitted('remove-work')?.[0]).toEqual(['Economic Development'])
    wrapper.unmount()
  })

  it('mirrors the media types the setup holds, and changes them through it', async () => {
    const wrapper = await mountDialog({ selectedKinds: ['article'] })
    const pills = Array.from(document.querySelectorAll('[data-testid="works-dialog-kind-pill"]'))
    const article = pills.find((pill) => pill.textContent?.trim() === 'Articles')
    const book = pills.find((pill) => pill.textContent?.trim() === 'Books')
    expect(article?.getAttribute('aria-pressed')).toBe('true')
    expect(book?.getAttribute('aria-pressed')).toBe('false')

    ;(book as HTMLElement).click()
    expect(wrapper.emitted('update:selectedKinds')?.[0]).toEqual([['article', 'book']])
    wrapper.unmount()
  })

  it('says the list is stale when the filter changes under results it already shows', async () => {
    const wrapper = await mountDialog({ sourceResults: [{ id: 7, title: 'A Book' }] })
    await search('book')
    expect(body('works-dialog-stale-kinds')).toBeNull()
    const before = (wrapper.emitted('search') ?? []).length

    const books = Array.from(document.querySelectorAll('[data-testid="works-dialog-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    books.click()
    await wrapper.setProps({ selectedKinds: ['article'] })
    await flushPromises()
    expect(body('works-dialog-stale-kinds')?.textContent).toContain('press Search again')
    expect((wrapper.emitted('search') ?? []).length).toBe(before)
    wrapper.unmount()
  })

  it('will not search with every media type off, and says why', async () => {
    const wrapper = await mountDialog({ selectedKinds: [] })
    expect(body('works-dialog-no-kinds')?.textContent).toContain('Turn on a media type')
    wrapper.unmount()
  })

  it('says when nothing matches rather than showing an empty list', async () => {
    const wrapper = await mountDialog()
    await search('nothing matches this')
    expect(body('works-dialog-empty')?.textContent).toContain('No work in this library matches “nothing matches this”')
    wrapper.unmount()
  })

  it('says the matches are all already chosen, which is not the same as no match', async () => {
    const wrapper = await mountDialog({
      works: ['Economic Development'],
      sourceResults: [{ id: 7, title: 'Economic Development' }],
    })
    await search('development')
    expect(body('works-dialog-all-chosen')?.textContent).toContain('already chosen')
    expect(body('works-dialog-empty')).toBeNull()
    wrapper.unmount()
  })

  it('asks nothing before a search, and says what it searches', async () => {
    const wrapper = await mountDialog()
    expect(body('works-dialog-hint')?.textContent).toContain('title, author or subject')
    expect(wrapper.emitted('search')).toBeUndefined()
    wrapper.unmount()
  })

  it('says how much of the library it is not showing', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{ id: 1, title: 'A Book' }],
      sourceTotal: 3053,
      sourceMatched: 3053,
      perPage: 20,
    })
    await search('imperial')
    const range = body('works-dialog-range')?.textContent ?? ''
    expect(range).toContain(`1–20 of ${(3053).toLocaleString()}`)
    expect(range).toContain('page 1 of 153')
    wrapper.unmount()
  })

  it('pages forward from the pager, asking the server for the page it names', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{ id: 1, title: 'A Book' }],
      sourceTotal: 45,
      sourceMatched: 45,
      perPage: 20,
    })
    await search('a')
    expect(wrapper.emitted('search')?.[0]).toEqual(['a', 1])

    ;(body('works-dialog-next') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('search')?.[1]).toEqual(['a', 2])
    wrapper.unmount()
  })

  it('jumps to a numbered page', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{ id: 1, title: 'A Book' }],
      sourceTotal: 45,
      sourceMatched: 45,
      perPage: 20,
    })
    await search('a')
    expect(body('works-dialog-page-3')).not.toBeNull()

    ;(body('works-dialog-page-3') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('search')?.[1]).toEqual(['a', 3])
    wrapper.unmount()
  })

  it('keeps the page on screen and dimmed while the next page loads', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{ id: 1, title: 'A Book' }],
      sourceTotal: 45,
      sourceMatched: 45,
      perPage: 20,
    })
    await search('a')
    expect(body('works-dialog-results')).not.toBeNull()

    await wrapper.setProps({ searching: true })
    await flushPromises()
    expect(body('works-dialog-results'), 'the page stays while its replacement loads').not.toBeNull()
    expect(body('works-dialog-searching')).toBeNull()
    expect(body('works-dialog-results')?.className).toContain('opacity-50')
    wrapper.unmount()
  })

  it('says it is searching only when there is nothing yet to keep on screen', async () => {
    const wrapper = await mountDialog({ searching: true })
    await search('a')
    expect(body('works-dialog-searching')?.textContent).toContain('Searching')
    expect(body('works-dialog-results')).toBeNull()
    wrapper.unmount()
  })

  it('leaves Prev disabled on the first page and Next on the last', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{ id: 1, title: 'A Book' }],
      sourceTotal: 25,
      sourceMatched: 25,
      perPage: 20,
    })
    await search('a')
    expect((body('works-dialog-prev') as HTMLButtonElement).disabled).toBe(true)

    ;(body('works-dialog-next') as HTMLElement).click()
    await flushPromises()
    expect((body('works-dialog-next') as HTMLButtonElement).disabled).toBe(true)
    expect(body('works-dialog-range')?.textContent).toContain('21–25 of 25')
    wrapper.unmount()
  })

  it('shows the range but no paging controls when everything fits on one page', async () => {
    const wrapper = await mountDialog({
      sourceResults: [{ id: 1, title: 'A Book' }],
      sourceTotal: 1,
      sourceMatched: 1,
    })
    await search('book')
    expect(body('works-dialog-pager')?.textContent).toContain('1–1 of 1')
    expect(body('works-dialog-next')).toBeNull()
    wrapper.unmount()
  })

  it('closes from Done', async () => {
    const wrapper = await mountDialog()
    ;(body('works-dialog-done') as HTMLElement).click()
    expect(wrapper.emitted('update:open')?.[0]).toEqual([false])
    wrapper.unmount()
  })
})
