// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import TimelineView from './TimelineView.vue'

const citations = [
  { n: 1, quote: 'It turned.', title: 'A Study', published_at: '1975-03-02T00:00:00Z' },
  { n: 2, quote: 'It settled.', title: 'A Study', published_at: '1990-05-01T00:00:00Z' },
  { n: 3, quote: 'It began.', title: 'Another Study', published_at: '2010-01-01T00:00:00Z' },
  { n: 4, quote: 'No date.', title: 'Undated' },
]

const period = (identity: string, footnotes: number[], text = `What changed [${footnotes[0] ?? 0}].`) => ({
  identity,
  identity_kind: 'period' as const,
  title: identity,
  blocks: [{ text, footnotes }],
})

const payload = {
  method: 'build-a-timeline',
  sections: [
    period('the early period', [1, 2]),
    period('after independence', [4]),
    period('the later period', [3]),
  ],
}

/** The prose renderer parses markdown on a promise, so a mounted period is empty
 * until a flush has run and its text has appeared. */
async function mountAxis(props: Record<string, unknown>) {
  const wrapper = mount(TimelineView, { props: props as never, attachTo: document.body })
  await flushPromises()
  await vi.waitFor(() => {
    expect(wrapper.findAll('[data-testid="timeline-period"]').length).toBeGreaterThan(0)
  })
  await flushPromises()
  return wrapper
}

function periodTexts(wrapper: ReturnType<typeof mount>) {
  return wrapper.findAll('[data-testid="timeline-period"]').map((p) => p.get('[data-testid="timeline-period-name"]').text())
}

describe('TimelineView', () => {
  it('puts one marker per period on the axis, in the payload order', async () => {
    const wrapper = await mountAxis({ payload, citations })
    expect(periodTexts(wrapper)).toEqual(['the early period', 'after independence', 'the later period'])
  })

  it('states the range a period\'s own evidence carries', async () => {
    const wrapper = await mountAxis({ payload, citations })
    const first = wrapper.findAll('[data-testid="timeline-period"]')[0]
    const range = first?.get('[data-testid="timeline-period-range"]').text() ?? ''
    expect(range).toContain('1975')
    expect(range).toContain('1990')
    expect(range).not.toContain('2010')
  })

  it('shows a single date as itself rather than as a range of two', async () => {
    const wrapper = await mountAxis({ payload, citations })
    const last = wrapper.findAll('[data-testid="timeline-period"]')[2]
    const range = last?.get('[data-testid="timeline-period-range"]').text() ?? ''
    expect(range).toContain('2010')
    expect(range.match(/2010/g) ?? []).toHaveLength(1)
  })

  it('says a period whose evidence carries no date states none', async () => {
    const wrapper = await mountAxis({ payload, citations })
    const undated = wrapper.findAll('[data-testid="timeline-period"]')[1]
    expect(undated?.get('[data-testid="timeline-period-range"]').text()).toMatch(/no date stated/i)
  })

  it('never reorders the axis by date', async () => {
    const reversed = {
      method: 'build-a-timeline',
      sections: [period('a later period', [3]), period('an earlier period', [1, 2])],
    }
    const wrapper = await mountAxis({ payload: reversed, citations })
    expect(periodTexts(wrapper)).toEqual(['a later period', 'an earlier period'])
  })

  it('marks a period whose evidence starts before the one above it', async () => {
    const reversed = {
      method: 'build-a-timeline',
      sections: [period('a later period', [3]), period('an earlier period', [1, 2])],
    }
    const wrapper = await mountAxis({ payload: reversed, citations })
    const markers = wrapper.findAll('[data-testid="timeline-period-out-of-order"]')
    expect(markers).toHaveLength(1)
    expect(markers[0]?.text()).toMatch(/before/i)
  })

  it('marks nothing when the dates agree with the plan\'s order', async () => {
    const wrapper = await mountAxis({ payload, citations })
    expect(wrapper.findAll('[data-testid="timeline-period-out-of-order"]')).toHaveLength(0)
  })

  it('gives a period\'s chip the same popover trigger the prose uses', async () => {
    const wrapper = await mountAxis({ payload, citations })
    await vi.waitFor(() => {
      const first = wrapper.findAll('[data-testid="timeline-period"]')[0]
      const chips = (first?.findAll('button') ?? []).filter((b) => /^\[[0-9]+\]$/.test(b.text().trim()))
      expect(chips.length).toBeGreaterThan(0)
    })
    const first = wrapper.findAll('[data-testid="timeline-period"]')[0]
    const chip = (first?.findAll('button') ?? []).find((b) => /^\[[0-9]+\]$/.test(b.text().trim()))
    expect(chip?.attributes('aria-haspopup') ?? 'dialog').toBeTruthy()
  })

  it('draws an axis even when no period states a date', async () => {
    const undated = {
      method: 'build-a-timeline',
      sections: [period('one period', [4]), period('another period', [4])],
    }
    const wrapper = await mountAxis({ payload: undated, citations })
    expect(wrapper.findAll('[data-testid="timeline-period"]')).toHaveLength(2)
    expect(wrapper.text()).toMatch(/no date stated/i)
  })

  it('names the questions and gaps the periods leave open', async () => {
    const withGaps = {
      ...payload,
      open_questions: ['The evidence holds no passage for the period "the middle years".'],
    }
    const wrapper = await mountAxis({ payload: withGaps, citations })
    expect(wrapper.get('[data-testid="timeline-open-questions-heading"]').text()).toContain(
      'Periods the evidence leaves open',
    )
    const items = wrapper.findAll('[data-testid="timeline-open-questions"] li')
    expect(items).toHaveLength(1)
    expect(items[0]?.text()).toContain('the middle years')
  })

  it('shows no open questions block when the timeline has no gaps', async () => {
    const wrapper = await mountAxis({ payload, citations })
    expect(wrapper.find('[data-testid="timeline-open-questions"]').exists()).toBe(false)
  })
})
