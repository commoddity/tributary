// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'
import planCardSource from './ResearchPlanCard.vue?raw'

// The card renders the plan diagram, whose renderer observes its width with a
// ResizeObserver that jsdom does not implement.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  localStorage.clear()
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

describe('ResearchPlanCard', () => {
  it('never shows an internal id', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const text = wrapper.text()
    expect(text).toContain('Which chapters describe the colonial economy?')
    expect(text).not.toContain('c1')
    expect(text).not.toContain('sq1')
    expect(text).not.toContain('transforms_into')
  })

  it('shows the ideas and their connections without a disclosure', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.get('[data-testid="research-plan-questions"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-concepts"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-relations"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-plan-details"]').exists()).toBe(false)
  })

  it('draws actor concepts that participate in a relation in the diagram', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const graph = wrapper.findComponent({ name: 'ResearchPlanGraph' })
    expect(graph.exists()).toBe(true)
    const concepts = (graph.props('concepts') ?? []) as Array<{ id: string }>
    expect(concepts.map((c) => c.id)).toContain('c1')
  })

  it('keeps works and authors out of the ideas list', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const ideas = wrapper.findAll('[data-testid="research-plan-concepts"] li')
    const text = ideas.map((item) => item.text()).join(' ')
    expect(text).not.toContain('A Study of Uneven Growth')
    expect(text).not.toContain('A. Writer')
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
    expect(wrapper.get('[data-testid="research-plan-concepts"]').text()).toContain('no definition given')
  })

  it('lists each idea as its own bullet, with what it means here', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const items = wrapper.findAll('[data-testid="research-plan-concepts"] li')
    expect(items).toHaveLength(1)
    expect(items[0]!.text()).toContain('underdevelopment')
    expect(items[0]!.text()).toContain('structural dependency produced by extraction')
  })

  it('never colours a term like a link', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.find('[data-testid="research-plan-concepts"] .text-blue-600').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-relations"] .text-blue-600').exists()).toBe(false)
  })

  it('joins each pair with an arrow and an italic connector', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    const relation = wrapper.get('[data-testid="research-plan-relations"] li')
    const connector = relation.findAll('span.italic')
    expect(connector).toHaveLength(1)
    expect(connector[0]!.text().trim()).toBe('expresses')
    expect(relation.text()).toContain('→')
    const text = relation.text()
    expect(text.indexOf('A. Writer')).toBeLessThan(text.indexOf('expresses'))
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
    expect(wrapper.get('[data-testid="research-plan-relations"] li').text()).toContain(
      'The drained surplus is what keeps the structure in place.',
    )
  })

  it('does not print the model schema, only the terms', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.text()).toContain('underdevelopment')
    expect(wrapper.text()).not.toContain('(actor')
    expect(wrapper.text()).not.toContain('(concept')
    expect(wrapper.text()).not.toContain('(work')
  })

  it('shows what a question is for, not the search strings behind it', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, concepts: [plan.concepts[1]!] } })
    const rationales = wrapper.findAll('[data-testid="research-plan-rationale"]')
    expect(rationales).toHaveLength(2)
    expect(rationales[0].text()).toContain('describes the restructuring')
    expect(wrapper.text()).not.toContain('Searches')
    expect(wrapper.text()).not.toContain('search_queries')
  })

  it('does not repeat the question the reader just asked', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.find('[data-testid="research-plan-question"]').exists()).toBe(false)
    expect(wrapper.get('h2').text()).toBe('Research Plan')
  })

  it('marks each section with a rule and a heading', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, concepts: [plan.concepts[1]!] } })
    const headings = wrapper.findAll('h3')
    expect(headings.map((h) => h.text())).toEqual([
      'What I will investigate',
      'The ideas in play',
      'How the ideas connect',
    ])
    for (const heading of headings) {
      expect(heading.element.closest('.border-t-2')?.className).toContain('border-t')
    }
  })

  it('hides the controls once the plan is no longer editable', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false } })
    expect(wrapper.find('[data-testid="research-plan-modify"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-modify-questions"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-modify-ideas"]').exists()).toBe(false)
  })

  it('offers a modify button on the questions and ideas headings', async () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, concepts: [plan.concepts[1]!] } })
    const questions = wrapper.get('[data-testid="research-plan-modify-questions"]')
    const ideas = wrapper.get('[data-testid="research-plan-modify-ideas"]')
    expect(questions.text()).toBe('Modify')
    expect(ideas.text()).toBe('Modify')
    await questions.trigger('click')
    expect(wrapper.emitted('modifySection')?.[0]).toEqual(['questions'])
    await ideas.trigger('click')
    expect(wrapper.emitted('modifySection')?.[1]).toEqual(['ideas'])
  })

  it('says the plan is spent rather than leaving dead controls', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, editable: false, spent: true } })
    expect(wrapper.get('[data-testid="research-plan-spent"]').text()).toContain('been approved')
  })

  it('never reports a diff of a plan the reader can already see', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.text()).not.toContain('I replaced')
    expect(wrapper.text()).not.toContain('question(s)')
  })

  it('lists sources separately, with the corpus year and author', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [
          { title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true },
        ],
      },
    })
    const works = wrapper.findAll('[data-testid="research-plan-works"] li')
    expect(works).toHaveLength(1)
    expect(works[0]!.text()).toContain('A Study of Uneven Growth')
    expect(works[0]!.text()).toContain('A. Writer')
    expect(works[0]!.text()).toContain('1972')
    expect(wrapper.find('[data-testid="research-plan-background"]').exists()).toBe(false)
  })

  it('offers no change controls of its own', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [
          { title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true },
          { title: 'Economic Development', in_corpus: true },
        ],
      },
    })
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
          { title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true },
          { title: 'Economic Development', in_corpus: true },
        ],
        pendingRemoved: ['Economic Development'],
        pendingAdded: ['The Wretched of the Earth'],
      },
    })
    const text = wrapper.get('[data-testid="research-plan-works"]').text()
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
        works: [{ title: 'Economic Development', in_corpus: true }],
        pendingAdded: ['Economic Development'],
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

  it('lists a source as prose, not as a control once the plan is spent', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        spent: true,
        works: [
          { title: 'A Study of Uneven Growth', author: 'A. Writer', year: 1972, in_corpus: true },
          { title: 'Economic Development', year: 2022, in_corpus: true },
        ],
      },
    })
    for (const item of wrapper.findAll('[data-testid="research-plan-works"] li')) {
      expect(item.classes().some((c) => c.startsWith('border'))).toBe(false)
    }
    expect(wrapper.find('[data-testid="research-plan-works"] button').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-card-browse-works"]').exists()).toBe(false)
  })

  it('keeps chosen focus works and drops suggestions once the plan is spent', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        spent: true,
        works: [{ title: 'Critique of the Gotha Programme', author: 'Karl Marx', year: 1891, in_corpus: true, kind: 'book' }],
        focusSuggestions: {
          books: [{ title: 'Political Economy', author: 'Economics Institute', year: 1919, in_corpus: true, kind: 'book' }],
          articles: [{ title: 'A Suggested Article', in_corpus: true, kind: 'article' }],
        },
      },
    })
    expect(wrapper.get('[data-testid="research-plan-works"]').text()).toContain('Critique of the Gotha Programme')
    expect(wrapper.find('[data-testid="research-plan-suggestions-body"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-suggestions-heading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-suggestion-books"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Political Economy')
    expect(wrapper.text()).not.toContain('A Suggested Article')
    expect(wrapper.find('[data-testid="research-plan-card-browse-works"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-rules"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('says No focus works on a spent plan that named none', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        spent: true,
        works: [],
        focusSuggestions: {
          books: [{ title: 'Political Economy', in_corpus: true, kind: 'book' }],
          articles: [],
        },
      },
    })
    expect(wrapper.get('[data-testid="research-plan-no-focus-works"]').text()).toContain('No focus works')
    expect(wrapper.find('[data-testid="research-plan-suggestions-body"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Political Economy')
    wrapper.unmount()
  })

  it('offers add-works and removal controls on an active plan, with confirmation', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        subQuestions: plan.subQuestions,
        concepts: plan.concepts,
        relations: plan.relations,
        works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
      },
    })
    expect(wrapper.find('[data-testid="research-plan-card-browse-works"]').exists()).toBe(true)
    const remove = wrapper.get('[data-testid="research-plan-card-remove-work"]')
    await remove.trigger('click')
    await wrapper.vm.$nextTick()
    expect(document.body.textContent).toContain('Remove this work from the plan?')
    expect(wrapper.emitted('removeWork')).toBeUndefined()
    const confirm = document.querySelector('[data-testid="research-plan-card-remove-confirm"] [data-testid="confirm-dialog-confirm"]') as HTMLElement | null
      ?? document.querySelector('[data-testid="research-plan-card-remove-confirm"] button:last-of-type') as HTMLElement
    confirm.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('removeWork')?.[0]).toEqual(['A Study of Uneven Growth'])
  })

