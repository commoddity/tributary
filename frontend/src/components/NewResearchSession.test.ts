// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import NewResearchSession from './NewResearchSession.vue'
import type { SuggestionPools } from '@/lib/research'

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
  { question: 'Which account leaves out the years the other covers?', works: ['The Social Cancer', 'The Underdogs'] },
  { question: 'What does the reply overturn, and what does it keep?', works: ['Sadhana', 'Nationalism'] },
  { question: 'What does the second assume about property?', works: ['The Underdogs', 'Sadhana'] },
  { question: 'Where do the two accounts of the reform diverge?', works: ['Nationalism', 'The Social Cancer'] },
]

const pools: SuggestionPools = {
  'literature-review': survey.map((question) => ({ question })),
  'compare-sources': compare,
}

function mountSession(overrides: Partial<{ pools: SuggestionPools; counts: { documents: number; books: number; articles: number } }> = {}) {
  return mount(NewResearchSession, { props: { pools, ...overrides } })
}

function bubbleTexts(wrapper: ReturnType<typeof mountSession>): string[] {
  return wrapper.findAll('[data-testid="suggestion-bubble"]').map((bubble) => bubble.text())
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
    expect(wrapper.get('[data-testid="new-research-session"]').classes()).toContain('gap-7')
    wrapper.unmount()
  })

  it('boxes the examples on an off-colour surface that is open by default', () => {
    const wrapper = mountSession()
    const panel = wrapper.get('[data-testid="examples-panel"]')
    expect(panel.classes()).toContain('border')
    expect(panel.classes()).toContain('rounded-xl')
    expect(panel.classes().some((c) => c.startsWith('bg-muted'))).toBe(true)
    const toggle = wrapper.get('[data-testid="examples-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(bubbleTexts(wrapper).length).toBeGreaterThan(0)
    wrapper.unmount()
  })

  it('puts the examples away when the header is pressed, and back when it is pressed again', async () => {
    const wrapper = mountSession()
    const toggle = wrapper.get('[data-testid="examples-toggle"]')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.get('[data-testid="examples-toggle"]').text()).toContain('Show')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('[data-testid="examples-toggle"]').text()).toContain('Hide')
    wrapper.unmount()
  })

  it('draws no examples section when no method has a pool', () => {
    const wrapper = mountSession({ pools: {} })
    expect(wrapper.find('[data-testid="examples-panel"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('What do you want to learn about?')
    wrapper.unmount()
  })

  it('offers the three methods as one control, the first written one selected', () => {
    const wrapper = mountSession()
    const segments = wrapper.findAll('[data-testid^="example-method-"]')
    expect(segments.map((segment) => segment.text())).toEqual([
      'Literature Review',
      'Compare Sources',
      'Build A Timeline',
    ])
    expect(wrapper.get('[data-testid="example-method-literature-review"]').attributes('aria-checked')).toBe('true')
    wrapper.unmount()
  })

  it('disables the segment of a method whose pool is not written yet', () => {
    const wrapper = mountSession()
    const timeline = wrapper.get('[data-testid="example-method-build-a-timeline"]')
    expect(timeline.attributes('disabled')).toBeDefined()
    expect(timeline.attributes('title')).toContain('still being written')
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

  it('reshuffles to three the reader is not already looking at', async () => {
    const wrapper = mountSession()
    const before = bubbleTexts(wrapper)
    await wrapper.get('[data-testid="example-reshuffle"]').trigger('click')
    const after = bubbleTexts(wrapper)
    expect(after.length).toBe(3)
    for (const question of after) {
      expect(before).not.toContain(question)
    }
    wrapper.unmount()
  })

  it('stages the question with its method and works on click, rather than asking it', async () => {
    const wrapper = mountSession()
    await wrapper.get('[data-testid="example-method-compare-sources"]').trigger('click')
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    await bubbles[0]!.trigger('click')
    const staged = wrapper.emitted('stage')?.[0]
    const chosen = compare.find((item) => item.question === bubbles[0]!.text())!
    expect(staged?.[0]).toBe(bubbles[0]!.text())
    expect(staged?.[1]).toBe('compare-sources')
    expect(staged?.[2]).toEqual(chosen.works)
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
      expect(bubble.classes()).toContain('text-balance')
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
