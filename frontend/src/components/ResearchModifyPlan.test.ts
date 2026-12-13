// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchModifyPlan from './ResearchModifyPlan.vue'

// The plan editor renders the skeleton graph, which is Vue Flow, which measures
// itself with a ResizeObserver that jsdom does not implement.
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

/**
 * The dock portals its strip panel and reka portals every dialog, so everything the
 * reader can reach lives on the document, not in the wrapper's own tree.
 */
function mountPlan(props: Record<string, unknown> = {}) {
  return mount(ResearchModifyPlan, {
    attachTo: document.body,
    props: { open: true, ...props } as never,
  })
}

function el(testid: string): HTMLElement {
  const found = document.querySelector(`[data-testid="${testid}"]`)
  if (found === null) {
    throw new Error(`no element named ${testid}`)
  }
  return found as HTMLElement
}

function has(testid: string): boolean {
  return document.querySelector(`[data-testid="${testid}"]`) !== null
}

/** click is the one DOM interaction these tests need. */
async function click(testid: string) {
  el(testid).dispatchEvent(new MouseEvent('click', { bubbles: true }))
  await flushPromises()
}

const plan = {
  method: 'literature-review',
  subQuestions: [
    { id: 'sq1', text: 'Which chapters describe the colonial economy?', rationale: 'Finds the passage.' },
    { id: 'sq2', text: 'What does independence change?', rationale: 'Locates what it changed.' },
  ],
  concepts: [
    { id: 'c1', term: 'A. Writer', kind: 'actor', period: '1972', sense: 'author of the study' },
    { id: 'c2', term: 'underdevelopment', kind: 'concept', sense: 'dependency produced by extraction' },
  ],
  relations: [
    { from: 'c1', to: 'c2', relation: 'expresses', sentence: 'A. Writer expresses underdevelopment.' },
  ],
}

