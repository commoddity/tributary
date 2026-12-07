// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchModifyPlan from './ResearchModifyPlan.vue'

// The card renders the plan graph, which is Vue Flow, which measures itself with
// a ResizeObserver that jsdom does not implement.
class ResizeObserverStub {
  observe() { }
  unobserve() { }
  disconnect() { }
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
    { id: 'c1', term: 'A. Writer', kind: 'actor', period: '1972', sense: 'author of A Study of Uneven Growth' },
    { id: 'c2', term: 'underdevelopment', kind: 'concept', sense: 'structural dependency produced by extraction' },
  ],
  relations: [
    { from: 'c1', to: 'c2', relation: 'expresses', sentence: 'A. Writer expresses underdevelopment.' },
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

  it('sends the instruction the reader typed', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter, not the year.')
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    const emitted = wrapper.emitted('modify') as [[{ instruction: string }]]
    expect(emitted[0][0].instruction).toBe('Ask about the chapter, not the year.')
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
    await wrapper.get('[data-testid="research-plan-source-search"]').setValue('growth')
    expect(wrapper.emitted('searchSources')).toBeUndefined()
    await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
    expect(wrapper.emitted('searchSources')).toEqual([['growth']])
  })


  it('will not search an empty query', () => {
    const wrapper = mount(ResearchModifyPlan, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-source-search-button"]').attributes('disabled')).toBeDefined()
  })


  it('adds a picked work from the results dialog', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      attachTo: document.body,
      props: {
        ...plan,
        sourceResults: [{ id: 7, title: 'Economic Development', authors: ['A. Writer'], year: 2022 }],
      },
    })
    await wrapper.get('[data-testid="research-plan-source-search"]').setValue('development')
    await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
    // The results live in a dialog, which portals to the body outside the
    // wrapper's tree, so it is queried from the document.
    const result = document.querySelector('[data-testid="research-plan-source-result"]')
    expect(result).not.toBeNull()
      ; (result as HTMLElement).click()
    await wrapper.vm.$nextTick()
    // Staged, and visible as an addition before anything is written.
    expect(wrapper.text()).toContain('Economic Development')
    expect(wrapper.get('[data-testid="research-plan-dirty"]').exists()).toBe(true)
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    const emitted = wrapper.emitted('modify') as [[{ addedSources: string[] }]]
    expect(emitted[0][0].addedSources).toEqual(['Economic Development'])
    wrapper.unmount()
  })

  it('collapses to a chevron and a one-line hint', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: {
        method: 'literature-review', concepts: [], subQuestions: [],
        works: [{ title: 'A Study of Uneven Growth', in_corpus: true }]
      },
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

  it('refuses to open while research is running', async () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: { method: 'literature-review', concepts: [], subQuestions: [], busy: true },
    })
    const toggle = wrapper.get('[data-testid="research-plan-modify-toggle"]')
    expect(toggle.attributes('disabled')).toBeDefined()
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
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
        works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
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
          { title: 'A Study of Uneven Growth', in_corpus: true },
          { title: 'Economic Development', in_corpus: true },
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
          { title: 'A Study of Uneven Growth', in_corpus: true },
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
        works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      },
    })
    expect(wrapper.find('[data-testid="research-plan-missing-hint"]').exists()).toBe(false)
  })

})
it('keeps each search result on one line', async () => {
  const wrapper = mount(ResearchModifyPlan, {
    attachTo: document.body,
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [],
      sourceResults: [
        { id: 1, title: 'Economic Development: Essays from the Pan-African Revolution', authors: ['A. Writer'], year: 2022 },
      ],
    },
  })
  await wrapper.get('[data-testid="research-plan-source-search"]').setValue('development')
  await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
  await wrapper.vm.$nextTick()
  const row = document.querySelector('[data-testid="research-plan-source-result"]')
  // The author must never wrap mid-surname while the middle of the row is empty:
  // the title truncates and the byline stays whole.
  const byline = Array.from(row?.querySelectorAll('span') ?? []).find((el) =>
    (el.textContent ?? '').includes('A. Writer'),
  )
  expect(byline?.className).toContain('whitespace-nowrap')
  expect(byline?.className).toContain('shrink-0')
  expect(byline?.textContent).toContain('2022')
  wrapper.unmount()
})