// The reader reported a card promising a closed set of works and then a list of
// works from elsewhere in the corpus under it. A confined search cannot return
// anything but the named works, so the preview list has nothing to add.
describe('ResearchPlanCard expected sources under confinement', () => {
  const named = [{ title: 'The Wretched of the Earth', in_corpus: true }]
  const expected = [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true }]

  it('drops the search-results list when the search cannot leave the named works', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: named, scoped: true, expected } })
    expect(wrapper.find('[data-testid="research-plan-expected"]').exists()).toBe(false)
  })
})

// The reader's report: the card listed one book, then the report cited
// thirty-eight works. The fix previews what the corpus actually offers.
describe('ResearchPlanCard suggestions do not merge expect preview works', () => {
  const named = [{ title: 'The Wretched of the Earth', author: 'Frantz Fanon', year: 1961, in_corpus: true }]
  const expected = [
    { title: 'The Wretched of the Earth', in_corpus: true },
    { title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true },
    { title: 'A Hood Communist article', in_corpus: true },
  ]

  it('does not render expect preview works as suggestions', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: named, scoped: false, expected } })
    expect(wrapper.find('[data-testid="research-plan-expected-list"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('The Darker Nations')
  })

  it('shows no suggestions list when only expect works exist', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
    })
    expect(wrapper.find('[data-testid="research-plan-expected-list"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('The Darker Nations')
  })

  it('shows no suggestions list when nothing was suggested', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: named, scoped: false, expected: [] } })
    expect(wrapper.find('[data-testid="research-plan-expected-list"]').exists()).toBe(false)
  })
})

