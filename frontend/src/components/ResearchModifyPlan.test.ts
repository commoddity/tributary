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

/** openBlock opens one of the panel's collapsible blocks. */
async function openBlock(name: string) {
  await click(`plan-section-${name}-trigger`)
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
    { id: 'c3', term: 'extraction', kind: 'concept', sense: 'what drains the surplus' },
  ],
  relations: [
    { from: 'c3', to: 'c2', relation: 'determines', sentence: 'Extraction determines underdevelopment.', why: 'Draining the surplus is what leaves the structure dependent.' },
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

  it('keeps a staged idea when a write closes the panel and then fails', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    const sense = el('plan-skeleton-sense') as HTMLTextAreaElement
    sense.value = 'a meaning the server refused to save'
    sense.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(has('research-plan-dirty')).toBe(true)

    await wrapper.setProps({ busy: true })
    await flushPromises()
    await wrapper.setProps({ busy: false })
    await wrapper.setProps({ open: true })
    await flushPromises()

    expect((el('plan-skeleton-sense') as HTMLTextAreaElement).value).toBe(
      'a meaning the server refused to save',
    )
    expect(has('research-plan-dirty')).toBe(true)
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan layout', () => {
  it('puts the free-text prompt first, because it is the plainest way to change a plan', () => {
    const wrapper = mountPlan(plan)
    const body = el('research-plan-modify-float')
    const first = body.querySelector('[data-testid="research-plan-instruction"]') as HTMLElement
    const questions = el('plan-section-questions')
    expect(first).not.toBeNull()
    expect(first.compareDocumentPosition(questions) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    wrapper.unmount()
  })

  it('opens with every block shut, so the panel is its prompt and four headings', () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    expect(has('research-plan-sources')).toBe(false)
    for (const name of ['questions', 'works', 'ideas', 'connections']) {
      expect(el(`plan-section-${name}-trigger`).getAttribute('data-state')).toBe('closed')
    }
    wrapper.unmount()
  })

  it('keeps only one block open at a time', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    expect(has('research-plan-subquestion-sq1')).toBe(true)

    await openBlock('works')
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    expect(has('research-plan-sources')).toBe(true)

    await openBlock('questions')
    expect(has('research-plan-sources')).toBe(false)
    expect(has('research-plan-subquestion-sq1')).toBe(true)
    wrapper.unmount()
  })

  it('shuts the open block when its own heading is pressed again', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    expect(has('research-plan-subquestion-sq1')).toBe(true)
    await openBlock('questions')
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    wrapper.unmount()
  })

  it('counts only the ideas the block lists, not the works it leaves to the works block', () => {
    const wrapper = mountPlan(plan)
    const badge = el('plan-section-ideas-trigger').querySelector('.tabular-nums')
    expect(badge?.textContent?.trim()).toBe('2')
    wrapper.unmount()
  })

  it('counts only the arrows whose endpoints still exist', () => {
    const wrapper = mountPlan({
      ...plan,
      relations: [
        ...plan.relations,
        { from: 'c3', to: 'gone', relation: 'expresses', sentence: 'x', why: 'y' },
      ],
    })
    const badge = el('plan-section-connections-trigger').querySelector('.tabular-nums')
    expect(badge?.textContent?.trim()).toBe('1')
    wrapper.unmount()
  })

  it('gives every block an uppercase heading and a sentence saying what it is', () => {
    const wrapper = mountPlan(plan)
    for (const name of ['questions', 'works', 'ideas', 'connections']) {
      const trigger = el(`plan-section-${name}-trigger`)
      expect(trigger.textContent).toMatch(/\S/)
      expect(trigger.querySelector('.font-display')?.className).toContain('uppercase')
    }
    expect(el('plan-section-connections-trigger').textContent).toContain('redrawn from your changes')
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan edits', () => {
  it('names the method the strip staged, rather than offering a second control', () => {
    const wrapper = mountPlan(plan)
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
    await openBlock('questions')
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

  it('emits the concepts the reader shaped, without a diagram label', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    const sense = el('plan-skeleton-sense') as HTMLTextAreaElement
    sense.value = 'what extraction leaves behind'
    sense.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: { concepts: { sense: string; gloss?: string }[] } | null }]]
    const concepts = emitted[0][0].skeleton?.concepts ?? []
    const edited = concepts.find((concept) => concept.sense === 'what extraction leaves behind')
    expect(edited).toBeDefined()
    expect(edited?.gloss).toBe('')
    wrapper.unmount()
  })

  it('sends the remaining concepts when an idea is removed, leaving the arrows to the server', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    await click('plan-skeleton-remove-concept')
    await click('plan-skeleton-remove-confirm')
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: { concepts: { id: string }[] } | null }]]
    const ids = (emitted[0][0].skeleton?.concepts ?? []).map((concept) => concept.id)
    expect(ids).not.toContain('c2')
    expect(ids).toContain('c3')
    wrapper.unmount()
  })

  it('stages nothing when the reader presses the idea delete and says no', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    await click('plan-skeleton-remove-concept')
    await click('plan-skeleton-remove-cancel')

    expect(has('research-plan-dirty')).toBe(false)
    await click('research-plan-modify-apply')
    expect(wrapper.emitted('modify')).toBeUndefined()
    wrapper.unmount()
  })

  it('sends no skeleton when the reader changed only a source', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true, added_by_reader: true }],
    })
    await openBlock('works')
    await click('research-plan-remove-source')
    await click('research-plan-remove-confirm')
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: unknown }]]
    expect(emitted[0][0].skeleton).toBeNull()
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan connections', () => {
  it('shows each arrow with its endpoints and its claim, and no controls to redraw it', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('connections')

    const arrows = document.querySelectorAll('[data-testid="plan-relation"]')
    expect(arrows).toHaveLength(1)
    expect(arrows[0]!.textContent).toContain('extraction')
    expect(arrows[0]!.textContent).toContain('determines')
    expect(arrows[0]!.textContent).toContain('underdevelopment')
    expect(document.querySelector('[data-testid="plan-skeleton-relation-from"]')).toBeNull()
    expect(document.querySelector('[data-testid="plan-skeleton-add-relation"]')).toBeNull()
    wrapper.unmount()
  })

  it('shows the claim as text, with nothing to type into', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('connections')

    const claim = el('plan-relation-why')
    expect(claim.tagName).toBe('P')
    expect(claim.textContent).toContain('Draining the surplus is what leaves the structure dependent.')
    expect(document.querySelector('textarea[data-testid="plan-relation-why"]')).toBeNull()
    wrapper.unmount()
  })

  it('says the arrows follow from the ideas, so the reader knows why they are fixed', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('connections')
    expect(el('plan-relations').textContent).toContain('they are rewritten')
    wrapper.unmount()
  })

  it('has no block at all when the plan makes no argument', () => {
    const wrapper = mountPlan({ ...plan, relations: [] })
    expect(has('plan-section-connections')).toBe(false)
    wrapper.unmount()
  })

  it('offers no way to choose another argument, because the button was the whole of that', () => {
    const wrapper = mountPlan(plan)
    expect(has('plan-skeleton-other')).toBe(false)
    expect(has('plan-skeleton-alternatives')).toBe(false)
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan sources', () => {
  it('lists the works the plan came with above the works the reader added', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [
        { title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true },
        { title: 'Economic Development', in_corpus: true, added_by_reader: true },
      ],
    })
    await openBlock('works')
    const rows = Array.from(document.querySelectorAll('[data-testid="research-plan-remove-source"]'))
      .map((button) => button.getAttribute('aria-label'))
    expect(rows).toEqual(['Remove A Study of Uneven Growth', 'Remove Economic Development'])
    wrapper.unmount()
  })

  it('lets the reader take back a work the plan came with, after a confirmation', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
    })
    await openBlock('works')
    await click('research-plan-remove-source')
    expect(document.querySelector('[role="dialog"]')?.textContent).toContain('A Study of Uneven Growth')

    await click('research-plan-remove-confirm')
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ removedSources: string[] }]]
    expect(emitted[0][0].removedSources).toEqual(['A Study of Uneven Growth'])
    wrapper.unmount()
  })

  it('writes nothing when the reader keeps the work they asked to remove', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
    })
    await openBlock('works')
    await click('research-plan-remove-source')
    const keep = Array.from(document.querySelectorAll('[role="dialog"] button'))
      .find((button) => button.textContent?.trim() === 'Keep it') as HTMLElement
    keep.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()

    expect(el('research-plan-modify-apply').hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('opens the search dialog without a media-type filter, which the plan already fixed', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('works')
    await click('research-plan-choose-works')
    expect(has('works-dialog')).toBe(true)
    expect(has('works-dialog-kinds')).toBe(false)
    wrapper.unmount()
  })

  it('searches only when the dialog Search button is pressed, and stages the pick', async () => {
    const wrapper = mountPlan({
      ...plan,
      sourceResults: [{ id: 7, title: 'Economic Development', authors: ['A. Writer'], year: 2022 }],
    })
    await openBlock('works')
    await click('research-plan-choose-works')

    const search = el('works-dialog-search') as HTMLInputElement
    search.value = 'development'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(el('works-dialog-search-button') as HTMLElement).click()
    await vi.waitFor(() => {
      expect(wrapper.emitted('searchSources')).toEqual([['development', 1]])
    })

    await vi.waitFor(() => {
      expect(has('works-dialog-result')).toBe(true)
    })
    await click('works-dialog-result')
    expect(has('works-dialog')).toBe(false)

    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['Economic Development'])
    wrapper.unmount()
  })

  it('shows each staged addition as its own chip, and lets the reader take it back', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      sourceResults: [{ id: 7, title: 'Economic Development', year: 2022 }],
    })
    await openBlock('works')
    await click('research-plan-choose-works')
    const search = el('works-dialog-search') as HTMLInputElement
    search.value = 'development'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(el('works-dialog-search-button') as HTMLElement).click()
    await vi.waitFor(() => {
      expect(has('works-dialog-result')).toBe(true)
    })
    await click('works-dialog-result')

    expect(el('research-plan-added-source').textContent).toContain('Economic Development')

    await click('research-plan-undo-add')
    expect(has('research-plan-added-sources')).toBe(false)
    expect(el('research-plan-modify-apply').hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('says a work the plan names is missing from the library', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [
        { title: 'A Study of Uneven Growth', in_corpus: true },
        { title: 'A Book We Do Not Hold', in_corpus: false },
      ],
    })
    await openBlock('works')
    expect(el('research-plan-missing-hint').textContent).toContain('A Book We Do Not Hold')
    wrapper.unmount()
  })

  it('says the search is corpus-wide when the plan names nothing', async () => {
    const wrapper = mountPlan({ ...plan, works: [] })
    await openBlock('works')
    expect(el('research-plan-no-sources').textContent).toContain('whole library')
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan suggestions', () => {
  const works = [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }]

  it('offers corpus works the plan does not already read', async () => {
    const wrapper = mountPlan({ ...plan, works: [], suggestions: works })
    await openBlock('works')
    expect(el('research-plan-suggestions').textContent).toContain('The Wretched of the Earth')
    wrapper.unmount()
  })

  it('stages a suggested work with one click', async () => {
    const wrapper = mountPlan({ ...plan, works: [], suggestions: works })
    await openBlock('works')
    const suggestion = el('research-plan-suggestions').querySelector('button') as HTMLElement
    suggestion.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['The Wretched of the Earth'])
    wrapper.unmount()
  })

  it('does not offer a work the plan already reads', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'The Wretched of the Earth', in_corpus: true }],
      suggestions: works,
    })
    await openBlock('works')
    expect(has('research-plan-suggestions')).toBe(false)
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
