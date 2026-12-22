// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchModifyPlan from './ResearchModifyPlan.vue'

// The plan editor renders the skeleton graph, whose renderer observes its width with
// a ResizeObserver that jsdom does not implement.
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

const planThree = {
  ...plan,
  subQuestions: [
    ...plan.subQuestions,
    { id: 'sq3', text: 'Where did the two readings disagree?', rationale: 'Tests whether they argue.' },
  ],
}

describe('ResearchModifyPlan strip', () => {
  it('names itself and the plan it edits, with start in the strip only', () => {
    const wrapper = mountPlan({ ...plan, works: [{ title: 'A Study of Uneven Growth', in_corpus: true }] })
    const strip = el('research-plan-modify-strip')
    expect(strip.textContent).toContain('Modify research plan')
    expect(el('research-plan-method-label').textContent?.trim()).toBe('Literature Review')
    expect(strip.contains(el('research-plan-method-label'))).toBe(true)
    expect(el('research-plan-modify-summary').textContent).toBe('2 questions · 1 source · include these works')
    expect(strip.contains(el('research-plan-modify-apply'))).toBe(false)
    expect(strip.contains(el('research-plan-start'))).toBe(true)
    expect(has('research-plan-modify-apply')).toBe(true)
    wrapper.unmount()
  })

  it('wears the staged method when the setup strip changed it', () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    expect(el('research-plan-method-label').textContent?.trim()).toBe('Compare Sources')
    expect(el('research-plan-modify-summary').textContent).not.toContain('Compare Sources')
    expect(el('research-plan-modify-summary').textContent).not.toContain('Literature Review')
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

  it('shows the unsaved marker in the footer only once something is staged', async () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-unsaved')).toBe(false)

    await wrapper.setProps({ stagedMethod: 'compare-sources' })
    expect(el('research-plan-unsaved').textContent?.trim()).toContain('unsaved')
    wrapper.unmount()
  })

  it('keeps a staged idea when a write closes the panel and then fails', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    const sense = el('plan-skeleton-sense') as HTMLTextAreaElement
    sense.value = 'a meaning the server refused to save'
    sense.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(has('research-plan-unsaved')).toBe(true)

    await wrapper.setProps({ busy: true })
    await flushPromises()
    await wrapper.setProps({ busy: false })
    await wrapper.setProps({ open: true })
    await flushPromises()

    expect((el('plan-skeleton-sense') as HTMLTextAreaElement).value).toBe(
      'a meaning the server refused to save',
    )
    expect(has('research-plan-unsaved')).toBe(true)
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

  it('opens with the prompt open and the four changeable blocks shut', () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    expect(has('research-plan-sources')).toBe(false)
    expect(el('plan-section-change-trigger').getAttribute('data-state')).toBe('open')
    expect(has('research-plan-instruction')).toBe(true)
    for (const name of ['questions', 'works', 'ideas']) {
      expect(el(`plan-section-${name}-trigger`).getAttribute('data-state')).toBe('closed')
    }
    wrapper.unmount()
  })

  it('goes back to the prompt when the panel is reopened', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    expect(el('plan-section-ideas-trigger').getAttribute('data-state')).toBe('open')

    await wrapper.setProps({ open: false })
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(el('plan-section-change-trigger').getAttribute('data-state')).toBe('open')
    expect(el('plan-section-ideas-trigger').getAttribute('data-state')).toBe('closed')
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

  it('gives every block an uppercase heading and a sentence saying what it is', () => {
    const wrapper = mountPlan(plan)
    for (const name of ['change', 'questions', 'works', 'ideas']) {
      const trigger = el(`plan-section-${name}-trigger`)
      expect(trigger.textContent).toMatch(/\S/)
      const heading = trigger.querySelector('span > span')
      expect(heading?.className).toContain('uppercase')
      expect(heading?.className).not.toContain('font-display')
    }
    expect(el('plan-section-change-trigger').textContent).toContain('rewrites the plan to match')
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

  it('warns about unsaved changes in the footer once something is staged', async () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-unsaved')).toBe(false)
    expect(el('research-plan-unchanged').textContent?.trim()).toBe('No changes yet.')

    await wrapper.setProps({ stagedMethod: 'compare-sources' })
    expect(el('research-plan-unsaved').textContent?.trim()).toBe('You have unsaved changes.')
    wrapper.unmount()
  })

  it('offers Save and Discard in the panel footer', () => {
    const wrapper = mountPlan(plan)
    const footer = el('research-plan-discard').parentElement as HTMLElement
    expect(el('research-plan-modify-apply').textContent?.trim()).toBe('Save modified plan')
    expect(footer.contains(el('research-plan-discard'))).toBe(true)
    expect(footer.contains(el('research-plan-modify-apply'))).toBe(true)
    wrapper.unmount()
  })

  it('shuts without asking when Discard is pressed with nothing staged', async () => {
    const wrapper = mountPlan(plan)
    await click('research-plan-discard')
    expect(has('research-plan-discard-confirm')).toBe(false)
    expect(wrapper.emitted('update:open')?.[0]).toEqual([false])
    wrapper.unmount()
  })

  it('asks before Discard throws staged changes away', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-discard')
    expect(has('research-plan-discard-confirm')).toBe(true)
    expect(wrapper.emitted('update:open')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps editing when the reader declines the discard', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-discard')
    await click('research-plan-discard-cancel')
    expect(has('research-plan-discard-confirm')).toBe(false)
    expect(wrapper.emitted('update:open')).toBeUndefined()
    wrapper.unmount()
  })

  it('drops every staged change when the reader confirms a discard', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    await click('research-plan-discard')
    await click('research-plan-discard-confirm')

    expect(wrapper.emitted('update:stagedMethod')?.[0]).toEqual([''])
    expect(wrapper.emitted('update:open')?.[0]).toEqual([false])
    expect(wrapper.emitted('modify')).toBeUndefined()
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

  it('adds an empty row the reader types into, with its own id', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    await click('research-plan-add-question')

    const fields = Array.from(document.querySelectorAll('[data-testid^="research-plan-subquestion-sq_reader_"]'))
    expect(fields).toHaveLength(1)
    const added = fields[0] as HTMLTextAreaElement
    expect(added.value).toBe('')
    added.value = 'What did the later reading add?'
    added.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ subQuestions: { id: string; text: string }[] }]]
    expect(emitted[0][0].subQuestions.map((line) => line.text)).toEqual([
      'Which chapters describe the colonial economy?',
      'What does independence change?',
      'What did the later reading add?',
    ])
    wrapper.unmount()
  })

  it('holds Save while an added row has no text', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    await click('research-plan-add-question')

    expect(el('research-plan-modify-apply').hasAttribute('disabled')).toBe(true)
    expect(el('research-plan-questions-blocked').textContent).toContain('Every question needs its text')
    wrapper.unmount()
  })

  it('removes a question only after the reader confirms', async () => {
    const wrapper = mountPlan(planThree)
    await openBlock('questions')
    const [first] = Array.from(document.querySelectorAll('[data-testid="research-plan-remove-question"]'))
    ;(first as HTMLElement).dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()

    expect(document.querySelector('[role="dialog"]')?.textContent).toContain('Which chapters describe the colonial economy?')
    await click('research-plan-remove-question-confirm')
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ subQuestions: { id: string }[] }]]
    expect(emitted[0][0].subQuestions.map((line) => line.id)).toEqual(['sq2', 'sq3'])
    wrapper.unmount()
  })

  it('stages nothing when the reader keeps the question they asked to remove', async () => {
    const wrapper = mountPlan(planThree)
    await openBlock('questions')
    const [first] = Array.from(document.querySelectorAll('[data-testid="research-plan-remove-question"]'))
    ;(first as HTMLElement).dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    await click('research-plan-remove-question-cancel')

    expect(has('research-plan-unsaved')).toBe(false)
    await click('research-plan-modify-apply')
    expect(wrapper.emitted('modify')).toBeUndefined()
    wrapper.unmount()
  })

  it('refuses to remove below the two questions the server stores', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    expect(el('research-plan-remove-question').hasAttribute('disabled')).toBe(true)
    expect(el('research-plan-question-floor').textContent).toContain('at least 2 questions')
    wrapper.unmount()
  })

  it('allows a removal once a third question is added', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    await click('research-plan-add-question')
    expect(el('research-plan-remove-question').hasAttribute('disabled')).toBe(false)

    await click('research-plan-remove-question')
    await click('research-plan-remove-question-confirm')
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    expect(has('research-plan-subquestion-sq2')).toBe(true)
    wrapper.unmount()
  })

  it('puts the served questions back when the reader discards', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('questions')
    await click('research-plan-add-question')
    const added = document.querySelector('[data-testid^="research-plan-subquestion-sq_reader_"]') as HTMLTextAreaElement
    added.value = 'A line the reader typed'
    added.dispatchEvent(new Event('input'))
    await flushPromises()
    const [first] = Array.from(document.querySelectorAll('[data-testid="research-plan-remove-question"]'))
    ;(first as HTMLElement).dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    await click('research-plan-remove-question-confirm')
    expect(has('research-plan-unsaved')).toBe(true)

    await click('research-plan-discard')
    await click('research-plan-discard-confirm')
    await wrapper.setProps({ open: true })
    await flushPromises()
    await openBlock('questions')

    const names = Array.from(document.querySelectorAll('[data-testid^="research-plan-subquestion-sq"]'))
      .map((field) => field.getAttribute('data-testid'))
    expect(names).toEqual(['research-plan-subquestion-sq1', 'research-plan-subquestion-sq2'])
    expect(has('research-plan-unsaved')).toBe(false)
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

    expect(has('research-plan-unsaved')).toBe(false)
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
  it('has no connections block at all, because the panel only offers what a reader can change', () => {
    const wrapper = mountPlan(plan)
    expect(has('plan-section-connections')).toBe(false)
    expect(has('plan-section-connections-trigger')).toBe(false)
    expect(document.querySelector('[data-testid="plan-relations"]')).toBeNull()
    expect(document.querySelector('[data-testid="plan-relation"]')).toBeNull()
    wrapper.unmount()
  })

  it('still sends the plan\'s arrows back, so a save that edits an idea keeps working', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    const sense = el('plan-skeleton-sense') as HTMLTextAreaElement
    sense.value = 'a meaning the reader typed'
    sense.dispatchEvent(new Event('input'))
    await flushPromises()
    await click('research-plan-modify-apply')

    const emitted = wrapper.emitted('modify') as [[{ skeleton: { relations: { from: string }[] } | null }]]
    expect(emitted[0][0].skeleton?.relations).toHaveLength(1)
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

  it('stages a focus-only scope change and sends it with the plan write', async () => {
    const wrapper = mountPlan({
      ...plan,
      focusOnly: false,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
    })
    await openBlock('works')
    await click('research-plan-focus-only')
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ focusOnly: boolean }]]
    expect(emitted[0][0].focusOnly).toBe(true)
    wrapper.unmount()
  })

  it('opens the right sidebar to search works instead of a modal', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('works')
    await click('research-plan-choose-works')
    expect(wrapper.emitted('browseWorks')).toHaveLength(1)
    wrapper.unmount()
  })

  it('restores a work staged for removal from a reloaded card and allows undoing it', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      stagedRemovals: ['A Study of Uneven Growth'],
    })
    await openBlock('works')
    expect(el('research-plan-removed-sources').textContent).toContain('A Study of Uneven Growth')
    await click('research-plan-restore-source')
    expect(has('research-plan-removed-sources')).toBe(false)
    const emitted = wrapper.emitted('update:stagedRemovals')
    expect(emitted?.[emitted.length - 1]).toEqual([[]])
    wrapper.unmount()
  })

  it('stages a work supplied from the right sidebar + and keeps it undoable', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      stagedSources: ['Economic Development'],
    })
    await openBlock('works')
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

  it('shows suggested focus books and articles with the generated summary and adds with one click', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [],
      focusSuggestions: {
        books: [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }],
        articles: [{ title: 'On the Question of Violence', author: 'A. Writer', year: 1999, in_corpus: true }],
        summary: 'These books and articles speak directly to the plan.',
      },
    })
    await openBlock('works')
    expect(el('research-plan-focus-summary').textContent).toContain('speak directly')
    expect(el('research-plan-focus-books').textContent).toContain('The Wretched of the Earth')
    expect(el('research-plan-focus-articles').textContent).toContain('On the Question of Violence')

    await click('research-plan-focus-add-article')
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['On the Question of Violence'])
    wrapper.unmount()
  })

  it('says so explicitly when no focus works were found', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [],
      focusSuggestions: {
        books: [],
        articles: [],
        none_reason: 'No books or articles in the library match this plan closely enough.',
      },
    })
    await openBlock('works')
    expect(el('research-plan-focus-none').textContent).toContain('No books or articles')
    wrapper.unmount()
  })

  it('shows a loading line while focus suggestions are searched', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [],
      focusSuggestions: { books: [], articles: [], loading: true },
    })
    await openBlock('works')
    expect(has('research-plan-focus-loading')).toBe(true)
    wrapper.unmount()
  })

  it('combines active works and suggested works inside one focus works area', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Named Work', author: 'A. Writer', year: 1990, in_corpus: true }],
      focusSuggestions: {
        books: [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }],
        articles: [],
        summary: 'These works speak directly to the plan.',
      },
    })
    await openBlock('works')
    const combined = el('research-plan-focus-combined')
    expect(combined.textContent).toContain('Active focus works')
    expect(combined.textContent).toContain('A Named Work')
    const sources = el('research-plan-sources')
    expect(sources.contains(el('research-plan-suggestions'))).toBe(true)
    expect(sources.contains(el('research-plan-focus-books'))).toBe(true)
    expect(el('research-plan-suggestions').textContent).toContain('The Wretched of the Earth')
    wrapper.unmount()
  })

  it('offers a button in the combined focus works area to open the right search panel', async () => {
    const wrapper = mountPlan({ ...plan, works: [] })
    await openBlock('works')
    const combined = el('research-plan-focus-combined')
    const button = combined.parentElement?.querySelector('[data-testid="research-plan-choose-works"]') as HTMLElement
    expect(button).not.toBeNull()
    await click('research-plan-choose-works')
    expect(wrapper.emitted('browseWorks')).toHaveLength(1)
    wrapper.unmount()
  })

  it('asks for confirmation before removing an active focus work from the combined area', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Named Work', author: 'A. Writer', year: 1990, in_corpus: true }],
    })
    await openBlock('works')
    const combined = el('research-plan-focus-combined')
    const remove = combined.querySelector('[data-testid="research-plan-remove-source"]') as HTMLElement
    expect(remove).not.toBeNull()
    remove.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(document.querySelector('[role="dialog"]')?.textContent).toContain('A Named Work')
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
  it('renders suggested focus rationale as bullets and clears suggestions', async () => {
    const wrapper = mountPlan({
      ...plan,
      works: [],
      focusSuggestions: {
        books: [{ title: 'A Book', in_corpus: true }],
        articles: [],
        summary: 'First reason.\nSecond reason.',
      },
    })
    await openBlock('works')
    const box = el('research-plan-focus-summary')
    expect(box.className).toContain('border')
    expect(box.textContent).toContain('First reason')
    expect(box.textContent).toContain('Second reason')
    await click('research-plan-modify-clear-suggestions')
    expect(wrapper.emitted('clearSuggestions')).toHaveLength(1)
    wrapper.unmount()
  })

})
