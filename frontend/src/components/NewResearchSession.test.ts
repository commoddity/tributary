// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'

import NewResearchSession from './NewResearchSession.vue'
import type { SuggestionPools } from '@/lib/research'

// The panel's open state persists, so one test's closed panel would open the next one shut.
beforeEach(() => localStorage.clear())

const survey = [
  'How did enclosure change land tenure in the eighteenth century?',
  'Where do the sources disagree about the cause of the famine?',
  'What did the poor law do to rural wages, and why?',
  'How did the grain trade change after the repeal?',
  'What did the tithe commute do to smallholders?',
  'Where did the commons survive longest, and why?',
  'How did rent arrears track the harvest years?',
]

const compare = [
  {
    question: 'Which account leaves out the years the other covers?',
    works: [
      { title: 'The Social Cancer', authors: ['J. Rizal'], year: 1912, kind: 'book' },
      { title: 'The Underdogs', authors: ['M. Azuela'], year: 1915, kind: 'book' },
    ],
  },
  {
    question: 'What does the reply overturn, and what does it keep?',
    works: [
      { title: 'Sadhana', authors: ['R. Tagore'], year: 1916, kind: 'article' },
      { title: 'Nationalism', authors: ['R. Tagore'], year: 1917, kind: 'article' },
    ],
  },
  {
    question: 'What does the second assume about property?',
    works: [
      { title: 'The Underdogs', authors: ['M. Azuela'], year: 1915, kind: 'book' },
      { title: 'Sadhana', authors: ['R. Tagore'], year: 1916, kind: 'article' },
    ],
  },
  {
    question: 'Where do the two accounts of the reform diverge?',
    works: [
      { title: 'Nationalism', authors: ['R. Tagore'], year: 1917, kind: 'article' },
      { title: 'The Social Cancer', authors: ['J. Rizal'], year: 1912, kind: 'book' },
    ],
  },
]

const retrieval = [
  'How did the river valley change after the dam?',
  'What did the new reservoir change for farmers?',
  'Why did the fish return to the upper reaches?',
  'Which towns grew fastest along the canal?',
  'How did the irrigation districts settle their water rights?',
  'What changed for the fishermen after the sluice was built?',
]

const pools: SuggestionPools = {
  'literature-review': survey.map((question) => ({ question })),
  'compare-sources': compare,
  'simple-retrieval': retrieval.map((question) => ({ question })),
}

function mountSession(overrides: Partial<{
  pools: SuggestionPools
  counts: { documents: number; books: number; articles: number }
  blurbs: Record<string, string>
  selectedQuestion: string
}> = {}) {
  return mount(NewResearchSession, { props: { pools, ...overrides } })
}

function bubbleTexts(wrapper: ReturnType<typeof mountSession>): string[] {
  return wrapper.findAll('[data-testid="suggestion-bubble"]')
    .map((bubble) => bubble.find('span').text())
}

function bubbleCaptions(wrapper: ReturnType<typeof mountSession>): string[] {
  return wrapper.findAll('[data-testid="suggestion-caption"]').map((caption) => caption.text())
}

