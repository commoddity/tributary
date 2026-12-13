// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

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

  it('searches as the reader types, once the pause is long enough', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDialog()
    const input = body('works-dialog-search') as HTMLInputElement
    input.value = 'growth'
    input.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(wrapper.emitted('search')).toBeUndefined()

    vi.advanceTimersByTime(300)
    expect(wrapper.emitted('search')?.[0]).toEqual(['growth'])
    vi.useRealTimers()
    wrapper.unmount()
  })

  it('asks once for a typed word rather than once per keystroke', async () => {
    vi.useFakeTimers()
    const wrapper = await mountDialog()
    const input = body('works-dialog-search') as HTMLInputElement
    for (const text of ['g', 'gr', 'gro', 'grow', 'growth']) {
      input.value = text
      input.dispatchEvent(new Event('input'))
      await flushPromises()
      vi.advanceTimersByTime(100)
    }
    vi.advanceTimersByTime(300)
    expect(wrapper.emitted('search')).toHaveLength(1)
    expect(wrapper.emitted('search')?.[0]).toEqual(['growth'])
    vi.useRealTimers()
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
    await type('development')
    vi.useRealTimers()
    const result = body('works-dialog-result')
    expect(result?.textContent).toContain('A. Writer')
    expect(result?.textContent).toContain('Monthly Review')
    expect(result?.textContent).toContain('2022')
    expect(result?.textContent).toContain('Articles')
    wrapper.unmount()
  })

  it('adds a work when a result is picked', async () => {
    const wrapper = await mountDialog({ sourceResults: [{ id: 7, title: 'Economic Development', kind: 'book' }] })
    await type('development')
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

  it('asks again when the filter changes under results it already shows', async () => {
    const wrapper = await mountDialog({ sourceResults: [{ id: 7, title: 'A Book' }] })
    await type('book')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 300))
    const before = (wrapper.emitted('search') ?? []).length

    const books = Array.from(document.querySelectorAll('[data-testid="works-dialog-kind-pill"]'))
      .find((pill) => pill.textContent?.trim() === 'Books') as HTMLElement
    books.click()
    expect((wrapper.emitted('search') ?? []).length).toBeGreaterThan(before)
    wrapper.unmount()
  })

  it('will not search with every media type off, and says why', async () => {
    const wrapper = await mountDialog({ selectedKinds: [] })
    expect(body('works-dialog-no-kinds')?.textContent).toContain('Turn on a media type')
    wrapper.unmount()
  })

  it('says when nothing matches rather than showing an empty list', async () => {
    const wrapper = await mountDialog()
    await type('nothing matches this')
    await new Promise((r) => setTimeout(r, 300))
    await flushPromises()
    expect(body('works-dialog-empty')?.textContent).toContain('No work in this library matches that')
    wrapper.unmount()
  })

  it('closes from Done', async () => {
    const wrapper = await mountDialog()
    ;(body('works-dialog-done') as HTMLElement).click()
    expect(wrapper.emitted('update:open')?.[0]).toEqual([false])
    wrapper.unmount()
  })
})