describe('ResearchPlanCard caps suggested focus works', () => {
  it('shows at most five books and five articles', () => {
    const books = Array.from({ length: 8 }, (_, i) => ({
      title: `Book ${i + 1}`, author: 'Author', year: 2000 + i, in_corpus: true, kind: 'book',
    }))
    const articles = Array.from({ length: 9 }, (_, i) => ({
      title: `Article ${i + 1}`, author: 'Writer', year: 2010 + i, in_corpus: true, kind: 'article',
    }))
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: { books, articles } },
    })
    const bookGroup = wrapper.get('[data-testid="research-plan-suggestion-books"]')
    const articleGroup = wrapper.get('[data-testid="research-plan-suggestion-articles"]')
    expect(bookGroup.findAll('[data-testid="research-plan-expected-item"]').length).toBe(5)
    expect(articleGroup.findAll('[data-testid="research-plan-expected-item"]').length).toBe(5)
    expect(bookGroup.text()).toContain('Book 5')
    expect(bookGroup.text()).not.toContain('Book 6')
    expect(articleGroup.text()).toContain('Article 5')
    expect(articleGroup.text()).not.toContain('Article 6')
  })
})

describe('ResearchPlanCard with no named works', () => {
  const suggestions = {
    books: [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true, kind: 'book' }],
    articles: [],
  }

  it('omits the redundant empty focus area and shows verified suggestions', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, concepts: [plan.concepts[1]!], works: [], scoped: false, expected: [], focusSuggestions: suggestions } })
    expect(wrapper.text()).not.toContain('No focus works')
    expect(wrapper.text()).not.toContain('about a topic rather than particular texts')
    expect(wrapper.find('[data-testid="research-plan-works"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-expected-list"]').text()).toContain('The Darker Nations')
  })
})

