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

  it('says a work the library lacks in one line, not its own section', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [{ title: 'A Book We Do Not Hold', in_corpus: false }],
      },
    })
    // A work we hold and a work we do not are not two categories of source: one
    // is a source and one is a gap. A heading implied they belonged together,
    // and it appeared whenever the planner named something the corpus lacked,
    // which was usually a defect rather than a fact about the question.
    expect(wrapper.find('[data-testid="research-plan-background"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Not in this library')
    expect(wrapper.text()).toContain('A Book We Do Not Hold')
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

  it('offers no change controls of its own', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
      },
    })
    // Every control lives in the docked Modify plan panel, so the card is the
    // plan and nothing else. A remove button here mixed "what the plan is" with
    // "what I can change", and scrolled away from the composer that acts on it.
    expect(wrapper.find('[data-testid="research-plan-remove-source"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-modify"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-start"]').exists()).toBe(false)
  })

  it('shows a staged change in the section it affects', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
          { title: 'Decolonial Marxism', in_corpus: true },
        ],
        pendingRemoved: ['Decolonial Marxism'],
        pendingAdded: ['The Wretched of the Earth'],
      },
    })
    const text = wrapper.get('[data-testid="research-plan-works"]').text()
    // A reader who scrolled back sees the pending change where it lands, not
    // only in the panel they have scrolled past.
    expect(text).toContain('will be removed')
    expect(text).toContain('The Wretched of the Earth')
    expect(text).toContain('will be added')
  })

})
  it('never lists the same work as both held and pending', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [{ title: 'Decolonial Marxism', in_corpus: true }],
        // The mirror of a write that has already landed. Rendering it again made
        // the same book appear twice: once with its metadata, once as "(will be
        // added)".
        pendingAdded: ['Decolonial Marxism'],
      },
    })
    const items = wrapper.findAll('[data-testid="research-plan-works"] li')
    expect(items).toHaveLength(1)
    expect(wrapper.text()).not.toContain('will be added')
  })

  it('does not repeat a pending addition listed twice', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [],
        pendingAdded: ['The Wretched of the Earth', 'the wretched of the earth'],
      },
    })
    expect(wrapper.findAll('[data-testid="research-plan-works"] li')).toHaveLength(1)
  })

  it('lists a source as prose, not as a control', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [
          { title: 'How Europe Underdeveloped Africa', author: 'Walter Rodney', year: 1972, in_corpus: true },
          { title: 'Decolonial Marxism', year: 2022, in_corpus: true },
        ],
      },
    })
    // The rule for the checkpoint: this card is the document, the docked panel is
    // the config surface. A bordered source row here reads as something to click,
    // and the place to click is the panel.
    for (const item of wrapper.findAll('[data-testid="research-plan-works"] li')) {
      expect(item.classes().some((c) => c.startsWith('border'))).toBe(false)
    }
    expect(wrapper.find('[data-testid="research-plan-works"] button').exists()).toBe(false)
  })


// The reader's report: a survey question showed one book under "Sources it will
// read" with the note "Each claim in the report cites one", and the report then
// cited seventeen works. The list was right; the promise was wrong.
describe('ResearchPlanCard sources note', () => {
  const works = [
    { title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true },
    { title: 'Class Struggles in Tanzania', in_corpus: false },
  ]

  it('promises a closed set only when the harvest is confined to it', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works, scoped: true } })
    expect(wrapper.text()).toContain('reads only these works')
    expect(wrapper.text()).toContain('every claim cites one of them')
    expect(wrapper.text()).not.toContain('ranges over the whole corpus')
  })

  it('says the search ranges wider when the plan is not scoped', () => {
    // Not scoped means the corpus holds only some of the named works, so the
    // harvest searches everything. The card must not claim the report will cite
    // only what is listed.
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works, scoped: false } })
    expect(wrapper.text()).toContain('ranges over the whole corpus')
    expect(wrapper.text()).not.toContain('reads only these works')
  })
})

// The reader's report: the card listed one book, then the report cited
// thirty-eight works. The fix previews what the corpus actually offers.
describe('ResearchPlanCard expected sources', () => {
  const named = [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }]
  const expected = [
    { title: 'The Wretched of the Earth', in_corpus: true },
    { title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true },
    { title: 'A Hood Communist article', in_corpus: true },
  ]

  it('lists what the corpus offers beyond the named works', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: named, scoped: false, expected } })
    const block = wrapper.get('[data-testid="research-plan-expected"]')
    const text = block.text()
    expect(text).toContain('The Darker Nations')
    expect(text).toContain('A Hood Communist article')
    // The named work is already in the list above; repeating it here would read
    // as though the corpus offered it twice.
    expect(block.findAll('li')).toHaveLength(2)
  })

  it('shows the section for a survey plan that names no works', () => {
    // The reader's multipolarity plan named one book and the card showed only
    // that; a plan naming none showed nothing at all, which is the worst case
    // because the preview is the only source list there is.
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
    })
    expect(wrapper.find('[data-testid="research-plan-expected"]').exists()).toBe(true)
  })

  it('shows nothing when the preview found nothing', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: named, scoped: false, expected: [] } })
    expect(wrapper.find('[data-testid="research-plan-expected"]').exists()).toBe(false)
  })
})

// The reader's report: "it doesn't have a single source?". The card printed
// "Sources it will read" over an empty list, because that plan named no work at
// all — a survey question, where the corpus is the subject. The list was not
// missing; the heading was a promise about a list that did not exist.
describe('ResearchPlanCard with no named works', () => {
  const preview = [
    { title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true },
    { title: 'Decolonial Marxism', author: 'Walter Rodney', year: 2022, in_corpus: true },
  ]

  it('says the whole library is the subject instead of promising a list', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: [], scoped: false, expected: preview } })
    const text = wrapper.text()
    expect(text).toContain('No focus works')
    expect(text).toContain('about a topic rather than particular texts')
    // The old wording, which read as a plan with no sources.
    expect(text).not.toContain('Starting points.')
  })

  it('renders no empty sources list', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: [], scoped: false, expected: preview } })
    expect(wrapper.find('[data-testid="research-plan-works"]').exists()).toBe(false)
    // But the works the corpus offers are still there, which is the useful half.
    expect(wrapper.get('[data-testid="research-plan-expected"]').text()).toContain('The Darker Nations')
  })
})

// Every section on this card is separated by an Aboreto heading. The search
// results block was a plain paragraph, so the one section that explains where
// citations come from was the only part a reader could not scan to.
describe('ResearchPlanCard search results heading', () => {
  it('uses the same heading component as the other sections', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        expected: [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true }],
      },
    })
    const block = wrapper.get('[data-testid="research-plan-expected"]')
    const heading = block.get('h3')
    expect(heading.text()).toBe('Search results')
    // The display face, which is what makes a section heading legible as one.
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('uppercase')
  })
})