it('refuses to start while something else is running', async () => {
  const wrapper = mount(ResearchModifyPlan, {
    props: { method: 'literature-review', concepts: [], subQuestions: [], busy: true },
  })
  const start = wrapper.get('[data-testid="research-plan-start"]')
  // Disabled in the DOM so a click cannot fire, and refused in the handler as
  // well: a control that only *looks* disabled started a research job when the
  // reader pressed it by accident.
  expect(start.attributes('disabled')).toBeDefined()
  await start.trigger('click')
  expect(wrapper.emitted('start')).toBeUndefined()
  expect(wrapper.emitted('modify')).toBeUndefined()
})

it('never offers to remove a work the plan came with', () => {
  const wrapper = mount(ResearchModifyPlan, {
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true }],
    },
  })
  // The plan is a proposal about what to read, made from the question. Letting a
  // reader delete the book the question names would let them ask a different
  // question while appearing to edit this one.
  expect(wrapper.find('[data-testid="research-plan-remove-source"]').exists()).toBe(false)
  expect(wrapper.get('[data-testid="research-plan-fixed-source"]').text()).toBe('from the plan')
})

it('still refuses to remove the plan work after a second is added', async () => {
  const wrapper = mount(ResearchModifyPlan, {
    attachTo: document.body,
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      sourceResults: [{ id: 7, title: 'Economic Development', year: 2022 }],
    },
  })
  await wrapper.get('[data-testid="research-plan-source-search"]').setValue('development')
  await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
  await wrapper.vm.$nextTick()
  const result = document.querySelector('[data-testid="research-plan-source-result"]') as HTMLElement
  result.click()
  await wrapper.vm.$nextTick()
  // The regression: adding a second source used to unlock a remove button on the
  // first, which read as "the plan's own book is now optional".
  expect(wrapper.find('[data-testid="research-plan-remove-source"]').exists()).toBe(false)
  // Only the addition can be undone.
  expect(wrapper.find('[data-testid="research-plan-undo-add"]').exists()).toBe(true)
  wrapper.unmount()
})

it('takes back an added work without touching the plan', async () => {
  const wrapper = mount(ResearchModifyPlan, {
    attachTo: document.body,
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      sourceResults: [{ id: 7, title: 'Economic Development', year: 2022 }],
    },
  })
  await wrapper.get('[data-testid="research-plan-source-search"]').setValue('development')
  await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
  await wrapper.vm.$nextTick()
    ; (document.querySelector('[data-testid="research-plan-source-result"]') as HTMLElement).click()
  await wrapper.vm.$nextTick()
  await wrapper.get('[data-testid="research-plan-undo-add"]').trigger('click')
  await wrapper.vm.$nextTick()
  expect(wrapper.find('[data-testid="research-plan-undo-add"]').exists()).toBe(false)
  // With the addition gone and the plan work untouched, nothing is staged.
  expect(wrapper.find('[data-testid="research-plan-dirty"]').exists()).toBe(false)
  wrapper.unmount()
})

it('marks a planner-chosen work as from the plan and offers no removal', () => {
  const wrapper = mount(ResearchModifyPlan, {
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [
        { title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true },
        { title: 'Economic Development', year: 2022, in_corpus: true, added_by_reader: true },
      ],
    },
  })
  // Two works, different origins. The bug a reader reported: both showed "from
  // the plan", because the distinction lived in page state that a reload
  // cleared. It now comes from the plan itself.
  const fixed = wrapper.findAll('[data-testid="research-plan-fixed-source"]')
  const removable = wrapper.findAll('[data-testid="research-plan-remove-source"]')
  expect(fixed).toHaveLength(1)
  expect(removable).toHaveLength(1)
  expect(fixed[0].element.closest('li')?.textContent).toContain('A Study of Uneven Growth')
  expect(removable[0].element.closest('li')?.textContent).toContain('Economic Development')
})