describe('ResearchModifyPlan strip', () => {
  it('names itself and the plan it edits, with the actions in the strip', () => {
    const wrapper = mountPlan({ ...plan, works: [{ title: 'A Study of Uneven Growth', in_corpus: true }] })
    const strip = el('research-plan-modify-strip')
    expect(strip.textContent).toContain('Modify research plan')
    expect(strip.textContent).toContain('1 source')
    expect(strip.textContent).toContain('Literature Review')
    expect(has('research-plan-modify-apply')).toBe(true)
    expect(has('research-plan-start')).toBe(true)
    wrapper.unmount()
  })

  it('is a card on its own, with nothing below it to seam against', () => {
    const wrapper = mountPlan(plan)
    const classes = el('research-plan-modify-strip').classList
    expect(classes.contains('rounded-lg')).toBe(true)
    expect(classes.contains('border')).toBe(true)
    expect(classes.contains('rounded-t-lg')).toBe(false)
    expect(classes.contains('border-b')).toBe(false)
    wrapper.unmount()
  })

  it('opens a blurred panel over the page rather than pushing it', async () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-modify-overlay')).toBe(true)
    expect(has('research-plan-modify-float')).toBe(true)
    wrapper.unmount()
  })

  it('reports open and closed so the view can disable the composer beside it', async () => {
    const wrapper = mountPlan({ ...plan, open: false })
    await click('research-plan-modify-toggle')
    expect(wrapper.emitted('update:open')?.[0]).toEqual([true])

    wrapper.unmount()
  })

  it('refuses to open while research is running', async () => {
    const wrapper = mountPlan({ ...plan, open: false, busy: true })
    const toggle = el('research-plan-modify-toggle')
    expect(toggle.hasAttribute('disabled')).toBe(true)
    await click('research-plan-modify-toggle')
    expect(wrapper.emitted('update:open')).toBeUndefined()
    wrapper.unmount()
  })

  it('shows the unsaved marker in the strip only once something is staged', async () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-dirty')).toBe(false)

    await wrapper.setProps({ stagedMethod: 'compare-sources' })
    expect(el('research-plan-dirty').textContent?.trim()).toBe('unsaved')
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan edits', () => {
  it('names the method the strip staged, rather than offering a second control', () => {
    const wrapper = mountPlan(plan)
    const method = el('research-plan-method')
    expect(method.querySelector('select')).toBeNull()
    expect(el('research-plan-method-summary').textContent).toContain('Literature Review')
    wrapper.unmount()
  })

  it('wears the staged method when the setup strip changed it', () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    expect(el('research-plan-method-summary').textContent).toContain('Compare Sources')
    wrapper.unmount()
  })

  it('sends the staged method with the change it applies', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ method: string }]]
    expect(emitted[0][0].method).toBe('compare-sources')
    wrapper.unmount()
  })

  it('sends the instruction the reader typed', async () => {
    const wrapper = mountPlan(plan)
    const field = el('research-plan-instruction') as HTMLTextAreaElement
    field.value = 'Ask about the chapter, not the year.'
    field.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ instruction: string }]]
    expect(emitted[0][0].instruction).toBe('Ask about the chapter, not the year.')
    wrapper.unmount()
  })

  it('will not apply when nothing has changed', () => {
    const wrapper = mountPlan(plan)
    expect(el('research-plan-modify-apply').hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('rewrites one sub-question and leaves its siblings alone', async () => {
    const wrapper = mountPlan(plan)
    const field = el('research-plan-subquestion-sq1') as HTMLTextAreaElement
    field.value = 'Which chapters describe the mines?'
    field.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ subQuestions: { id: string; text: string }[] }]]
    const lines = emitted[0][0].subQuestions
    expect(lines.find((line) => line.id === 'sq1')?.text).toBe('Which chapters describe the mines?')
    expect(lines.find((line) => line.id === 'sq2')?.text).toBe('What does independence change?')
    wrapper.unmount()
  })

  it('shows the sub-question control only when the plan has lines', () => {
    const wrapper = mountPlan({ method: 'literature-review', concepts: [], subQuestions: [] })
    expect(has('research-plan-subquestions')).toBe(false)
    wrapper.unmount()
  })

  it('emits the skeleton the reader shaped', async () => {
    const wrapper = mountPlan(plan)
    const sense = el('plan-skeleton-sense') as HTMLTextAreaElement
    sense.value = 'what extraction leaves behind'
    sense.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: { concepts: { sense: string }[] } | null }]]
    const senses = (emitted[0][0].skeleton?.concepts ?? []).map((concept) => concept.sense)
    expect(senses).toContain('what extraction leaves behind')
    wrapper.unmount()
  })

  it('sends no skeleton when the reader changed only a source', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true, added_by_reader: true }],
    })
    await click('research-plan-remove-source')
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: unknown }]]
    expect(emitted[0][0].skeleton).toBeNull()
    wrapper.unmount()
  })

  it('asks the parent for other skeletons when the reader presses the chooser', async () => {
    const wrapper = mountPlan(plan)
    await click('plan-skeleton-other')
    expect(wrapper.emitted('draftSkeletons')).toHaveLength(1)
    wrapper.unmount()
  })

  it('takes a chosen alternative as the staged skeleton', async () => {
    const alternative = {
      name: 'the other argument',
      concepts: [{ id: 'x1', term: 'surplus', kind: 'concept', sense: 'what leaves', gloss: 'what leaves' }],
      relations: [],
    }
    const wrapper = mountPlan(plan)
    await wrapper.setProps({ skeletonAlternatives: [alternative] })
    await click('plan-skeleton-choose')
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: { concepts: { term: string }[] } | null }]]
    expect(emitted[0][0].skeleton?.concepts.map((concept) => concept.term)).toEqual(['surplus'])
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan sources', () => {
  it('searches only when the reader asks to', async () => {
    const wrapper = mountPlan(plan)
    const field = el('research-plan-source-search') as HTMLInputElement
    field.value = 'growth'
    field.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(wrapper.emitted('searchSources')).toBeUndefined()

    await click('research-plan-source-search-button')
    expect(wrapper.emitted('searchSources')).toEqual([['growth']])
    wrapper.unmount()
  })

  it('will not search an empty query', () => {
    const wrapper = mountPlan(plan)
    expect(el('research-plan-source-search-button').hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('adds a picked work from the results dialog', async () => {
    const wrapper = mountPlan({
      ...plan,
      sourceResults: [{ id: 7, title: 'Economic Development', authors: ['A. Writer'], year: 2022 }],
    })
    const field = el('research-plan-source-search') as HTMLInputElement
    field.value = 'development'
    field.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-source-search-button')

    await click('research-plan-source-result')
    expect(document.body.textContent).toContain('Economic Development')
    expect(has('research-plan-dirty')).toBe(true)

    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['Economic Development'])
    wrapper.unmount()
  })

  it('keeps each search result on one line, so a long title cannot reflow the byline', async () => {
    const wrapper = mountPlan({
      ...plan,
      sourceResults: [
        { id: 1, title: 'Economic Development: Essays from the Pan-African Revolution', authors: ['A. Writer'], year: 2022 },
      ],
    })
    const field = el('research-plan-source-search') as HTMLInputElement
    field.value = 'development'
    field.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-source-search-button')

    const row = el('research-plan-source-result')
    const byline = Array.from(row.querySelectorAll('span')).find((span) =>
      (span.textContent ?? '').includes('A. Writer'),
    )
    expect(byline?.className).toContain('whitespace-nowrap')
    expect(byline?.className).toContain('shrink-0')
    expect(byline?.textContent).toContain('2022')
    wrapper.unmount()
  })

  it('never offers to remove a work the plan came with', () => {
    const wrapper = mountPlan({
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true }],
    })
    expect(has('research-plan-remove-source')).toBe(false)
    expect(el('research-plan-fixed-source').textContent?.trim()).toBe('from the plan')
    wrapper.unmount()
  })

  it('stages the removal of a reader-added work and sends it', async () => {
    const wrapper = mountPlan({
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [
        { title: 'A Study of Uneven Growth', in_corpus: true },
        { title: 'Economic Development', in_corpus: true, added_by_reader: true },
      ],
    })
    await click('research-plan-remove-source')
    expect(has('research-plan-dirty')).toBe(true)
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ removedSources: string[] }]]
    expect(emitted[0][0].removedSources).toEqual(['Economic Development'])
    wrapper.unmount()
  })

  it('says a work the plan names is missing from the library', () => {
    const wrapper = mountPlan({
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [
        { title: 'A Study of Uneven Growth', in_corpus: true },
        { title: 'A Book We Do Not Hold', in_corpus: false },
      ],
    })
    expect(el('research-plan-missing-hint').textContent).toContain('A Book We Do Not Hold')
    wrapper.unmount()
  })

  it('says nothing about missing works when there are none', () => {
    const wrapper = mountPlan({
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
    })
    expect(has('research-plan-missing-hint')).toBe(false)
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan actions', () => {
  it('starts directly when nothing is staged', async () => {
    const wrapper = mountPlan(plan)
    await click('research-plan-start')
    expect(wrapper.emitted('start')).toEqual([[]])
    expect(wrapper.emitted('modify')).toBeUndefined()
    wrapper.unmount()
  })

  it('asks before starting when changes are staged', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-start')
    expect(wrapper.emitted('start')).toBeUndefined()
    expect(document.querySelector('[role="dialog"]')).not.toBeNull()
    wrapper.unmount()
  })

  it('applies and starts when the reader confirms', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-start')
    await click('research-plan-start-confirm')
    const emitted = wrapper.emitted('modify') as [[{ thenApprove: boolean }]]
    expect(emitted[0][0].thenApprove).toBe(true)
    wrapper.unmount()
  })

  it('puts the staged method back when the reader starts without applying', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-start')
    await click('research-plan-start-discard')
    expect(wrapper.emitted('update:stagedMethod')?.[0]).toEqual([''])
    expect(wrapper.emitted('start')).toEqual([[]])
    wrapper.unmount()
  })

  it('refuses to start while something else is running', async () => {
    const wrapper = mountPlan({ ...plan, busy: true })
    expect(el('research-plan-start').hasAttribute('disabled')).toBe(true)
    await click('research-plan-start')
    expect(wrapper.emitted('start')).toBeUndefined()
    expect(wrapper.emitted('modify')).toBeUndefined()
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan suggestions', () => {
  const works = [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }]

  it('offers corpus works the plan does not already read', () => {
    const wrapper = mountPlan({ method: 'literature-review', concepts: [], subQuestions: [], suggestions: works })
    expect(el('research-plan-suggestions').textContent).toContain('The Wretched of the Earth')
    wrapper.unmount()
  })

  it('stages a suggested work with one click', async () => {
    const wrapper = mountPlan({ method: 'literature-review', concepts: [], subQuestions: [], suggestions: works })
    const suggestion = el('research-plan-suggestions').querySelector('button') as HTMLElement
    suggestion.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['The Wretched of the Earth'])
    wrapper.unmount()
  })

  it('does not offer a work the plan already reads', () => {
    const wrapper = mountPlan({
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'The Wretched of the Earth', in_corpus: true }],
      suggestions: works,
    })
    expect(has('research-plan-suggestions')).toBe(false)
    wrapper.unmount()
  })
})