describe('ResearchPlanCard actor sources', () => {
  it('keeps actors out of the visible source count and shows only the work count', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        subQuestions: plan.subQuestions,
        relations: [],
        concepts: [
          { id: 'c1', term: 'Convention People\'s Party', kind: 'actor', sense: 'political party' },
          { id: 'c2', term: 'Kwame Nkrumah', kind: 'actor', sense: 'first prime minister' },
          { id: 'c3', term: 'A Study of Uneven Growth', kind: 'work', sense: 'a work' },
        ],
        works: [{ title: 'A Study of Uneven Growth', in_corpus: true }],
        scoped: false,
        expected: [],
      },
    })
    const text = wrapper.get('[data-testid="research-plan-focus-combined"]').text()
    expect(text).toContain('1 of 32 sources in this plan')
    expect(text).not.toContain('3 of 32')
    expect(wrapper.find('[data-testid="research-plan-works-people"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan"]').text()).not.toContain('Convention People\'s Party')
    expect(wrapper.get('[data-testid="research-plan"]').text()).not.toContain('Kwame Nkrumah')
  })
})

// Every section on this card is separated by an Aboreto heading. The search
// results block was a plain paragraph, so the one section that explains where
// citations come from was the only part a reader could not scan to.
describe('ResearchPlanCard merged research section heading', () => {
  it('uses the same heading component as the other sections', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        expected: [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true }],
      },
    })
    const block = wrapper.get('[data-testid="research-plan-focus-combined"]')
    const heading = block.element.parentElement?.querySelector('h3')
    expect(heading?.textContent?.trim()).toBe('Focus Works (optional)')
    expect(heading?.className).toContain('font-display')
    expect(heading?.className).toContain('uppercase')
    expect(block.exists()).toBe(true)
  })
})

describe('ResearchPlanCard exclusion controls and rules', () => {
  const suggestions = {
    books: [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true, kind: 'book' }],
    articles: [],
  }

  it('explains all three rules in a highlighted blue callout', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: suggestions },
    })
    const callout = wrapper.get('[data-testid="research-plan-rules-body"]')
    expect(callout.text()).toContain('Adding a focus work or suggestion')
    expect(callout.text()).toContain('forces it to be included')
    expect(callout.text()).toContain('Leaving a suggestion unadded')
    expect(callout.text()).toContain('not guaranteed')
    expect(callout.text()).toContain('Excluding a focus work or suggestion')
    expect(callout.text()).toContain('strictly left out')
    expect(callout.classes().some((c) => c.includes('blue'))).toBe(true)
  })

  it('marks a held work the reader picked with blue styling and a your pick badge', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'Collected Essays', kind: 'book', in_corpus: true, added_by_reader: true }],
        scoped: false,
        expected: [],
      },
    })
    const item = wrapper.get('[data-testid="research-plan-works-books"] li')
    expect(item.classes().some((c) => c.includes('blue'))).toBe(true)
    expect(item.text()).toContain('your pick')
    wrapper.unmount()
  })

  it('offers only the add control on each search result, with exclude kept for the sidebar', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: suggestions },
    })
    const add = wrapper.get('[data-testid="research-plan-expected-add"]')
    expect(add.text()).toBe('+ Focus')
    expect(wrapper.find('[data-testid="research-plan-expected-exclude"]').exists()).toBe(false)
    await add.trigger('click')
    expect(wrapper.emitted('addWork')?.[0]).toEqual(['The Darker Nations'])
    wrapper.unmount()
  })

  it('removes an already-added suggestion when its focus control is clicked again', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        focusSuggestions: suggestions,
        pendingAdded: ['The Darker Nations'],
      },
    })
    const toggle = wrapper.get('[data-testid="research-plan-expected-add"]')
    expect(toggle.text()).toBe('✓ Focus')
    await toggle.trigger('click')
    expect(wrapper.emitted('removeWork')?.[0]).toEqual(['The Darker Nations'])
    expect(wrapper.emitted('addWork')).toBeUndefined()
    wrapper.unmount()
  })

  it('colours an excluded search result red without offering an inline unexclude button', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: suggestions, pendingExcluded: ['The Darker Nations'] },
    })
    const item = wrapper.get('[data-testid="research-plan-expected-list"] li')
    expect(item.classes().some((c) => c.includes('red'))).toBe(true)
    expect(item.text()).toContain('Excluded')
    expect(wrapper.find('[data-testid="research-plan-expected-exclude"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('renders per-work why text on marked suggestions instead of a shared summary', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        focusSuggestions: {
          books: [{ title: 'A Book', in_corpus: true, why: 'This book directly covers the plan’s subject.' }],
          articles: [],
        },
      },
    })
    expect(wrapper.find('[data-testid="research-plan-focus-card-summary"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-clear-suggestions"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-work-why"]').text()).toBe('This book directly covers the plan’s subject.')
  })
})