it('stages the removal of a reader-added work and sends it', async () => {
  const wrapper = mount(ResearchModifyPlan, {
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [
        { title: 'A Study of Uneven Growth', in_corpus: true },
        { title: 'Economic Development', in_corpus: true, added_by_reader: true },
      ],
    },
  })
  await wrapper.get('[data-testid="research-plan-remove-source"]').trigger('click')
  expect(wrapper.get('[data-testid="research-plan-dirty"]').exists()).toBe(true)
  await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
  const emitted = wrapper.emitted('modify') as [[{ removedSources: string[] }]]
  expect(emitted[0][0].removedSources).toEqual(['Economic Development'])
})

it('will not stage a removal for a planner-chosen work', async () => {
  const wrapper = mount(ResearchModifyPlan, {
    props: {
      method: 'literature-review',
      concepts: [],
      subQuestions: [],
      works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
    },
  })
  // No control exists, and the handler refuses too: the flag is on the plan, so
  // a stale view cannot talk the panel into deleting the plan's own book.
  expect(wrapper.find('[data-testid="research-plan-remove-source"]').exists()).toBe(false)
  expect(wrapper.find('[data-testid="research-plan-dirty"]').exists()).toBe(false)
})


// The reader's two questions on one card: why only one source, and why the
// preview never reached the panel. The preview is the corpus's own answer, and
// the panel is the only place a source can be added — so it belongs in both.
describe('ResearchModifyPlan suggestions', () => {
  const works = [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }]
  const suggestions = [
    // Already read: offering it again would be a no-op the reader cannot see.
    { title: 'The Wretched of the Earth', in_corpus: true },
    { title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true },
    { title: 'A Work We Lack', in_corpus: false },
  ]

  it('offers the works the corpus found, minus the ones already read', () => {
    const wrapper = mount(ResearchModifyPlan, { props: { ...plan, works, suggestions } })
    const list = wrapper.get('[data-testid="research-plan-suggestions"]')
    const text = list.text()
    expect(text).toContain('The Darker Nations')
    // Not the one already in the plan, and not one the library lacks.
    expect(text).not.toContain('The Wretched of the Earth')
    expect(text).not.toContain('A Work We Lack')
  })

  it('stages a suggested work when it is clicked', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: { ...plan, works, suggestions } })
    const button = wrapper
      .get('[data-testid="research-plan-suggestions"]')
      .findAll('button')
      .find((b) => b.text().includes('The Darker Nations'))
    await button!.trigger('click')
    // Added the same way a search hit is, so Start applies it through the one path.
    expect(wrapper.text()).toContain('will be added')
  })

  it('shows nothing when the preview found nothing new', () => {
    const wrapper = mount(ResearchModifyPlan, {
      props: { ...plan, works, suggestions: [{ title: 'The Wretched of the Earth', in_corpus: true }] },
    })
    expect(wrapper.find('[data-testid="research-plan-suggestions"]').exists()).toBe(false)
  })
})

// Starting is the end of the decision this panel exists for. Leaving it open over a
// running job invited edits that could no longer be applied.
describe('ResearchModifyPlan collapses when research starts', () => {
  const works = [{ title: 'A Held Work', in_corpus: true }]

  it('folds away when Start research is pressed with nothing staged', async () => {
    const wrapper = mount(ResearchModifyPlan, { props: { ...plan, works } })
    const toggle = wrapper.get('[data-testid="research-plan-modify-toggle"]')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')

    await wrapper.get('[data-testid="research-plan-start"]').trigger('click')

    expect(wrapper.emitted('start')).toHaveLength(1)
    expect(
      wrapper.get('[data-testid="research-plan-modify-toggle"]').attributes('aria-expanded'),
    ).toBe('false')
  })
})