describe('NewResearchSession', () => {
  it('names the screen in the display face, 60% larger than a label', () => {
    const wrapper = mountSession()
    const root = wrapper.get('[data-testid="new-research-session"]')
    expect(root.text()).toContain('Start a new research session')
    const heading = root.findAll('p')[0]!
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('text-[1.2rem]')
    wrapper.unmount()
  })

  it('separates the title and the explanation with feathered rules', () => {
    const wrapper = mountSession()
    for (const id of ['rule-heading', 'rule-explanation']) {
      const rule = wrapper.get(`[data-testid="${id}"]`)
      expect(rule.classes()).toContain('feathered-rule')
      expect(rule.classes()).toContain('h-px')
      expect(rule.attributes('aria-hidden')).toBe('true')
    }
    wrapper.unmount()
  })

  it('counts the library in works, books and articles', () => {
    const wrapper = mountSession({ counts: { documents: 4576, books: 312, articles: 4264 } })
    const banner = wrapper.get('[data-testid="corpus-counter"]')
    expect(banner.text()).toContain('4,576 works')
    expect(banner.text()).toContain('312 books')
    expect(banner.text()).toContain('4,264 articles')
    wrapper.unmount()
  })

  it('says one work in the singular', () => {
    const wrapper = mountSession({ counts: { documents: 1, books: 1, articles: 0 } })
    expect(wrapper.get('[data-testid="corpus-counter"]').text()).toBe('Corpus Size: 1 work · 1 book')
    wrapper.unmount()
  })

  it('draws no banner without counts', () => {
    const without = mountSession().get('[data-testid="corpus-counter"]')
    expect(without.text().trim()).toBe('')
    expect(without.text()).not.toMatch(/\d/)

    const zero = mountSession({ counts: { documents: 0, books: 0, articles: 0 } })
    const banner = zero.get('[data-testid="corpus-counter"]')
    expect(banner.text().trim()).toBe('')
    zero.unmount()
  })

  it('draws the examples from whichever method actually has a pool', () => {
    const wrapper = mountSession({ pools: { 'build-a-timeline': [{ question: 'How did the timeline run?' }] } })
    const panel = wrapper.get('[data-testid="examples-panel"]')
    expect(panel.text()).toContain('How did the timeline run?')
    expect(wrapper.findAll('[data-testid="suggestion-bubble"]').length).toBeGreaterThan(0)
  })

  it('draws no examples panel when no method has a pool', () => {
    const wrapper = mountSession({ pools: {} })
    expect(wrapper.find('[data-testid="examples-panel"]').exists()).toBe(false)
  })

  it('puts the prompt under the examples, below its own rule and heading', () => {
    const wrapper = mount(NewResearchSession, {
      props: { pools },
      slots: { prompt: '<input data-testid="slot-prompt" />' },
    })
    const prompt = wrapper.get('[data-testid="slot-prompt"]')
    const panel = wrapper.get('[data-testid="examples-panel"]')
    expect(panel.element.compareDocumentPosition(prompt.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(wrapper.find('[data-testid="rule-prompt"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('What do you want to learn about?')
    wrapper.unmount()
  })

  it('spaces the sections apart', () => {
    const wrapper = mountSession()
    expect(wrapper.get('[data-testid="new-research-session"]').classes()).toContain('gap-4')
    wrapper.unmount()
  })

  it('boxes the examples on an off-colour surface that is open by default', () => {
    const wrapper = mountSession()
    const panel = wrapper.get('[data-testid="examples-panel"]')
    expect(panel.classes()).toContain('border')
    expect(panel.classes().some((c) => c.startsWith('bg-muted'))).toBe(true)
    const toggle = wrapper.get('[data-testid="examples-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(bubbleTexts(wrapper).length).toBeGreaterThan(0)
    wrapper.unmount()
  })

  it('wears the prompt box\'s own border and corner radius', () => {
    const wrapper = mountSession()
    const panel = wrapper.get('[data-testid="examples-panel"]')
    const edges = panel.classes().filter((c) => c.startsWith('rounded-') || c.startsWith('border-'))
    expect(edges.sort()).toEqual(['border-input', 'rounded-lg'])
    wrapper.unmount()
  })

  it('wears the header as an off-colour stripe closed by a bottom border', () => {
    const wrapper = mountSession()
    const toggle = wrapper.get('[data-testid="examples-toggle"]')
    expect(toggle.classes().some((c) => c.startsWith('bg-muted'))).toBe(true)
    expect(toggle.classes()).toContain('border-b')
    expect(toggle.classes()).toContain('border-border')
    expect(toggle.classes()).toContain('justify-center')
    wrapper.unmount()
  })

  it('drops the header\'s bottom border when closed, so the stripe is one solid surface', async () => {
    const wrapper = mountSession()
    const toggle = () => wrapper.get('[data-testid="examples-toggle"]')
    expect(toggle().classes()).toContain('border-border')

    await toggle().trigger('click')
    expect(toggle().classes()).toContain('border-transparent')
    expect(toggle().classes()).not.toContain('border-border')
    wrapper.unmount()
  })

  it('narrows the closed panel to the prompt box\'s measure and animates the change', async () => {
    const wrapper = mountSession()
    const panel = () => wrapper.get('[data-testid="examples-panel"]')
    expect(panel().classes()).toContain('max-w-6xl')
    expect(panel().classes()).toContain('mx-auto')
    expect(panel().classes().join(' ')).toContain('transition-[max-width')

    await wrapper.get('[data-testid="examples-toggle"]').trigger('click')
    expect(panel().classes()).toContain('max-w-2xl')
    expect(panel().classes()).not.toContain('max-w-6xl')
    wrapper.unmount()
  })

  it('keeps the prompt box\'s border when closed, so the stripe is the same kind of box', async () => {
    const wrapper = mountSession()
    const panel = () => wrapper.get('[data-testid="examples-panel"]')
    expect(panel().classes()).toContain('border-input')

    await wrapper.get('[data-testid="examples-toggle"]').trigger('click')
    expect(panel().classes()).toContain('border-input')
    expect(panel().classes()).toContain('rounded-lg')
    expect(panel().classes()).not.toContain('border-transparent')
    wrapper.unmount()
  })

  it('collapses the body\'s padding with its height, so no band survives under the stripe', async () => {
    const wrapper = mountSession()
    const inner = () => wrapper.get('#examples-body').get('div')
    expect(inner().classes()).toContain('py-2')

    await wrapper.get('[data-testid="examples-toggle"]').trigger('click')
    expect(inner().classes()).toContain('py-0')
    expect(inner().classes()).not.toContain('py-2')
    wrapper.unmount()
  })

  it('asks for the display face on the header, which a button would otherwise be denied', () => {
    const wrapper = mountSession()
    const toggle = wrapper.get('[data-testid="examples-toggle"]')
    expect(toggle.attributes('data-display-face')).toBeDefined()
    wrapper.unmount()
  })

  it('centres the control, the blurb and the bubbles in the panel', () => {
    const wrapper = mountSession({ blurbs: { 'literature-review': 'Survey the range of positions.' } })
    const body = wrapper.get('#examples-body')
    expect(body.classes()).toContain('grid')
    expect(body.get('div').classes()).toContain('items-center')
    const row = wrapper.get('[data-testid="example-methods"]').element.parentElement!
    expect(row.className).toContain('justify-center')
    expect(wrapper.get('[data-testid="example-blurb"]').classes()).toContain('text-center')
    wrapper.unmount()
  })

  it('states the chosen method\'s own sentence under the control', async () => {
    const wrapper = mountSession({
      blurbs: {
        'simple-retrieval': 'Answer directly from the corpus.',
        'literature-review': 'Survey the range of positions.',
        'compare-sources': 'Set two or more sources beside each other on one question.',
      },
    })
    const blurb = () => wrapper.get('[data-testid="example-blurb"]').text()
    expect(blurb()).toBe('Survey the range of positions.')

    await wrapper.get('[data-testid="example-method-simple-retrieval"]').trigger('click')
    expect(blurb()).toBe('Answer directly from the corpus.')

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    expect(blurb()).toBe('Set two or more sources beside each other on one question.')
    wrapper.unmount()
  })

  it('tints each segment in its own method\'s colour, and only the chosen one is filled', async () => {
    const wrapper = mountSession()
    const survey = wrapper.get('[data-testid="example-method-literature-review"]')
    const compare = wrapper.get('[data-testid="example-method-compare-sources"]')

    expect(survey.attributes('style')).toContain('--method-survey-text')
    expect(survey.attributes('style')).not.toContain('--method-compare')
    expect(compare.attributes('style')).toContain('--method-compare-text')

    await compare.trigger('click')
    expect(compare.attributes('style')).toContain('background: var(--method-compare)')
    expect(survey.attributes('style')).not.toContain('background: var(--method-survey)')
    wrapper.unmount()
  })

  it('puts the examples away when the header is pressed, and back when it is pressed again', async () => {
    const wrapper = mountSession()
    const toggle = wrapper.get('[data-testid="examples-toggle"]')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    wrapper.unmount()
  })

  it('remembers a panel that was put away, so the next visit keeps it shut', async () => {
    const first = mountSession()
    await first.get('[data-testid="examples-toggle"]').trigger('click')
    expect(localStorage.getItem('tributary.examples_open')).toBe('false')
    first.unmount()

    const second = mountSession()
    expect(second.get('[data-testid="examples-toggle"]').attributes('aria-expanded')).toBe('false')
    expect(second.get('[data-testid="examples-panel"]').classes()).toContain('max-w-2xl')
    second.unmount()
  })

  it('remembers a panel that was opened again, not only that it was closed once', async () => {
    const first = mountSession()
    const toggle = () => first.get('[data-testid="examples-toggle"]')
    await toggle().trigger('click')
    await toggle().trigger('click')
    expect(localStorage.getItem('tributary.examples_open')).toBe('true')
    first.unmount()

    const second = mountSession()
    expect(second.get('[data-testid="examples-toggle"]').attributes('aria-expanded')).toBe('true')
    second.unmount()
  })

  it('opens a section nothing has been remembered about, and on storage it cannot read', () => {
    expect(mountSession().get('[data-testid="examples-toggle"]').attributes('aria-expanded')).toBe('true')

    const read = Storage.prototype.getItem
    Storage.prototype.getItem = () => {
      throw new Error('storage disabled')
    }
    try {
      const wrapper = mountSession()
      expect(wrapper.get('[data-testid="examples-toggle"]').attributes('aria-expanded')).toBe('true')
      wrapper.unmount()
    } finally {
      Storage.prototype.getItem = read
    }
  })

  it('draws no examples section when no method has a pool', () => {
    const wrapper = mountSession({ pools: {} })
    expect(wrapper.find('[data-testid="examples-panel"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('What do you want to learn about?')
    wrapper.unmount()
  })

  it('labels the control with what it chooses', () => {
    const wrapper = mountSession()
    const label = wrapper.get('[data-testid="example-methods-label"]')
    expect(label.text()).toBe('Choose a research method')
    const control = wrapper.get('[data-testid="example-methods"]')
    expect(label.element.compareDocumentPosition(control.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    wrapper.unmount()
  })

  it('holds its own width, so putting the examples away cannot shrink the prompt', () => {
    const wrapper = mountSession()
    const root = wrapper.get('[data-testid="new-research-session"]')
    expect(root.classes()).toContain('w-full')
    expect(root.classes()).toContain('flex-col')
    wrapper.unmount()
  })

  it('closes the body by animating its height rather than hiding it outright', async () => {
    const wrapper = mountSession()
    const body = () => wrapper.get('#examples-body')
    expect(body().classes()).toContain('grid-rows-[1fr]')
    expect(body().classes().join(' ')).toContain('transition-[grid-template-rows]')

    await wrapper.get('[data-testid="examples-toggle"]').trigger('click')
    expect(body().classes()).toContain('grid-rows-[0fr]')
    expect(body().attributes('style') ?? '').not.toContain('display: none')
    wrapper.unmount()
  })

  it('holds every rule to the prompt box\'s measure', () => {
    const wrapper = mountSession()
    const promptArea = wrapper.get('[data-testid="prompt-area"]')
    const measure = (el: typeof promptArea) => el.classes().filter((c) => c.startsWith('max-w-'))
    for (const id of ['rule-heading', 'rule-explanation', 'rule-prompt']) {
      const rule = wrapper.get(`[data-testid="${id}"]`)
      expect(measure(rule), `${id} must bound the content column, not the bubble row`).toEqual(measure(promptArea))
    }
    wrapper.unmount()
  })

  it('leaves equal space above and below the examples, so neither rule sits closer', () => {
    const wrapper = mountSession()
    const root = wrapper.get('[data-testid="new-research-session"]')
    for (const id of ['rule-explanation', 'rule-prompt']) {
      const margins = wrapper.get(`[data-testid="${id}"]`).classes()
        .filter((c) => /^-?m[trblxy]?-|^-?(mt|mb|my)-/.test(c))
      expect(margins, `${id} carries ${margins.join(' ')} beside the panel's own gap`).toEqual([])
    }
    expect(root.classes()).toContain('gap-4')
    wrapper.unmount()
  })

  it('offers the four methods as one control, with Literature Review selected by default', () => {
    const wrapper = mountSession()
    const segments = wrapper.findAll('[data-testid^="example-method-"]')
    expect(segments.map((segment) => segment.text())).toEqual([
      'Simple Retrieval',
      'Literature Review',
      'Compare Sources',
      'Build A Timeline',
    ])
    expect(wrapper.get('[data-testid="example-method-literature-review"]').attributes('aria-checked')).toBe('true')
    wrapper.unmount()
  })

  it('disables the segment of a method whose pool is not written yet', () => {
    const wrapper = mountSession({ pools: { 'literature-review': pools['literature-review']! } })
    const timeline = wrapper.get('[data-testid="example-method-build-a-timeline"]')
    expect(timeline.attributes('disabled')).toBeDefined()
    expect(timeline.attributes('title')).toContain('still being written')
    wrapper.unmount()
  })

  it('offers the simple-retrieval segment and redraws it on a repeat click', async () => {
    const wrapper = mountSession()
    await wrapper.get('[data-testid="example-method-simple-retrieval"]').trigger('click')
    const first = bubbleTexts(wrapper)
    expect(first.length).toBe(3)

    await wrapper.get('[data-testid="example-method-simple-retrieval"]').trigger('click')
    const second = bubbleTexts(wrapper)
    expect(second.length).toBe(3)
    for (const question of second) {
      expect(first).not.toContain(question)
      expect(retrieval).toContain(question)
    }
    wrapper.unmount()
  })

  it('changes the examples to the method that is chosen', async () => {
    const wrapper = mountSession()
    const before = bubbleTexts(wrapper)
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    const after = bubbleTexts(wrapper)
    expect(after.length).toBe(3)
    expect(after).not.toEqual(before)
    for (const question of after) {
      expect(compare.map((item) => item.question)).toContain(question)
    }
    wrapper.unmount()
  })

  it('keeps each method its own three, so returning shows the same ones', async () => {
    const wrapper = mountSession()
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    const compareThree = bubbleTexts(wrapper)

    await wrapper.get('[data-testid="example-method-literature-review"]').trigger('click')
    expect(bubbleTexts(wrapper)).not.toEqual(compareThree)

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    expect(bubbleTexts(wrapper)).toEqual(compareThree)
    wrapper.unmount()
  })

  it('draws three fresh examples when the active method is clicked again', async () => {
    const wrapper = mountSession()
    const first = bubbleTexts(wrapper)

    await wrapper.get('[data-testid="example-method-literature-review"]').trigger('click')
    const second = bubbleTexts(wrapper)

    expect(second.length).toBe(3)
    for (const question of second) {
      expect(first).not.toContain(question)
      expect(survey).toContain(question)
    }
    expect(new Set(second).size).toBe(3)
    wrapper.unmount()
  })

  it('holds the bubbles at a fixed height so a longer question cannot move the composer', () => {
    const wrapper = mountSession()
    const row = wrapper.get('[data-testid="suggestion-bubbles"]')
    expect(row.classes()).toContain('sm:h-28')
    for (const bubble of wrapper.findAll('[data-testid="suggestion-bubble"]')) {
      expect(bubble.classes()).toContain('px-4')
      expect(bubble.classes()).toContain('py-3')
      expect(bubble.attributes('title')).toBe(bubble.text())
    }
    wrapper.unmount()
  })

  it('clamps a long question inside the bubble padding rather than against its border', () => {
    const wrapper = mountSession()
    for (const bubble of wrapper.findAll('[data-testid="suggestion-bubble"]')) {
      const clamped = bubble.find('span')
      expect(clamped.exists()).toBe(true)
      expect(clamped.classes()).toContain('line-clamp-4')
      expect(clamped.text()).toBe(bubble.text())
    }
    wrapper.unmount()
  })

  it('holds the description to the prompt box\'s own measure, so both columns line up', () => {
    const wrapper = mount(NewResearchSession, {
      props: { pools },
      slots: { prompt: '<div />' },
    })
    const block = wrapper.get('[data-testid="description-block"]')
    const promptArea = wrapper.get('[data-testid="prompt-area"]')
    const measure = (el: typeof block) => el.classes().filter((c) => c.startsWith('max-w-'))
    expect(measure(block)).toEqual(['max-w-2xl'])
    expect(measure(promptArea), 'the copy and the box cannot share a column from two measures').toEqual(
      measure(block),
    )
    expect(block.classes()).toContain('mx-auto')
    wrapper.unmount()
  })

  it('wraps the copy at the box\'s edge rather than balancing it inside', () => {
    const wrapper = mountSession()
    const block = wrapper.get('[data-testid="description-block"]')
    expect(block.classes()).not.toContain('text-balance')
    wrapper.unmount()
  })

  it('holds the method sentence to one clamped line, so its height cannot vary', async () => {
    const wrapper = mountSession({ blurbs: { 'compare-sources': 'Set two sources beside each other.' } })
    const line = () => wrapper.get('[data-testid="example-blurb"]')
    expect(line().classes()).toContain('min-h-[1.125rem]')
    expect(line().text()).toBe('')

    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    expect(line().classes()).toContain('min-h-[1.125rem]')
    expect(line().text()).toBe('Set two sources beside each other.')
    wrapper.unmount()
  })

  it('keeps the same gap around the method sentence as around the control\'s label', () => {
    const wrapper = mountSession({ blurbs: { 'compare-sources': 'Set two sources beside each other.' } })
    const line = wrapper.get('[data-testid="example-blurb"]')
    const label = wrapper.get('[data-testid="example-methods-label"]')
    expect(line.classes()).toContain('py-[3px]')
    expect(line.classes()).toContain('leading-none')
    expect(label.classes()).not.toContain('h-8')
    expect(line.find('span').classes()).toContain('line-clamp-1')
    expect(line.attributes('title')).toBeDefined()
    wrapper.unmount()
  })

  it('emits the method when a segment is chosen and stages on a question click', async () => {
    const wrapper = mountSession()
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    expect(wrapper.emitted('method')?.[0]?.[0]).toBe('compare-sources')
    expect(wrapper.emitted('stage')).toBeUndefined()

    await wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.trigger('click')
    expect(wrapper.emitted('stage')?.[0]?.[1]).toBe('compare-sources')
    wrapper.unmount()
  })

  it('offers no shuffle control', () => {
    const wrapper = mountSession()
    expect(wrapper.find('[data-testid="example-reshuffle"]').exists()).toBe(false)
    expect(wrapper.text().toLowerCase()).not.toContain('shuffle')
    wrapper.unmount()
  })

  it('shows no show-or-hide label beside the header', () => {
    const wrapper = mountSession()
    const text = wrapper.get('[data-testid="examples-toggle"]').text()
    expect(text).toBe('Example questions')
    wrapper.unmount()
  })

  it('captions each comparison with both works by author and year', () => {
    const wrapper = mountSession({
      pools: {
        'compare-sources': [{
          question: 'Is the fault in the crisis or in the response?',
          works: [
            { title: 'The Social Cancer', authors: ['J. Rizal'], year: 1912, kind: 'book' },
            { title: 'The Underdogs', authors: ['M. Azuela'], year: 1915, kind: 'book' },
          ],
        }],
      },
    })
    expect(bubbleCaptions(wrapper)).toEqual(['Rizal 1912 · Azuela 1915'])
    wrapper.unmount()
  })

  it('names both works in full, with their authors, in the tooltip', async () => {
    const wrapper = mountSession({
      pools: {
        'compare-sources': [{
          question: 'Is the fault in the crisis or in the response?',
          works: [
            { title: 'The Social Cancer', authors: ['J. Rizal'], year: 1912, kind: 'book' },
            { title: 'The Underdogs', authors: ['M. Azuela'], year: 1915, kind: 'book' },
          ],
        }],
      },
    })
    const tip = wrapper.get('[data-testid="suggestion-bubble"]').attributes('title') ?? ''
    expect(tip).toContain('The Social Cancer — J. Rizal')
    expect(tip).toContain('The Underdogs — M. Azuela')
    wrapper.unmount()
  })

  it('omits the caption for a survey, whose questions pair nothing', () => {
    const wrapper = mountSession()
    expect(wrapper.find('[data-testid="suggestion-caption"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('leaves an unattributed work out of the caption rather than printing a bare year', async () => {
    const wrapper = mountSession({
      pools: {
        'compare-sources': [{
          question: 'Is the fault in the crisis or in the response?',
          works: [
            { title: 'A Ledger of Salt', authors: ['M. Azuela'], year: 1915, kind: 'book' },
            { title: 'A Weight of Salt', authors: [], year: 2026, kind: 'article' },
          ],
        }],
      },
    })
    const caption = wrapper.get('[data-testid="suggestion-caption"]').text()
    expect(caption).toBe('Azuela 1915')
    expect(caption).not.toContain('2026')
    wrapper.unmount()
  })

  it('highlights the example the reader picks and leaves the others plain', async () => {
    const wrapper = mountSession()
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    expect(bubbles.every((bubble) => bubble.attributes('aria-pressed') === 'false')).toBe(true)

    await bubbles[1]!.trigger('click')
    const picked = wrapper.findAll('[data-testid="suggestion-bubble"]')
    expect(picked[1]!.attributes('aria-pressed')).toBe('true')
    expect(picked[0]!.attributes('aria-pressed')).toBe('false')
    expect(picked[2]!.attributes('aria-pressed')).toBe('false')
    expect(picked[1]!.attributes('style') ?? '').toContain('--method-survey')

    await picked[0]!.trigger('click')
    const moved = wrapper.findAll('[data-testid="suggestion-bubble"]')
    expect(moved[0]!.attributes('aria-pressed')).toBe('true')
    expect(moved[1]!.attributes('aria-pressed')).toBe('false')
    wrapper.unmount()
  })

  it('drops the highlight when the composer no longer holds the staged example', async () => {
    const wrapper = mountSession()
    const bubble = wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!
    const question = bubble.find('span').text()
    await bubble.trigger('click')
    await wrapper.setProps({ selectedQuestion: question })
    expect(wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.attributes('aria-pressed')).toBe('true')

    await wrapper.setProps({ selectedQuestion: '' })
    expect(wrapper.findAll('[data-testid="suggestion-bubble"]')[0]!.attributes('aria-pressed')).toBe('false')
    wrapper.unmount()
  })

  it('stages the question with its method and works on click, rather than asking it', async () => {
    const wrapper = mountSession()
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    await bubbles[0]!.trigger('click')
    const staged = wrapper.emitted('stage')?.[0]
    const question = bubbles[0]!.find('span').text()
    const chosen = compare.find((item) => item.question === question)!
    expect(staged?.[0]).toBe(question)
    expect(staged?.[1]).toBe('compare-sources')
    expect(staged?.[2]).toEqual(chosen.works.map((work) => work.title))
    expect(wrapper.emitted('ask')).toBeUndefined()
    wrapper.unmount()
  })

  it('stages a survey example with no works', async () => {
    const wrapper = mountSession()
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    await bubbles[0]!.trigger('click')
    expect(wrapper.emitted('stage')?.[0]?.[2]).toEqual([])
    wrapper.unmount()
  })

  it('lays three bubbles out in one balanced row', () => {
    const wrapper = mountSession()
    const row = wrapper.get('[data-testid="suggestion-bubbles"]')
    expect(row.classes()).toContain('sm:grid-cols-3')
    for (const bubble of wrapper.findAll('[data-testid="suggestion-bubble"]')) {
      expect(bubble.find('span').classes()).toContain('text-balance')
    }
    wrapper.unmount()
  })

  it('explains what a question becomes without naming unshipped controls', () => {
    const wrapper = mountSession()
    const text = wrapper.text()
    expect(text).toContain('detailed plan')
    expect(text).toContain('citation')
    expect(text).toContain('the system retrieves; the human thinks')
    expect(text.toLowerCase()).not.toContain('web search')
    expect(text.toLowerCase()).not.toContain('question scope')
    wrapper.unmount()
  })
})