describe('ResearchPlanCard focus and excluded sections', () => {
  it('shows focus works in deep green and excluded works in red below them only when present', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        expected: [{ title: 'An Excluded Work', in_corpus: true }],
        excludedWorks: ['An Excluded Work'],
      },
    })
    const focus = wrapper.get('[data-testid="research-plan-focus-works-section"]')
    const excluded = wrapper.get('[data-testid="research-plan-excluded-works-section"]')
    expect(focus.classes().some((c) => c.includes('emerald'))).toBe(true)
    expect(excluded.classes().some((c) => c.includes('red'))).toBe(true)
    expect(focus.element.nextElementSibling).toBe(excluded.element)
    expect(excluded.text()).toContain('An Excluded Work')
    expect(wrapper.get('[data-testid="research-plan-excluded-remove"]').exists()).toBe(true)
  })

  it('renders neither section when there is nothing to show', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, concepts: [plan.concepts[1]!], works: [], scoped: false, expected: [] },
    })
    expect(wrapper.find('[data-testid="research-plan-focus-works-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-excluded-works-section"]').exists()).toBe(false)
  })

  it('confirms before removing an excluded work', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [{ title: 'An Excluded Work', in_corpus: true }],
        excludedWorks: ['An Excluded Work'],
      },
    })
    await wrapper.get('[data-testid="research-plan-excluded-remove"]').trigger('click')
    expect(wrapper.emitted('excludeWork')).toBeUndefined()
    expect(document.body.textContent).toContain('Remove this work from the exclusions?')
    const confirm = document.querySelector('[data-testid="research-plan-card-unexclude-confirm"] [data-testid="confirm-dialog-confirm"]') as HTMLElement | null
      ?? document.querySelector('[data-testid="research-plan-card-unexclude-confirm"] button:last-of-type') as HTMLElement
    confirm.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('excludeWork')?.[0]).toEqual(['An Excluded Work'])
    wrapper.unmount()
  })
})

describe('ResearchPlanCard rules callout', () => {
  it('is collapsible and open by default', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: { books: [{ title: 'The Darker Nations', in_corpus: true, kind: 'book' }], articles: [] } },
    })
    const trigger = wrapper.get('[data-testid="research-plan-rules-trigger"]')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="research-plan-rules-body"]').exists()).toBe(true)
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })

  it('remembers a collapsed rules callout across mounts', async () => {
    const first = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: { books: [{ title: 'The Darker Nations', in_corpus: true, kind: 'book' }], articles: [] } },
    })
    await first.get('[data-testid="research-plan-rules-trigger"]').trigger('click')
    expect(localStorage.getItem('tributary.plan.rules_open')).toBe('false')
    first.unmount()

    const second = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: { books: [{ title: 'The Darker Nations', in_corpus: true, kind: 'book' }], articles: [] } },
    })
    expect(second.get('[data-testid="research-plan-rules-trigger"]').attributes('aria-expanded')).toBe('false')
    second.unmount()
  })
})

