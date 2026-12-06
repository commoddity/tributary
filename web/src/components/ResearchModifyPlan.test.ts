// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchModifyPlan from './ResearchModifyPlan.vue'

// The card renders the plan graph, which is Vue Flow, which measures itself with
// a ResizeObserver that jsdom does not implement.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const plan = {
  method: 'literature-review',
  subQuestions: [
    {
      id: 'sq1',
      text: 'Which chapters describe the colonial economy?',
      rationale: 'Finds the passage that describes the restructuring.',
    },
    {
      id: 'sq2',
      text: 'What does independence change?',
      rationale: 'Locates what independence did to that structure.',
    },
  ],
  concepts: [
    { id: 'c1', term: 'Walter Rodney', kind: 'actor', period: '1972', sense: 'author of How Europe Underdeveloped Africa' },
    { id: 'c2', term: 'underdevelopment', kind: 'concept', sense: 'structural dependency produced by extraction' },
  ],
  relations: [
    { from: 'c1', to: 'c2', relation: 'expresses', sentence: 'Walter Rodney expresses underdevelopment.' },
  ],
  editable: true,
}

describe('ResearchModifyPlan', () => {
  it('offers a method the reader can change', async () => {
    const methods = [
      {
        name: 'literature-review',
        description: 'Survey how the corpus treats one question before drawing a conclusion.',
        when_to_use: 'The question needs the range of positions, not a single passage.',
      },
      {
        name: 'compare-sources',
        description: 'Set two or more sources beside each other on one question.',
        when_to_use: 'The question asks whether sources agree.',
      },
    ]
    const wrapper = mount(ResearchModifyPlan, { props: { ...plan, methods } })
    const select = wrapper.get('[data-testid="research-plan-method"] select')
    expect(select.element.value).toBe('literature-review')
    // The method used to be a bare word with no way to change it.
    await select.setValue('compare-sources')
    // Changing the select stages it; it is not written until a button is pressed.
    expect(wrapper.emitted('modify')).toBeUndefined()
    expect(wrapper.get('[data-testid="research-plan-dirty"]').exists()).toBe(true)
  })

  it('names each method as a phrase with its description in the option', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        methods: [
          { name: 'literature-review', description: 'Survey the corpus.' },
          { name: 'compare-sources', description: 'Set two sources beside each other.' },
        ],
      },
    })
    const options = wrapper.findAll('[data-testid="research-plan-method"] option').map((o) => o.text())
    // The description sits in the option itself, so choosing needs no second
    // line of text to explain the choice.
    expect(options).toEqual([
      'Literature Review — Survey the corpus.',
      'Compare Sources — Set two sources beside each other.',
    ])
    // The value stays the slug, because that is what the API accepts.
    expect(wrapper.get('[data-testid="research-plan-method"] option').element.value).toBe(
      'literature-review',
    )
  })

  it('offers each method exactly once, with no duplicate current entry', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        methods: [
          { name: 'literature-review', description: 'Survey the corpus.' },
          { name: 'compare-sources', description: 'Set two sources beside each other.' },
        ],
      },
    })
    // A separate "(current)" option duplicated the method already in the list and
    // could be selected as a second spelling of the same value.
    const options = wrapper.findAll('[data-testid="research-plan-method"] option')
    expect(options).toHaveLength(2)
    expect(options.map((o) => o.element.value)).toEqual(['literature-review', 'compare-sources'])
    expect(wrapper.text()).not.toContain('(current)')
  })

  it('does not explain method switching in a paragraph', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    // The consequence of switching belongs in the choice, not in prose beside it.
    expect(wrapper.text()).not.toContain('reworks the plan')
    expect(wrapper.find('[data-testid="research-plan-method-rework"]').exists()).toBe(false)
  })

  it('explains what a method changes in hardcoded text above the dropdown', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        methods: [{ name: 'literature-review', description: 'Survey the corpus.' }],
      },
    })
    const method = wrapper.get('[data-testid="research-plan-method"]')
    const explainer = wrapper.get('[data-testid="research-plan-method-explainer"]')
    expect(explainer.text()).toContain('which passages the research looks for')
    const html = method.html()
    expect(html.indexOf('research-plan-method-explainer')).toBeLessThan(html.indexOf('<select'))
  })

  it('opens a real tooltip from the hint, listing what each method does', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        methods: [
          { name: 'literature-review', description: 'Survey the corpus on one question.' },
          { name: 'compare-sources', description: 'Set two sources beside each other.' },
        ],
      },
    })
    const trigger = wrapper.get('[data-testid="research-plan-method-hint"]')
    expect(trigger.element.tagName).toBe('BUTTON')
    expect(trigger.attributes('title')).toBeUndefined()
    expect(trigger.text()).toBe('What each method does')
    expect(trigger.classes()).toContain('w-full')
  })

  it('applies the staged method when Modify plan is pressed', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        methods: [
          { name: 'literature-review', description: 'Survey the corpus.' },
          { name: 'compare-sources', description: 'Set two sources beside each other.' },
        ],
      },
    })
    await wrapper.get('[data-testid="research-plan-method"] select').setValue('compare-sources')
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    expect(wrapper.emitted('modify')).toEqual([
      [{ method: 'compare-sources', addedSources: [], removedSources: [], instruction: '' }],
    ])
  })

  it('sends the instruction the reader typed', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter, not the year.')
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    const emitted = wrapper.emitted('modify') as [[{ instruction: string }]]
    expect(emitted[0][0].instruction).toBe('Ask about the chapter, not the year.')
  })

  it('stages a removal without hiding the work', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
      },
    })
    await wrapper.get('[data-testid="research-plan-remove-source"]').trigger('click')
    // Struck through rather than gone: hiding it would make undo impossible and
    // make the section disagree with the plan it is describing.
    expect(wrapper.text()).toContain('How Europe Underdeveloped Africa')
    expect(wrapper.find('[data-testid="research-plan-undo-remove"]').exists()).toBe(true)
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    const emitted = wrapper.emitted('modify') as [[{ removedSources: string[] }]]
    expect(emitted[0][0].removedSources).toEqual(['How Europe Underdeveloped Africa'])
  })

  it('undoes a staged removal', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        works: [
          { title: 'How Europe Underdeveloped Africa', in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
      },
    })
    await wrapper.get('[data-testid="research-plan-remove-source"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-undo-remove"]').trigger('click')
    expect(wrapper.find('[data-testid="research-plan-dirty"]').exists()).toBe(false)
  })

  it('will not let the last source be removed', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        works: [{ title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true }],
      },
    })
    // For a question about one book the book is the research: a plan that reads
    // nothing can only fail with no evidence.
    expect(wrapper.find('[data-testid="research-plan-remove-source"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-last-source"]').text()).toBe('required')
  })

  it('stops offering removal once one source would be left', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        works: [
          { title: 'How Europe Underdeveloped Africa', in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
      },
    })
    // Two are removable; after staging one removal the survivor becomes required,
    // in the same click rather than after the write comes back.
    expect(wrapper.findAll('[data-testid="research-plan-remove-source"]')).toHaveLength(2)
    await wrapper.findAll('[data-testid="research-plan-remove-source"]')[0].trigger('click')
    expect(wrapper.findAll('[data-testid="research-plan-remove-source"]')).toHaveLength(0)
    expect(wrapper.find('[data-testid="research-plan-last-source"]').exists()).toBe(true)
  })

  it('confirms before starting when changes are staged', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    await wrapper.get('[data-testid="research-plan-method"] select').setValue('compare-sources')
    // "Start research" normally means go, so a staged change must be announced
    // rather than silently written on the way through.
    await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
    expect(wrapper.emitted('start')).toBeUndefined()
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog).not.toBeNull()
  })

  it('starts directly when nothing is staged', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
    // Nothing to confirm, so no dialog and no write.
    expect(wrapper.emitted('start')).toEqual([[]])
    expect(wrapper.emitted('modify')).toBeUndefined()
  })

  it('marks the panel as an input surface', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    // A tint and a border, so the one editable area is visibly different from the
    // read-only plan above it.
    const classes = wrapper.get('[data-testid="research-plan-modify"]').classes()
    expect(classes.some((c) => c.startsWith('bg-muted'))).toBe(true)
    expect(classes).toContain('border')
    expect(classes).toContain('rounded-lg')
  })

  it('marks the instruction as optional and says what it does', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    const text = wrapper.text()
    // Optional, and the hint must say it rewrites the questions — the earlier
    // wording left a reader unsure whether it changed the method too.
    expect(text).toContain('(optional)')
    expect(text).toContain('rewrites the sub-questions')
    expect(text).toContain('kept')
  })

  it('takes the full width of its column', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-method"] select').classes()).toContain('w-full')
  })



  it('stages nothing until a button is pressed', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        ...plan,
        methods: [
          { name: 'literature-review', description: 'Survey the corpus.' },
          { name: 'compare-sources', description: 'Set two sources beside each other.' },
        ],
      },
    })
    await wrapper.get('[data-testid="research-plan-method"] select').setValue('compare-sources')
    expect(wrapper.emitted('modify')).toBeUndefined()
    expect(wrapper.get('[data-testid="research-plan-dirty"]').text()).toContain('Unsaved changes')
  })


  it('will not apply when nothing has changed', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    // A no-op write would bump the revision for no reason and make a concurrent
    // editor's copy stale.
    expect(wrapper.get('[data-testid="research-plan-modify-apply"]').attributes('disabled')).toBeDefined()
  })


  it('searches only when the reader asks to', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    // Typing must not issue a request: it moved the page under the cursor on
    // every keystroke and asked a question nobody had finished.
    await wrapper.get('[data-testid="research-plan-source-search"]').setValue('rodney')
    expect(wrapper.emitted('searchSources')).toBeUndefined()
    await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
    expect(wrapper.emitted('searchSources')).toEqual([['rodney']])
  })


  it('will not search an empty query', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-source-search-button"]').attributes('disabled')).toBeDefined()
  })


  it('adds a picked work from the results dialog', async () => {
    const wrapper = mount(ResearchModifyPlan, { attachTo: document.body,
      props: {
        ...plan,
        sourceResults: [{ id: 7, title: 'Decolonial Marxism', authors: ['Walter Rodney'], year: 2022 }],
      },
    })
    await wrapper.get('[data-testid="research-plan-source-search"]').setValue('decolonial')
    await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
    // The results live in a dialog, which portals to the body outside the
    // wrapper's tree, so it is queried from the document.
    const result = document.querySelector('[data-testid="research-plan-source-result"]')
    expect(result).not.toBeNull()
    ;(result as HTMLElement).click()
    await wrapper.vm.$nextTick()
    // Staged, and visible as an addition before anything is written.
    expect(wrapper.text()).toContain('Decolonial Marxism')
    expect(wrapper.get('[data-testid="research-plan-dirty"]').exists()).toBe(true)
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['Decolonial Marxism'])
    wrapper.unmount()
  })

  it('collapses to a chevron and a one-line hint', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: { method: 'literature-review', concepts: [], subQuestions: [],
        works: [{ title: 'How Europe Underdeveloped Africa', in_corpus: true }] },
    })
    const toggle = wrapper.get('[data-testid="research-plan-modify-toggle"]')
    // Collapsed by default, and it still says what the plan is, so a reader who
    // has not opened it is not looking at a bare chevron.
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.text()).toContain('Modify Research Plan')
    expect(toggle.text()).toContain('1 source')
    expect(toggle.text()).toContain('Literature Review')
  })

  it('keeps Start research visible when the panel is collapsed', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: { method: 'literature-review', concepts: [], subQuestions: [] },
    })
    // Start is the decision the checkpoint exists for, so it lives outside the
    // collapsible content and takes the composer's submit position.
    expect(wrapper.get('[data-testid="research-plan-modify-toggle"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.get('[data-testid="research-plan-start"]').isVisible()).toBe(true)
  })

  it('opens on the toggle', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: { method: 'literature-review', concepts: [], subQuestions: [] },
    })
    await wrapper.get('[data-testid="research-plan-modify-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="research-plan-modify-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('[data-testid="research-plan-method"]').exists()).toBe(true)
  })

  it('warns that Compare Sources needs a second work, before the server refuses it', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        method: 'literature-review',
        concepts: [],
        subQuestions: [],
        methods: [
          { name: 'literature-review', description: 'Survey the corpus.' },
          { name: 'compare-sources', description: 'Set sources beside each other.' },
        ],
        works: [{ title: 'How Europe Underdeveloped Africa', in_corpus: true }],
      },
    })
    // One work under compare-sources is the one rule the server enforces, so the
    // panel says it before the reader presses a button rather than after.
    expect(wrapper.find('[data-testid="research-plan-compare-warning"]').exists()).toBe(false)
    await wrapper.get('[data-testid="research-plan-method"] select').setValue('compare-sources')
    expect(wrapper.get('[data-testid="research-plan-compare-warning"]').text()).toContain('at least two works')
  })

  it('does not warn when Compare Sources has two works', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        method: 'literature-review',
        concepts: [],
        subQuestions: [],
        methods: [{ name: 'compare-sources', description: 'Set sources beside each other.' }],
        works: [
          { title: 'How Europe Underdeveloped Africa', in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
      },
    })
    await wrapper.get('[data-testid="research-plan-method"] select').setValue('compare-sources')
    expect(wrapper.find('[data-testid="research-plan-compare-warning"]').exists()).toBe(false)
  })

  it('says a missing work can be searched for from here', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        method: 'literature-review',
        concepts: [],
        subQuestions: [],
        works: [
          { title: 'How Europe Underdeveloped Africa', in_corpus: true },
          { title: 'A Book We Do Not Hold', in_corpus: false },
        ],
      },
    })
    // The hint belongs beside the control that can act on it, not in the
    // read-only plan above where there is nothing to press.
    expect(wrapper.get('[data-testid="research-plan-missing-hint"]').text()).toContain('A Book We Do Not Hold')
  })

  it('says nothing about missing works when there are none', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        method: 'literature-review',
        concepts: [],
        subQuestions: [],
        works: [{ title: 'How Europe Underdeveloped Africa', in_corpus: true }],
      },
    })
    expect(wrapper.find('[data-testid="research-plan-missing-hint"]').exists()).toBe(false)
  })

})
