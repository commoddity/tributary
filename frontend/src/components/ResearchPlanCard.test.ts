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
    const block = wrapper.get('[data-testid="research-plan-expected-list"]')
    const text = block.text()
    expect(text).toContain('The Darker Nations')
    expect(text).toContain('A Hood Communist article')
    expect(block.findAll('li')).toHaveLength(2)
  })

  it('shows the merged section for a survey plan that names no works', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
    })
    expect(wrapper.find('[data-testid="research-plan-suggestions"]').exists()).toBe(true)
  })

  it('shows no expected list when the preview found nothing', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: named, scoped: false, expected: [] } })
    expect(wrapper.find('[data-testid="research-plan-expected-list"]').exists()).toBe(false)
  })
})

describe('ResearchPlanCard with no named works', () => {
  const preview = [
    { title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true },
    { title: 'Economic Development', author: 'A. Writer', year: 2022, in_corpus: true },
  ]

  it('omits the redundant empty focus area and shows the merged research list', () => {
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: [], scoped: false, expected: preview } })
    expect(wrapper.text()).not.toContain('No focus works')
    expect(wrapper.text()).not.toContain('about a topic rather than particular texts')
    expect(wrapper.find('[data-testid="research-plan-works"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-expected-list"]').text()).toContain('The Darker Nations')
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
    expect(heading?.textContent?.trim()).toBe('Focus Works')
    expect(heading?.className).toContain('font-display')
    expect(heading?.className).toContain('uppercase')
    expect(block.exists()).toBe(true)
  })
})

describe('ResearchPlanCard exclusion controls and rules', () => {
  const expected = [{ title: 'The Darker Nations', author: 'Vijay Prashad', year: 2007, in_corpus: true }]

  it('explains all three rules in a highlighted blue callout', () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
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

  it('offers add and exclude controls on each search result with exclusion confirmation', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected },
    })
    const add = wrapper.get('[data-testid="research-plan-expected-add"]')
    const exclude = wrapper.get('[data-testid="research-plan-expected-exclude"]')
    expect(add.text()).toBe('+ Focus')
    expect(exclude.text()).toBe('− Exclude')
    await add.trigger('click')
    await exclude.trigger('click')
    expect(wrapper.emitted('addWork')?.[0]).toEqual(['The Darker Nations'])
    expect(wrapper.emitted('excludeWork')).toBeUndefined()
    expect(document.body.textContent).toContain('Exclude this work from the research?')
    expect(document.body.textContent).toContain('will not be searched or cited')
    const confirm = document.querySelector('[data-testid="research-plan-card-exclude-confirm"] [data-testid="confirm-dialog-confirm"]') as HTMLElement | null
      ?? document.querySelector('[data-testid="research-plan-card-exclude-confirm"] button:last-of-type') as HTMLElement
    confirm.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('excludeWork')?.[0]).toEqual(['The Darker Nations'])
    wrapper.unmount()
  })

  it('colours an excluded search result red and confirms removing the exclusion', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected, pendingExcluded: ['The Darker Nations'] },
    })
    const item = wrapper.get('[data-testid="research-plan-expected-list"] li')
    expect(item.classes().some((c) => c.includes('red'))).toBe(true)
    expect(item.text()).toContain('Excluded')
    const exclude = wrapper.get('[data-testid="research-plan-expected-exclude"]')
    expect(exclude.text()).toBe('✕ Excluded')
    await exclude.trigger('click')
    expect(wrapper.emitted('excludeWork')).toBeUndefined()
    expect(document.body.textContent).toContain('Remove this work from the exclusions?')
    const confirm = document.querySelector('[data-testid="research-plan-card-unexclude-confirm"] [data-testid="confirm-dialog-confirm"]') as HTMLElement | null
      ?? document.querySelector('[data-testid="research-plan-card-unexclude-confirm"] button:last-of-type') as HTMLElement
    confirm.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('excludeWork')?.[0]).toEqual(['The Darker Nations'])
    wrapper.unmount()
  })

  it('renders suggested works summary as bullet points in a bordered box without a Clear button', async () => {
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
    expect(wrapper.find('[data-testid="research-plan-clear-suggestions"]').exists()).toBe(false)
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
    const wrapper = mount(ResearchPlanCard, { props: { ...plan, works: [], scoped: false, expected: [] } })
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
      props: { ...plan, works: [], scoped: false, expected: [{ title: 'The Darker Nations', in_corpus: true }] },
    })
    const trigger = wrapper.get('[data-testid="research-plan-rules-trigger"]')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="research-plan-rules-body"]').exists()).toBe(true)
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })

  it('remembers a collapsed rules callout across mounts', async () => {
    const first = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [{ title: 'The Darker Nations', in_corpus: true }] },
    })
    await first.get('[data-testid="research-plan-rules-trigger"]').trigger('click')
    expect(localStorage.getItem('tributary.plan.rules_open')).toBe('false')
    first.unmount()

    const second = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [{ title: 'The Darker Nations', in_corpus: true }] },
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
        expected: [
          { title: 'A Search Book', in_corpus: true, kind: 'book' },
          { title: 'A Search Article', in_corpus: true, kind: 'article' },
        ],
        focusSuggestions: {
          books: [{ title: 'A Suggested Book', in_corpus: true, kind: 'book' }],
          articles: [{ title: 'A Suggested Article', in_corpus: true, kind: 'article' }],
        },
      },
    })
    const suggestions = wrapper.get('[data-testid="research-plan-suggestions"]')
    expect(suggestions.get('[data-testid="research-plan-suggestions-heading"]').text()).toBe('Suggestions')
    expect(suggestions.get('[data-testid="research-plan-suggestions-subtitle"]').text()).toBe(
      'To search the entire corpus for focus works',
    )
    expect(suggestions.get('[data-testid="research-plan-suggestion-books"]').text()).toContain('A Suggested Book')
    expect(suggestions.get('[data-testid="research-plan-suggestion-books"]').text()).toContain('A Search Book')
    expect(suggestions.get('[data-testid="research-plan-suggestion-articles"]').text()).toContain('A Suggested Article')
    expect(suggestions.get('[data-testid="research-plan-suggestion-articles"]').text()).toContain('A Search Article')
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
    await wrapper.get('[data-testid="research-plan-focus-only"]').trigger('click')
    expect(wrapper.emitted('update:focusOnly')?.[0]).toEqual([true])
  })

  it('renders the rules callout as one collapsible container', async () => {
    const wrapper = mount(ResearchPlanCard, {
      props: { ...plan, works: [], scoped: false, expected: [{ title: 'The Darker Nations', in_corpus: true }] },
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
        expected: [{ title: 'The Darker Nations', in_corpus: true }],
        pendingAdded: ['The Darker Nations'],
      },
    })
    const item = wrapper.get('[data-testid="research-plan-expected-item"]')
    expect(item.classes().some((c) => c.includes('emerald'))).toBe(true)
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
    expect(wrapper.get('[data-testid="research-plan-expected-exclude"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="research-plan-rules-trigger"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="research-plan-work-title-link"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan-work-title-download"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="research-plan-focus-only"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-card-remove-work"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-card-browse-works"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-expected-add"]').trigger('click')
    await wrapper.get('[data-testid="research-plan-expected-exclude"]').trigger('click')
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
        expected: [
          {
            title: 'A Linked Article',
            in_corpus: true,
            kind: 'article',
            url: 'https://example.org/article',
          },
        ],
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