describe('ResearchPlanCard grouped sections', () => {
  it('groups all suggestions under Suggestions split into Books and Articles', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        focusSuggestions: {
          books: [{ title: 'A Suggested Book', in_corpus: true, kind: 'book' }],
          articles: [{ title: 'A Suggested Article', in_corpus: true, kind: 'article' }],
        },
      },
    })
    const suggestions = wrapper.get('[data-testid="research-plan-suggestions"]')
    expect(suggestions.get('[data-testid="research-plan-suggestions-heading"]').text()).toBe('Suggestions')
    expect(suggestions.get('[data-testid="research-plan-suggestions-subtitle"]').text()).toBe(
      'Adding focus works is optional: without them, the research agent searches the whole corpus; adding them ensures specific works are included.',
    )
    expect(suggestions.get('[data-testid="research-plan-suggestion-books"]').text()).toContain('A Suggested Book')
    expect(suggestions.get('[data-testid="research-plan-suggestion-articles"]').text()).toContain('A Suggested Article')
  })

  it('keeps the suggestions in the main transcript flow with no inner scroll area', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        focusSuggestions: {
          books: [{ title: 'A Suggested Book', in_corpus: true, kind: 'book' }],
          articles: [{ title: 'A Suggested Article', in_corpus: true, kind: 'article' }],
        },
      },
    })
    const container = wrapper.get('[data-testid="research-plan-suggestions"]')
    const body = wrapper.get('[data-testid="research-plan-suggestions-body"]')
    const header = wrapper.get('[data-testid="research-plan-focus-header"]')
    for (const el of [container, body, header]) {
      expect(el.classes().join(' ')).not.toMatch(/overflow-(y-)?(auto|scroll)|max-h-|sticky/)
    }
    wrapper.unmount()
  })

  it('renders the scoped hint with the shortened wording', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        focusOnly: true,
      },
    })
    expect(wrapper.get('[data-testid="research-plan-focus-only-hint"]').text()).toBe(
      'Searches these works and nothing else. Note that a question they do not answer will go unanswered.',
    )
  })

  it('places the focus-only scope switch inside Focus Works and emits changes', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        focusOnly: false,
      },
    })
    const scope = wrapper.get('[data-testid="research-plan-focus-scope"]')
    expect(scope.text()).toContain('Include these works')
    expect(scope.classes().some((c) => c.includes('emerald'))).toBe(false)
    const focus = wrapper.get('[data-testid="research-plan-focus-works-section"]')
    expect(focus.element.contains(scope.element)).toBe(true)
    await wrapper.get('[data-testid="research-plan-focus-only"]').trigger('click')
    expect(wrapper.emitted('update:focusOnly')?.[0]).toEqual([true])
  })

  it('renders the rules callout as one collapsible container', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [], focusSuggestions: { books: [{ title: 'The Darker Nations', in_corpus: true, kind: 'book' }], articles: [] } },
    })
    const rules = wrapper.get('[data-testid="research-plan-rules"]')
    expect(rules.classes()).toContain('border')
    const trigger = wrapper.get('[data-testid="research-plan-rules-trigger"]')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })
})

describe('ResearchPlanCard focused work highlight', () => {
  it('highlights a staged focus work green and marks its button', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        focusSuggestions: { books: [{ title: 'The Darker Nations', in_corpus: true, kind: 'book' }], articles: [] },
        pendingAdded: ['The Darker Nations'],
      },
    })
    const item = wrapper.get('[data-testid="research-plan-expected-item"]')
    expect(item.classes().some((c) => c.includes('emerald'))).toBe(true)
    expect(item.classes()).toContain('pl-11')
    const tab = wrapper.get('[data-testid="research-plan-expected-added-tab"]')
    expect(tab.text()).toBe('✓')
    expect(tab.classes()).toContain('absolute')
    const add = wrapper.get('[data-testid="research-plan-expected-add"]')
    expect(add.text()).toBe('✓ Focus')
    expect(add.attributes('aria-pressed')).toBe('true')
  })
})

