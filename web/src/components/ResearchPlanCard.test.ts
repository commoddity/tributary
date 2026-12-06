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
    expect(wrapper.emitted('method')).toEqual([['compare-sources']])
    // The visible line follows the selected method once the parent applies it.
    // The `when_to_use` sentence now lives in the tooltip, alongside every other
    // method, because comparing them is what the tooltip is for.
    await wrapper.setProps({ method: 'compare-sources' })
    expect(wrapper.get('[data-testid="research-plan-method"]').text()).toContain(
      'Set two or more sources beside each other on one question.',
    )
  })

  it('names the methods as phrases, never as slugs', () => {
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
    // A reader chooses between things to do, not between identifiers.
    expect(options).toEqual(['Literature Review', 'Compare Sources'])
    expect(options.join(' ')).not.toContain('-')
    // The value still has to be the slug, because that is what the API accepts.
    expect(wrapper.get('[data-testid="research-plan-method"] option').element.value).toBe(
      'literature-review',
    )
  })

  it('says that switching reworks the plan', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // A reader who does not know the questions are rewritten either will not try
    // the control or will be surprised when their plan changes under them.
    expect(wrapper.get('[data-testid="research-plan-method-rework"]').text()).toContain(
      'reworks the plan',
    )
  })

  it('puts the chosen method description beside the dropdown', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        methods: [{ name: 'literature-review', description: 'Survey the corpus on one question.' }],
      },
    })
    const description = wrapper.get('[data-testid="research-plan-method-what"]')
    const select = wrapper.get('[data-testid="research-plan-method"] select')
    // Beside, not below: it labels the current selection, and underneath it read
    // as an unrelated note.
    expect(description.element.parentElement).toBe(select.element.parentElement)
    expect(description.text()).toContain('Survey the corpus on one question.')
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
    // Not behind a hover: a reader deciding whether to change the method needs
    // to know what a method is before they go looking for the dropdown.
    expect(explainer.text()).toContain('which passages the research looks for')
    // And it sits above the control, not below it.
    const html = method.html()
    expect(html.indexOf('research-plan-method-explainer')).toBeLessThan(html.indexOf('<select'))
  })

  it('opens a real tooltip from the hint, listing what each method does', async () => {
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
    // A native `title` on a span does not open on hover, which is why the old
    // (?) looked dead. This is a real button that a tooltip is attached to.
    expect(trigger.element.tagName).toBe('BUTTON')
    expect(trigger.attributes('title')).toBeUndefined()
    // A short link, and it spans the column it sits in.
    expect(trigger.text()).toBe('What each method does')
    expect(trigger.classes()).toContain('w-full')
  })

  it('puts the decisions at the bottom, right aligned', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const start = wrapper.findAll('button').find((b) => b.text() === 'Start research')
    const row = start?.element.parentElement
    // The two most important controls in the card sat top-right beside the
    // method picker; they belong under it, in reading order.
    expect(row?.className).toContain('justify-end')
    const methodBlock = wrapper.get('[data-testid="research-plan-method"]').element
    expect(methodBlock.compareDocumentPosition(row!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('heads the card as a research plan, in the display face', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const heading = wrapper.get('h2')
    expect(heading.text()).toBe('Research Plan')
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('uppercase')
    // The section label for the method is set the same way, so the card reads as
    // one typographic system rather than a form with a styled title.
    expect(wrapper.get('[data-testid="research-plan-method"] .font-display').text()).toBe('Method')
  })

  it('offers exactly two decisions at the checkpoint', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const buttons = wrapper.findAll('button').map((b) => b.text())
    // The disclosure is not a decision, so only the two actions are asserted.
    expect(buttons).toContain('Start research')
    expect(buttons).toContain('Change something')
    expect(buttons.filter((text) => text === 'Start research' || text === 'Change something')).toHaveLength(2)
  })

  it('opens an input when the reader wants to change something', async () => {
    // Attached, because the assertion is that the box takes focus: a detached
    // tree cannot hold document.activeElement.
    const wrapper = mount(ResearchPlanCard, { props: plan, attachTo: document.body })
    const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
    await change?.trigger('click')
    // The old button emitted an event that did nothing visible. It now leads
    // somewhere the reader can type.
    const box = wrapper.get('[data-testid="research-plan-instruction"]')
    expect(box.exists()).toBe(true)
    await wrapper.vm.$nextTick()
    expect(document.activeElement).toBe(box.element)
    wrapper.unmount()
  })

  it('sends the instruction the reader typed', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
    await change?.trigger('click')
    await wrapper.get('[data-testid="research-plan-instruction"]').setValue('Ask about the chapter, not the year.')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('edit')).toEqual([['Ask about the chapter, not the year.']])
  })

  it('will not submit an empty instruction', async () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const change = wrapper.findAll('button').find((b) => b.text() === 'Change something')
    await change?.trigger('click')
    const apply = wrapper.findAll('button').find((b) => b.text() === 'Apply the change')
    expect(apply?.attributes('disabled')).toBeDefined()
  })

  it('hides the actions once the plan is no longer editable', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false } })
    // The disclosure is a button too, so assert on the decisions rather than on
    // every button in the card.
    const decisions = wrapper.findAll('button').map((b) => b.text())
    expect(decisions).not.toContain('Start research')
    expect(decisions).not.toContain('Change something')
  })

  it('says the plan is spent rather than leaving dead controls', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false, spent: true } })
    // After approval the buttons used to stay live and produced a 409 banner.
    expect(wrapper.get('[data-testid="research-plan-spent"]').text()).toContain('been approved')
    expect(wrapper.find('[data-testid="research-plan-method"] select').attributes('disabled')).toBeDefined()
  })

  it('never reports a diff of a plan the reader can already see', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    // "I replaced 7 question(s) and removed 2 idea(s) and switched the method to
    // compare-sources" described changes to content on screen, in counts nobody
    // can act on. The card shows the plan; it does not narrate the edit.
    expect(wrapper.text()).not.toContain('I replaced')
    expect(wrapper.text()).not.toContain('question(s)')
    expect(wrapper.find('[data-testid="research-plan-change"]').exists()).toBe(false)
  })
})
