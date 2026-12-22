// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'

// The card renders the plan diagram, whose renderer observes its width with a
// ResizeObserver that jsdom does not implement.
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
    const wrapper = mount(ResearchPlanCard, { props: plan })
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
    const wrapper = mount(ResearchPlanCard, { props: plan })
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
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works, scoped: false } })
    expect(wrapper.text()).toContain('read as well as the corpus')
    expect(wrapper.text()).not.toContain('reads only these works')
  })

  it('admits when the reader asked for only these works and did not get them', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works, scoped: false, focusOnly: true } })
    expect(wrapper.text()).toContain('the library does not hold them all')
    expect(wrapper.text()).not.toContain('reads only these works')
  })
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
    expect(block.findAll('[data-testid="research-plan-expected-list"] li')).toHaveLength(2)
  })

  it('shows the section for a survey plan that names no works', () => {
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

describe('ResearchPlanCard with no named works', () => {
  const preview = [
    { title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true },
    { title: 'Economic Development', author: 'A. Writer', year: 2022, in_corpus: true },
  ]

  it('says the whole library is the subject instead of promising a list', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: [], scoped: false, expected: preview } })
    const text = wrapper.text()
    expect(text).toContain('No focus works')
    expect(text).toContain('about a topic rather than particular texts')
    expect(text).not.toContain('Starting points.')
  })

  it('renders no empty sources list', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: [], scoped: false, expected: preview } })
    expect(wrapper.find('[data-testid="research-plan-works"]').exists()).toBe(false)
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
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('uppercase')
  })
})

describe('ResearchPlanCard exclusion controls and rules', () => {
  const expected = [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true }]

  it('explains all three rules in a highlighted blue callout', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
    })
    const callout = wrapper.get('[data-testid="research-plan-rules-callout"]')
    expect(callout.text()).toContain('Adding a focus work or search result')
    expect(callout.text()).toContain('forces it to be included')
    expect(callout.text()).toContain('Leaving a search result unadded')
    expect(callout.text()).toContain('not guaranteed')
    expect(callout.text()).toContain('Excluding a focus work or search result')
    expect(callout.text()).toContain('left out of the research')
    expect(callout.classes().some((c) => c.includes('blue'))).toBe(true)
  })

  it('offers add and exclude controls on each search result and emits them', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
    })
    const add = wrapper.get('[data-testid="research-plan-expected-add"]')
    const exclude = wrapper.get('[data-testid="research-plan-expected-exclude"]')
    expect(add.text()).toBe('+ Add')
    expect(exclude.text()).toBe('− Exclude')
    await add.trigger('click')
    await exclude.trigger('click')
    expect(wrapper.emitted('addWork')?.[0]).toEqual(['The Darker Nations'])
    expect(wrapper.emitted('excludeWork')?.[0]).toEqual(['The Darker Nations'])
  })

  it('colours an excluded search result yellow and lets the reader unexclude it', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected, pendingExcluded: ['The Darker Nations'] },
    })
    const item = wrapper.get('[data-testid="research-plan-expected-list"] li')
    expect(item.classes().some((c) => c.includes('amber'))).toBe(true)
    expect(item.text()).toContain('Excluded')
    const exclude = wrapper.get('[data-testid="research-plan-expected-exclude"]')
    expect(exclude.text()).toBe('✕ Excluded')
    await exclude.trigger('click')
    expect(wrapper.emitted('excludeWork')?.[0]).toEqual(['The Darker Nations'])
  })

  it('renders suggested works summary as bullet points in a bordered box and offers Clear', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: {
        ...plan,
        works: [],
        scoped: false,
        focusSuggestions: {
          books: [{ title: 'A Book', in_corpus: true }],
          articles: [],
          summary: 'First point.\nSecond point.',
        },
      },
    })
    const box = wrapper.get('[data-testid="research-plan-focus-card-summary"]')
    expect(box.classes()).toContain('border')
    const items = box.findAll('li')
    expect(items.map((item) => item.text())).toEqual(['First point.', 'Second point.'])
    await wrapper.get('[data-testid="research-plan-clear-suggestions"]').trigger('click')
    expect(wrapper.emitted('clearSuggestions')).toHaveLength(1)
  })
})