describe('ResearchPlanCard locked while research runs', () => {
  it('marks the card inert and disables every control when locked', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        focusOnly: false,
        expected: [{ title: 'The Darker Nations', in_corpus: true, kind: 'article', url: 'https://example.org/a' }],
        focusSuggestions: {
          books: [{ title: 'A Recommended Book', in_corpus: true, kind: 'book', url: 'https://example.org/b.epub' }],
          articles: [],
        },
        locked: true,
      },
    })
    const root = wrapper.get('[data-testid="research-plan"]')
    expect(root.attributes('inert')).toBeDefined()
    expect(root.attributes('data-locked')).toBe('true')
    expect(wrapper.get('[data-testid="research-plan-focus-only"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="research-plan-card-remove-work"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="research-plan-card-browse-works"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="research-plan-expected-add"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="research-plan-rules-trigger"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="research-plan-work-title-link"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-work-title-download"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="research-plan-focus-only"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-card-remove-work"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-card-browse-works"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-expected-add"]').trigger('click')
    expect(wrapper.emitted('update:focusOnly')).toBeUndefined()
    expect(wrapper.emitted('removeWork')).toBeUndefined()
    expect(wrapper.emitted('browseWorks')).toBeUndefined()
    expect(wrapper.emitted('addWork')).toBeUndefined()
    expect(wrapper.emitted('excludeWork')).toBeUndefined()
    expect(wrapper.find('[data-testid="research-plan-remove-confirm"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('leaves the same controls usable when not locked', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [{ title: 'A Held Work', in_corpus: true }],
        scoped: false,
        locked: false,
      },
    })
    expect(wrapper.get('[data-testid="research-plan"]').attributes('inert')).toBeUndefined()
    expect(wrapper.get('[data-testid="research-plan-focus-only"]').attributes('disabled')).toBeUndefined()
    expect(wrapper.get('[data-testid="research-plan-card-browse-works"]').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })
})

describe('ResearchPlanCard suggestion links and downloads', () => {
  it('opens an article suggestion title in a new tab', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        focusSuggestions: {
          books: [],
          articles: [
            {
              title: 'A Linked Article',
              in_corpus: true,
              kind: 'article',
              url: 'https://example.org/article',
            },
          ],
        },
      },
    })
    const link = wrapper.get('[data-testid="research-plan-work-title-link"]')
    expect(link.element.tagName).toBe('A')
    expect(link.attributes('href')).toBe('https://example.org/article')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toBe('noopener noreferrer')
  })

  it('offers a confirmation dialog before downloading a book suggestion', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        focusSuggestions: {
          books: [
            {
              title: 'A Downloadable Book',
              author: 'A. Author',
              in_corpus: true,
              kind: 'book',
              url: 'https://example.org/book.epub',
            },
          ],
          articles: [],
        },
      },
    })
    const trigger = wrapper.get('[data-testid="research-plan-work-title-download"]')
    await trigger.trigger('click')
    await wrapper.vm.$nextTick()
    expect(document.body.textContent).toContain('Download this book?')
    wrapper.unmount()
  })
})

describe('ResearchPlanCard pending addition grouping', () => {
  it('places a pending addition into Articles when it has the article kind', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        pendingAdded: ['Yemen // The Silent War – A Divided Country'],
        workKinds: { 'yemen // the silent war – a divided country': 'article' },
      },
    })
    expect(wrapper.get('[data-testid="research-plan-works-articles"]').text()).toContain(
      'Yemen // The Silent War – A Divided Country',
    )
    expect(wrapper.find('[data-testid="research-plan-works-books"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows the search button below the suggestions and the rules in the focus header', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        expected: [],
        focusSuggestions: {
          books: [{ title: 'A Suggested Book', in_corpus: true, kind: 'book' }],
          articles: [{ title: 'A Search Article', in_corpus: true, kind: 'article' }],
        },
      },
    })
    const button = wrapper.get('[data-testid="research-plan-card-browse-works"]')
    expect(button.text()).toBe('Search for more focus works')
    const list = wrapper.get('[data-testid="research-plan-suggestions-list"]')
    expect(button.element.compareDocumentPosition(list.element) & Node.DOCUMENT_POSITION_PRECEDING).toBeTruthy()
    expect(wrapper.get('[data-testid="research-plan-suggestions-header"]').text()).not.toContain(
      'Search for more focus works',
    )
    const header = wrapper.get('[data-testid="research-plan-focus-header"]')
    expect(header.find('[data-testid="research-plan-rules"]').exists()).toBe(true)
    await button.trigger('click')
    expect(wrapper.emitted('browseWorks')).toHaveLength(1)
    wrapper.unmount()
  })
})

