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
    // It is the screen's title, not a label above the bubbles, so it is set at 1.2rem
    // against the 0.75rem a label uses.
    const heading = root.findAll('p')[0]!
    expect(heading.classes()).toContain('font-display')
    expect(heading.classes()).toContain('text-[1.2rem]')
    wrapper.unmount()
  })

  /**
   * Two feathered rules frame the explanation: one under the title, one under the paragraph.
   *
   * A plain border on a centred column ends in a blunt stop; the gradient fades both ends so
   * the line belongs to the page rather than cutting it.
   */
  it('separates the title and the explanation with feathered rules', () => {
    const wrapper = mountSession(pool)
    const headingRule = wrapper.get('[data-testid="rule-heading"]')
    const explanationRule = wrapper.get('[data-testid="rule-explanation"]')
    for (const rule of [headingRule, explanationRule]) {
      expect(rule.classes()).toContain('feathered-rule')
      expect(rule.classes()).toContain('h-px')
      // Decorative: a screen reader must not announce a rule as content.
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

  /**
   * A sentence between the subheader and the bubbles says what the examples are for.
   *
   * It sits in the gap the column already opened rather than above it, which is why its
   * margins are negative and unequal. jsdom cannot measure the painted gaps, so this pins
   * the two things that would silently break them: the element is there, and it is
   * between the subheader and the row. The measured 10px either side lives in the
   * component's comment; re-measure there if the copy changes.
   */
  it('puts a hint between the subheader and the bubbles', () => {
    const wrapper = mountSession(pool)
    const root = wrapper.get('[data-testid="new-research-session"]')
    const hint = root.findAll('p').find((p) => p.text().includes('familiarize'))!
    expect(hint.text()).toContain('research flow')
    // Negative margins, so it costs no height rather than pushing the buttons down.
    expect(hint.classes().some((c) => c.startsWith('mt-[-'))).toBe(true)
    expect(hint.classes().some((c) => c.startsWith('mb-[-'))).toBe(true)

    const bubbles = wrapper.get('[data-testid="suggestion-bubbles"]')
    const subheader = root.findAll('p').find((p) => p.text() === 'Example questions')!
    // subheader -> hint -> bubbles, in document order.
    expect(subheader.element.compareDocumentPosition(hint.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(hint.element.compareDocumentPosition(bubbles.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    wrapper.unmount()
  })

  /**
   * The counter says how much the library holds, which is what makes the examples credible.
   *
   * Books and articles are named apart because they are the two kinds a reader asks about;
   * a library of four thousand articles and one book is a different collection from the
   * reverse, and that changes what is worth asking.
   */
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

  /**
   * An absent count draws no banner rather than a zero.
   *
   * The facets request can fail, and "0 works" over a full library would be a worse lie than
   * an absent line: the counter is context, not a control, so it never blocks the screen.
   *
   * The line is still in the DOM with a non-breaking space, because the counts arrive after
   * the first paint: removing the element entirely added ~44px when they did and pushed the
   * whole column down. What must not appear is any number.
   */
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

  /**
   * The prompt sits under the examples, not pinned to the bottom of the screen.
   *
   * On a new chat the reader has just been handed three ways in, so the box to type a fourth
   * is the next thing they want; the view supplies the control into this slot, and the copy
   * and the rule are the screen's.
   */
  it('puts the prompt under the examples, below its own rule and heading', () => {
    const wrapper = mount(NewResearchSession, {
      props: { suggestions: pool },
      slots: { prompt: '<input data-testid="slot-prompt" />' },
    })
    const root = wrapper.get('[data-testid="new-research-session"]')
    const prompt = wrapper.get('[data-testid="slot-prompt"]')
    const bubbles = wrapper.get('[data-testid="suggestion-bubbles"]')

    // After the bubbles in document order.
    expect(bubbles.element.compareDocumentPosition(prompt.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // Both separators are present, and the heading names the box.
    expect(wrapper.find('[data-testid="rule-heading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="rule-explanation"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="rule-prompt"]').exists()).toBe(true)
    expect(root.text()).toContain('What do you want to learn about?')
    wrapper.unmount()
  })

  /**
   * The blocks are spaced apart rather than stacked tight.
   *
   * Measured from the reader: at gap-5 the rule, the heading and the box ran together, so the
   * heading read as a caption on the rule instead of as the name of the input.
   */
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

  /**
   * The pool is generated in the background, so this component is often handed nothing.
   *
   * It must still offer a way in rather than an empty row. The fallback pair is about the
   * tool rather than the library, which is why it is only a fallback: it teaches nothing
   * about this corpus.
   */
  it('falls back to a fixed pair when the pool is empty', () => {
    const wrapper = mountSession([])
    const bubbles = wrapper.findAll('[data-testid="suggestion-bubble"]')
    expect(bubbles.length).toBeGreaterThan(0)
    expect(bubbles[0]!.text()).toBe('What subjects are in the corpus?')
    wrapper.unmount()
  })

  // A pool is used whole, not topped up: three corpus questions beside one generic prompt
  // would read as a mistake.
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

  /**
   * The bubbles are wider than the transcript's reading measure.
   *
   * Three of them sit in one row at 150% of it, which is what makes them read as choices;
   * at the transcript's own width they wrap into a list and the row of options is lost.
   * Each bubble is balanced so a two-line question splits evenly rather than leaving an
   * orphan word.
   */
  it('lays three bubbles out in one balanced row', () => {
    const wrapper = mountSession(pool)
    const row = wrapper.get('[data-testid="suggestion-bubbles"]')
    expect(row.classes()).toContain('sm:grid-cols-3')
    for (const bubble of wrapper.findAll('[data-testid="suggestion-bubble"]')) {
      expect(bubble.classes()).toContain('text-balance')
    }
    wrapper.unmount()
  })

  // The copy explains the path in plain prose, and must not promise a checkpoint the
  // reader will not see or mention a feature that is not in this build.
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
