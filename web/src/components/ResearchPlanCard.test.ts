// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'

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

describe('ResearchPlanCard', () => {
  it('never shows an internal id', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const text = wrapper.text()
    expect(text).toContain('Which chapters describe the colonial economy?')
    // The ids that made the old screen unreadable must not appear anywhere,
    // including inside the diagram, which resolves them to terms.
    expect(text).not.toContain('c1')
    expect(text).not.toContain('sq1')
    expect(text).not.toContain('transforms_into')
  })

  it('shows the ideas and their connections without a disclosure', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-questions"]').exists()).toBe(true)
    // Always visible: the graph is the fastest way to see the plan's shape, and
    // hiding it behind a chevron was the wrong default.
    expect(wrapper.find('[data-testid="research-plan-concepts"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-relations"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-details"]').exists()).toBe(false)
  })

  // The fixture mirrors a real plan: a work and an author sit beside the ideas,
  // and the card must separate them.
  it('keeps works and authors out of the ideas list', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const ideas = wrapper.findAll('[data-testid="research-plan-concepts"] li')
    const text = ideas.map((item) => item.text()).join(' ')
    // The ideas are what the research is about; a book and its author are what
    // it reads. Listing them together was the previous confusion.
    expect(text).not.toContain('How Europe Underdeveloped Africa')
    expect(text).not.toContain('Walter Rodney')
    expect(text).toContain('underdevelopment')
  })

  it('lists sources separately, with the corpus year and author', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
        ],
      },
    })
    const works = wrapper.findAll('[data-testid="research-plan-works"] li')
    expect(works).toHaveLength(1)
    expect(works[0]!.text()).toContain('How Europe Underdeveloped Africa')
    expect(works[0]!.text()).toContain('Walter Rodney')
    expect(works[0]!.text()).toContain('1972')
    // A work the corpus holds is a promise, so it never appears in Background.
    expect(wrapper.find('[data-testid="research-plan-background"]').exists()).toBe(false)
  })

  it('separates a work it cannot read into its own section', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [{ title: 'A Book We Do Not Hold', in_corpus: false }] },
    })
    // "Sources it will read" is false for this work, so listing it there and
    // tagging it "(not in the corpus)" read as a broken source. Background says
    // what it is and what it will not do.
    expect(wrapper.find('[data-testid="research-plan-works"]').exists()).toBe(false)
    const background = wrapper.get('[data-testid="research-plan-background"]')
    expect(background.text()).toContain('A Book We Do Not Hold')
    // The promise lives in the section's note, above the list.
    expect(background.element.parentElement?.textContent).toContain('not in this library')
  })

  it('says when an idea has no definition rather than leaving it blank', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        concepts: [{ id: 'c1', term: 'capitalism', kind: 'concept' }],
        relations: [],
      },
    })
    // A bare label is not checkable. Saying so is more honest than an em dash
    // followed by nothing.
    expect(wrapper.get('[data-testid="research-plan-concepts"]').text()).toContain('no definition given')
  })

  it('lists each idea as its own bullet, with what it means here', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const items = wrapper.findAll('[data-testid="research-plan-concepts"] li')
    expect(items).toHaveLength(1)
    // The definition is the part that makes a bare label checkable.
    expect(items[0]!.text()).toContain('underdevelopment')
    expect(items[0]!.text()).toContain('structural dependency produced by extraction')
  })

  it('never colours a term like a link', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // Nothing here navigates, so nothing is blue: a blue term invited a click
    // that did nothing.
    expect(wrapper.find('[data-testid="research-plan-concepts"] .text-blue-600').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-relations"] .text-blue-600').exists()).toBe(false)
  })

  it('joins each pair with an arrow and an italic connector', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const relation = wrapper.get('[data-testid="research-plan-relations"] li')
    // The connector reads as a claim between two things, not as a third thing.
    const connector = relation.findAll('span.italic')
    expect(connector).toHaveLength(1)
    expect(connector[0]!.text().trim()).toBe('expresses')
    expect(relation.text()).toContain('→')
    // Both terms are still there, in reading order.
    const text = relation.text()
    expect(text.indexOf('Walter Rodney')).toBeLessThan(text.indexOf('expresses'))
    expect(text.indexOf('expresses')).toBeLessThan(text.indexOf('underdevelopment'))
  })

  it('gives each relation a one-sentence explanation when the plan has one', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        relations: [
          {
            from: 'c2',
            to: 'c3',
            relation: 'reproduces',
            sentence: 'underdevelopment reproduces extraction.',
            why: 'The drained surplus is what keeps the structure in place.',
          },
        ],
        concepts: [
          { id: 'c2', term: 'underdevelopment', kind: 'concept' },
          { id: 'c3', term: 'extraction', kind: 'concept' },
        ],
      },
    })
    // The arrow alone says that a relation exists; the explanation says what it
    // claims, which is the part a reader can disagree with.
    expect(wrapper.get('[data-testid="research-plan-relations"] li').text()).toContain(
      'The drained surplus is what keeps the structure in place.',
    )
  })

  it('does not print the model schema, only the terms', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.text()).toContain('underdevelopment')
    // "(actor, 1972)" is the schema leaking onto the page: a reader learns
    // nothing from being told an actor is an actor. The year belongs to the
    // work, in the sources list, and the kind is never printed.
    expect(wrapper.text()).not.toContain('(actor')
    expect(wrapper.text()).not.toContain('(concept')
    expect(wrapper.text()).not.toContain('(work')
  })

  it('shows what a question is for, not the search strings behind it', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const rationales = wrapper.findAll('[data-testid="research-plan-rationale"]')
    expect(rationales).toHaveLength(2)
    expect(rationales[0].text()).toContain('describes the restructuring')
    // The queries are model instructions. A reader who never sees them cannot
    // be shown them by accident.
    expect(wrapper.text()).not.toContain('Searches')
    expect(wrapper.text()).not.toContain('search_queries')
  })

  it('does not repeat the question the reader just asked', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // The card sits directly under the reader's own message. Restating the
    // question made the plan look like a second question rather than an answer.
    expect(wrapper.find('[data-testid="research-plan-question"]').exists()).toBe(false)
    // The header the card leads with, in the display face.
    expect(wrapper.get('h2').text()).toBe('Research Plan')
  })

  it('marks each section with a rule and a heading', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // Every section divider is a top border on the heading block, which is the
    // one convention already in the app (CitationPopover, ReaderPanel).
    const headings = wrapper.findAll('h3')
    expect(headings.map((h) => h.text())).toEqual([
      'What I will investigate',
      'The ideas in play',
      'How the ideas connect',
    ])
    for (const heading of headings) {
      expect(heading.element.parentElement?.className).toContain('border-t')
    }
  })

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
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, methods } })
    const select = wrapper.get('[data-testid="research-plan-method"] select')
    expect(select.element.value).toBe('literature-review')
    // The method used to be a bare word with no way to change it.
    await select.setValue('compare-sources')
    // Changing the select stages it; it is not written until a button is pressed.
    expect(wrapper.emitted('modify')).toBeUndefined()
    expect(wrapper.get('[data-testid="research-plan-dirty"]').exists()).toBe(true)
  })
  it('names each method as a phrase with its description in the option', () => {
    const wrapper = mount(ResearchPlanCard, {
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
    const wrapper = mount(ResearchPlanCard, {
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

  it('takes the full width of its column', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-method"] select').classes()).toContain('w-full')
  })

  it('does not explain method switching in a paragraph', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // The consequence of switching belongs in the choice, not in prose beside it.
    expect(wrapper.text()).not.toContain('reworks the plan')
    expect(wrapper.find('[data-testid="research-plan-method-rework"]').exists()).toBe(false)
  })

  it('explains what a method changes in hardcoded text above the dropdown', () => {
    const wrapper = mount(ResearchPlanCard, {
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
    const wrapper = mount(ResearchPlanCard, {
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

  it('heads the card as a research plan, in the display face', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const heading = wrapper.get('h2')
    expect(heading.text()).toBe('Research Plan')
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('uppercase')
    const modify = wrapper.get('[data-testid="research-plan-modify"]')
    expect(modify.find('.font-display').text()).toBe('Modify plan')
  })

  it('stages nothing until a button is pressed', async () => {
    const wrapper = mount(ResearchPlanCard, {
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

  it('applies the staged method when Modify plan is pressed', async () => {
    const wrapper = mount(ResearchPlanCard, {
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

  it('will not apply when nothing has changed', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // A no-op write would bump the revision for no reason and make a concurrent
    // editor's copy stale.
    expect(wrapper.get('[data-testid="research-plan-modify-apply"]').attributes('disabled')).toBeDefined()
  })

  it('sends the instruction the reader typed', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter, not the year.')
    await wrapper.get('[data-testid="research-plan-modify-apply"]').trigger('click')
    const emitted = wrapper.emitted('modify') as [[{ instruction: string }]]
    expect(emitted[0][0].instruction).toBe('Ask about the chapter, not the year.')
  })

  it('searches only when the reader asks to', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // Typing must not issue a request: it moved the page under the cursor on
    // every keystroke and asked a question nobody had finished.
    await wrapper.get('[data-testid="research-plan-source-search"]').setValue('rodney')
    expect(wrapper.emitted('searchSources')).toBeUndefined()
    await wrapper.get('[data-testid="research-plan-source-search-button"]').trigger('click')
    expect(wrapper.emitted('searchSources')).toEqual([['rodney']])
  })

  it('will not search an empty query', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-source-search-button"]').attributes('disabled')).toBeDefined()
  })

  it('adds a picked work from the results dialog', async () => {
    const wrapper = mount(ResearchPlanCard, { attachTo: document.body,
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

  it('stages a removal without hiding the work', async () => {
    const wrapper = mount(ResearchPlanCard, {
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
    const wrapper = mount(ResearchPlanCard, {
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
    const wrapper = mount(ResearchPlanCard, {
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
    const wrapper = mount(ResearchPlanCard, {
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
    const wrapper = mount(ResearchPlanCard, { props: plan })
    await wrapper.get('[data-testid="research-plan-method"] select').setValue('compare-sources')
    // "Start research" normally means go, so a staged change must be announced
    // rather than silently written on the way through.
    await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
    expect(wrapper.emitted('start')).toBeUndefined()
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog).not.toBeNull()
  })

  it('starts directly when nothing is staged', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    await wrapper.get('[data-testid="research-plan-start"]').trigger('click')
    // Nothing to confirm, so no dialog and no write.
    expect(wrapper.emitted('start')).toEqual([[]])
    expect(wrapper.emitted('modify')).toBeUndefined()
  })

  it('hides the controls once the plan is no longer editable', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false } })
    expect(wrapper.find('[data-testid="research-plan-modify"]').exists()).toBe(false)
  })

  it('says the plan is spent rather than leaving dead controls', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false, spent: true } })
    // After approval the buttons used to stay live and produced a 409 banner.
    expect(wrapper.get('[data-testid="research-plan-spent"]').text()).toContain('been approved')
  })

  it('never reports a diff of a plan the reader can already see', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // "I replaced 7 question(s) and removed 2 idea(s) and switched the method to
    // compare-sources" described changes to content on screen, in counts nobody
    // can act on. The card shows the plan; it does not narrate the edit.
    expect(wrapper.text()).not.toContain('I replaced')
    expect(wrapper.text()).not.toContain('question(s)')
  })
  it('keeps every modification control inside the panel', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
      },
    })
    // The plan above the panel is a description; only the panel changes it. A
    // remove button sitting under "Sources it will read" mixed the two.
    const panel = wrapper.get('[data-testid="research-plan-modify"]')
    expect(panel.find('[data-testid="research-plan-remove-source"]').exists()).toBe(true)
    const listed = wrapper.get('[data-testid="research-plan-works"]')
    expect(listed.find('[data-testid="research-plan-remove-source"]').exists()).toBe(false)
    expect(listed.find('[data-testid="research-plan-undo-remove"]').exists()).toBe(false)
  })

  it('marks the panel as an input surface', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // A tint and a border, so the one editable area is visibly different from the
    // read-only plan above it.
    const classes = wrapper.get('[data-testid="research-plan-modify"]').classes()
    expect(classes.some((c) => c.startsWith('bg-muted'))).toBe(true)
    expect(classes).toContain('border')
    expect(classes).toContain('rounded-lg')
  })

  it('marks the instruction as optional and says what it does', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const text = wrapper.text()
    // Optional, and the hint must say it rewrites the questions — the earlier
    // wording left a reader unsure whether it changed the method too.
    expect(text).toContain('(optional)')
    expect(text).toContain('rewrites the sub-questions')
    expect(text).toContain('kept')
  })

})