describe('ResearchPlanCard finished-report fold', () => {
  it('starts closed as the plan header, with the completed green checkmark', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, spent: true, collapsible: true } })
    const trigger = wrapper.get('[data-testid="research-plan-fold-trigger"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(trigger.text()).toContain('Research Plan')
    expect(trigger.text()).not.toContain('Read the plan below before anything is retrieved')
    expect(trigger.get('[data-testid="research-plan-fold-complete"]').text()).toContain(
      'This plan is complete and can no longer be modified.',
    )
    expect(trigger.classes().some((name) => name.includes('emerald'))).toBe(true)
    expect(wrapper.get('[data-testid="research-plan-fold-check"]').exists()).toBe(true)
    const fold = wrapper.get('[data-testid="research-plan-fold"]')
    expect(fold.classes()).toContain('plan-accordion')
    expect(fold.classes()).not.toContain('is-open')
    expect(fold.attributes('inert')).toBeDefined()
    wrapper.unmount()
  })

  it('opens and closes the finished plan with the same accordion motion', async () => {
    expect(planCardSource).toContain('grid-template-rows 500ms ease-in-out')
    expect(planCardSource).toContain('opacity 500ms ease-in-out')
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, spent: true, collapsible: true } })
    const fold = wrapper.get('[data-testid="research-plan-fold"]')
    expect(fold.classes()).toContain('plan-accordion')
    expect(fold.classes()).not.toContain('is-open')
    await wrapper.get('[data-testid="research-plan-fold-trigger"]').trigger('click')
    expect(fold.classes()).toContain('is-open')
    await wrapper.get('[data-testid="research-plan-fold-trigger"]').trigger('click')
    expect(fold.classes()).not.toContain('is-open')
    wrapper.unmount()
  })

  it('keeps the header green when open and leaves the plan body unpainted', async () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, spent: true, collapsible: true } })
    const trigger = wrapper.get('[data-testid="research-plan-fold-trigger"]')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(trigger.classes().some((name) => name.includes('emerald'))).toBe(true)
    expect(trigger.classes()).toContain('is-open')
    expect(trigger.classes()).toContain('border')
    expect(planCardSource).toContain('border-bottom-left-radius 500ms ease-in-out')
    expect(planCardSource).toContain('border-bottom-right-radius 500ms ease-in-out')
    expect(planCardSource).toMatch(/\.plan-fold-header\.is-open\s*\{[^}]*border-bottom-left-radius:\s*0/)
    expect(planCardSource).toMatch(/\.plan-fold-header\.is-open\s*\{[^}]*border-bottom-right-radius:\s*0/)
    expect(wrapper.get('[data-testid="research-plan-fold"]').classes()).toContain('is-open')
    const body = wrapper.get('[data-testid="research-plan-fold-body"]')
    expect(body.classes().some((name) => name.includes('emerald'))).toBe(false)
    expect(body.get('[data-testid="research-plan-questions"]').text()).toContain(
      'Which chapters describe the colonial economy?',
    )
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(wrapper.get('[data-testid="research-plan-fold"]').classes()).not.toContain('is-open')
    wrapper.unmount()
  })

  it('does not fold a plan that is still waiting for review', () => {
    const wrapper = mount(ResearchPlanCard, { props: plan })
    expect(wrapper.find('[data-testid="research-plan-fold-trigger"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-plan-fold-complete"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Read the plan below before anything is retrieved')
    expect(wrapper.get('[data-testid="research-plan-questions"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('leaves a spent plan open when the running flow already collapsed it', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, spent: true } })
    expect(wrapper.find('[data-testid="research-plan-fold-trigger"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-questions"]').exists()).toBe(true)
    wrapper.unmount()
  })
})
