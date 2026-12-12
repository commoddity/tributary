// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import NewResearchSession from './NewResearchSession.vue'

const pool = [
  'How did enclosure change land tenure in the eighteenth century?',
  'Where do the sources disagree about the cause of the famine?',
  'What did the poor law do to rural wages, and why?',
]

function mountSession(suggestions: string[]) {
  return mount(NewResearchSession, { props: { suggestions } })
}

describe('NewResearchSession', () => {
  it('names the screen in the display face, 60% larger than a label', () => {
    const wrapper = mountSession(pool)
    const root = wrapper.get('[data-testid="new-research-session"]')
    expect(root.text()).toContain('Start a new research session')
    const heading = root.findAll('p')[0]!
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('text-[1.2rem]')
    wrapper.unmount()
  })

  it('separates the title and the explanation with feathered rules', () => {
    const wrapper = mountSession(pool)
    const headingRule = wrapper.get('[data-testid="rule-heading"]')
    const explanationRule = wrapper.get('[data-testid="rule-explanation"]')
    for (const rule of [headingRule, explanationRule]) {
      expect(rule.classes()).toContain('feathered-rule')
      expect(rule.classes()).toContain('h-px')
      expect(rule.attributes('aria-hidden')).toBe('true')
    }
    wrapper.unmount()
  })

  it('labels the bubbles with an example-questions subheader', () => {
    const wrapper = mountSession(pool)
    const root = wrapper.get('[data-testid="new-research-session"]')
    const subheader = root.findAll('p').find((p) => p.text() === 'Example questions')!
    expect(subheader.classes()).toContain('font-display')
    wrapper.unmount()
  })

  it('puts a hint between the subheader and the bubbles', () => {
    const wrapper = mountSession(pool)
    const root = wrapper.get('[data-testid="new-research-session"]')
    const hint = root.findAll('p').find((p) => p.text().includes('familiarize'))!
    expect(hint.text()).toContain('research flow')
    expect(hint.classes().some((c) => c.startsWith('mt-[-'))).toBe(true)
    expect(hint.classes().some((c) => c.startsWith('mb-[-'))).toBe(true)

    const bubbles = wrapper.get('[data-testid="suggestion-bubbles"]')
    const subheader = root.findAll('p').find((p) => p.text() === 'Example questions')!
    expect(subheader.element.compareDocumentPosition(hint.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(hint.element.compareDocumentPosition(bubbles.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    wrapper.unmount()
  })

  it('counts the library in works, books and articles', () => {
    const wrapper = mount(NewResearchSession, {
      props: { suggestions: pool, counts: { documents: 4576, books: 312, articles: 4264 } },
    })
    const banner = wrapper.get('[data-testid="corpus-counter"]')
    expect(banner.text()).toContain('4,576 works')
    expect(banner.text()).toContain('312 books')
    expect(banner.text()).toContain('4,264 articles')
    wrapper.unmount()
  })

  it('says one work in the singular', () => {
    const wrapper = mount(NewResearchSession, {
      props: { suggestions: pool, counts: { documents: 1, books: 1, articles: 0 } },
    })
    const banner = wrapper.get('[data-testid="corpus-counter"]')
    expect(banner.text()).toBe('Corpus Size: 1 work · 1 book')
    wrapper.unmount()
  })

  it('draws no banner without counts', () => {
    const without = mountSession(pool).get('[data-testid="corpus-counter"]')
    expect(without.text().trim()).toBe('')
    expect(without.text()).not.toMatch(/\d/)

    const zero = mount(NewResearchSession, {
      props: { suggestions: pool, counts: { documents: 0, books: 0, articles: 0 } },
    })
    const banner = zero.get('[data-testid="corpus-counter"]')
    expect(banner.text().trim()).toBe('')
    expect(banner.text()).not.toMatch(/\d/)
    zero.unmount()
  })

  it('puts the prompt under the examples, below its own rule and heading', () => {
    const wrapper = mount(NewResearchSession, {
      props: { suggestions: pool },
      slots: { prompt: '<input data-testid="slot-prompt" />' },
    })
    const root = wrapper.get('[data-testid="new-research-session"]')
    const prompt = wrapper.get('[data-testid="slot-prompt"]')
    const bubbles = wrapper.get('[data-testid="suggestion-bubbles"]')

    expect(bubbles.element.compareDocumentPosition(prompt.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(wrapper.find('[data-testid="rule-heading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="rule-explanation"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="rule-prompt"]').exists()).toBe(true)
    expect(root.text()).toContain('What do you want to learn about?')
    wrapper.unmount()
  })

  it('spaces the sections apart', () => {
    const wrapper = mountSession(pool)
    expect(wrapper.get('[data-testid="new-research-session"]').classes()).toContain('gap-7')
    wrapper.unmount()
  })

  it('offers the pool it was given, and asks the question on click', async () => {
    const wrapper = mountSession(pool)
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    expect(bubbles.map((b) => b.text())).toEqual(pool)

    await bubbles[1]!.trigger('click')
    expect(wrapper.emitted('ask')?.[0]).toEqual([pool[1]])
    wrapper.unmount()
  })

  it('falls back to a fixed pair when the pool is empty', () => {
    const wrapper = mountSession([])
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    expect(bubbles.length).toBeGreaterThan(0)
    expect(bubbles[0]!.text()).toBe('What subjects are in the corpus?')
    wrapper.unmount()
  })

  it('does not mix the fallback into a real pool', () => {
    const wrapper = mountSession(pool)
    const shown = wrapper.findAll('[data-testid="suggestion-bubble"]').map((b) => b.text())
    expect(shown).toEqual(pool)
    expect(shown).not.toContain('What subjects are in the corpus?')
    wrapper.unmount()
  })

  it('ignores blank entries in the pool', () => {
    const wrapper = mountSession(['', '   ', pool[0]!])
    const shown = wrapper.findAll('[data-testid="suggestion-bubble"]').map((b) => b.text())
    expect(shown).toEqual([pool[0]])
    wrapper.unmount()
  })

  it('lays three bubbles out in one balanced row', () => {
    const wrapper = mountSession(pool)
    const row = wrapper.get('[data-testid="suggestion-bubbles"]')
    expect(row.classes()).toContain('sm:grid-cols-3')
    for (const bubble of wrapper.findAll('[data-testid="suggestion-bubble"]')) {
      expect(bubble.classes()).toContain('text-balance')
    }
    wrapper.unmount()
  })

  it('explains what a question becomes without naming unshipped controls', () => {
    const wrapper = mountSession(pool)
    const text = wrapper.text()
    expect(text).toContain('detailed plan')
    expect(text).toContain('citation')
    expect(text).toContain('the system retrieves; the human thinks')
    expect(text.toLowerCase()).not.toContain('web search')
    expect(text.toLowerCase()).not.toContain('question scope')
    wrapper.unmount()
  })
})
