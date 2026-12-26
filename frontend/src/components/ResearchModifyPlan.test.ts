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
    expect(el('research-plan-modify-summary').textContent).toBe('2 questions')
    expect(strip.contains(el('research-plan-modify-apply'))).toBe(false)
    expect(strip.contains(el('research-plan-start'))).toBe(true)
    expect(strip.contains(el('research-plan-modify-prompt'))).toBe(true)
    expect(el('research-plan-modify-prompt').textContent?.trim()).toBe('Modify')
    expect(strip.textContent).toContain('or')
    expect(has('research-plan-modify-apply')).toBe(true)
    wrapper.unmount()
  })

  it('opens the free-text section from the strip modify button', async () => {
    const wrapper = mountPlan({ ...plan, open: false })
    await click('research-plan-modify-prompt')
    expect(wrapper.emitted('update:open')?.[0]).toEqual([true])
    expect(el('plan-section-change').getAttribute('data-state')).toBe('open')
    wrapper.unmount()
  })

  it('opens the requested section when the panel is asked for one', async () => {
    const wrapper = mountPlan({ ...plan, open: false, focusSection: 'questions' })
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(el('plan-section-questions').getAttribute('data-state')).toBe('open')
    expect(el('plan-section-change').getAttribute('data-state')).toBe('closed')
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
    expect(el('research-plan-save-first').textContent?.trim()).toContain('Save and read')
    wrapper.unmount()
  })

  it('keeps a staged idea when a write closes the panel and then fails', async () => {
    const wrapper = mountPlan(plan)
    await openBlock('ideas')
    const sense = el('plan-skeleton-sense') as HTMLTextAreaElement
    sense.value = 'a meaning the server refused to save'
    sense.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(has('research-plan-save-first')).toBe(true)

    await wrapper.setProps({ busy: true })
    await flushPromises()
    await wrapper.setProps({ busy: false })
    await wrapper.setProps({ open: true })
    await flushPromises()

    expect((el('plan-skeleton-sense') as HTMLTextAreaElement).value).toBe(
      'a meaning the server refused to save',
    )
    expect(has('research-plan-save-first')).toBe(true)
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

  it('opens with the prompt open and the changeable blocks shut', () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    expect(el('plan-section-change-trigger').getAttribute('data-state')).toBe('open')
    expect(has('research-plan-instruction')).toBe(true)
    for (const name of ['questions', 'ideas']) {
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

    await openBlock('ideas')
    expect(has('research-plan-subquestion-sq1')).toBe(false)
    expect(has('plan-skeleton-concept')).toBe(true)

    await openBlock('questions')
    expect(has('plan-skeleton-concept')).toBe(false)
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
    for (const name of ['change', 'questions', 'ideas']) {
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

  it('warns that the plan must be saved and read once structural edits are staged', async () => {
    const wrapper = mountPlan(plan)
    expect(has('research-plan-save-first')).toBe(false)
    expect(el('research-plan-unchanged').textContent?.trim()).toBe('No changes yet.')

    await wrapper.setProps({ stagedMethod: 'compare-sources' })
    expect(el('research-plan-save-first').textContent?.trim()).toBe(
      'Save and read the reworked plan before starting.',
    )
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
    expect(has('research-plan-save-first')).toBe(true)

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

  it('sends no skeleton when the reader changed only a source from the sidebar', async () => {
    const wrapper = mountPlan({ ...plan, stagedSources: ['A Study of Uneven Growth'] })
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

describe('ResearchModifyPlan staged sources and focus scope', () => {
  it('stages a focus-only scope change from the plan card and sends it with the plan write', async () => {
    const wrapper = mountPlan({
      ...plan,
      focusOnly: false,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      stagedFocusOnly: true,
    })
    expect(el('research-plan-unsaved').textContent).toContain('apply when you start')
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ focusOnly?: boolean }]]
    expect(emitted[0][0].focusOnly).toBe(true)
    wrapper.unmount()
  })

  it('treats an untouched staged focus scope as clean', () => {
    const wrapper = mountPlan({ ...plan, focusOnly: false, stagedFocusOnly: null })
    expect(has('research-plan-unchanged')).toBe(true)
    expect(el('research-plan-modify-apply').hasAttribute('disabled')).toBe(true)
    wrapper.unmount()
  })

  it('sends staged focus-only scope from the card with the plan write', async () => {
    const wrapper = mountPlan({
      ...plan,
      focusOnly: true,
      stagedFocusOnly: false,
    })
    await click('research-plan-modify-apply')
    const emitted = wrapper.emitted('modify') as [[{ focusOnly?: boolean }]]
    expect(emitted[0][0].focusOnly).toBe(false)
    wrapper.unmount()
  })

  it('has no focus works section at all, because the card owns active works', () => {
    const wrapper = mountPlan({
      ...plan,
      works: [{ title: 'A Named Work', in_corpus: true }],
      focusSuggestions: {
        books: [{ title: 'The Wretched of the Earth', in_corpus: true }],
        articles: [],
      },
    })
    expect(has('plan-section-works')).toBe(false)
    expect(has('research-plan-sources')).toBe(false)
    expect(has('research-plan-focus-only')).toBe(false)
    wrapper.unmount()
  })
})

describe('ResearchModifyPlan actions', () => {
  it('starts directly when nothing is staged', async () => {
    const wrapper = mountPlan(plan)
    await click('research-plan-start')
    expect(wrapper.emitted('start')).toEqual([[undefined]])
    expect(wrapper.emitted('modify')).toBeUndefined()
    wrapper.unmount()
  })

  it('disables Start while structural plan edits are unsaved', async () => {
    const wrapper = mountPlan({ ...plan, stagedMethod: 'compare-sources' })
    expect(el('research-plan-start').hasAttribute('disabled')).toBe(true)
    expect(el('research-plan-save-first').textContent).toContain('Save and read')
    await click('research-plan-start')
    expect(wrapper.emitted('start')).toBeUndefined()
    expect(wrapper.emitted('modify')).toBeUndefined()
    wrapper.unmount()
  })

  it('starts directly and ships staged focus works without a dialog or plan rework', async () => {
    const wrapper = mountPlan({ ...plan, stagedSources: ['A Study of Uneven Growth'] })
    await click('research-plan-start')
    const emitted = wrapper.emitted('start') as [[{ addedSources: string[]; method: string }]]
    expect(emitted[0][0].addedSources).toEqual(['A Study of Uneven Growth'])
    expect(emitted[0][0].method).toBe('')
    expect(wrapper.emitted('modify')).toBeUndefined()
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    wrapper.unmount()
  })

  it('confirms that focus-only severely limits scope before applying it on Start', async () => {
    const wrapper = mountPlan({
      ...plan,
      focusOnly: false,
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      stagedFocusOnly: true,
    })
    await click('research-plan-start')
    expect(wrapper.emitted('start')).toBeUndefined()
    expect(document.querySelector('[role="dialog"]')).not.toBeNull()
    await click('research-plan-start-confirm')
    const emitted = wrapper.emitted('start') as [[{ focusOnly?: boolean }]]
    expect(emitted[0][0].focusOnly).toBe(true)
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
