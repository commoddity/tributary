// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchFlowStack from './ResearchFlowStack.vue'
import { METHOD_ORDER, methodShowsPlan } from '@/lib/method-label'

const plan = {
  sub_questions: [
    { id: 'sq1', index: 1, text: 'What changed in 1867?' },
    { id: 'sq2', index: 2, text: 'Who held the land?' },
    { id: 'sq3', index: 3, text: 'Why did it end?' },
  ],
} as never

describe('ResearchFlowStack', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('collapses completed sub-questions green above the active phase', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['What changed in 1867?', 'Who held the land?', 'Why did it end?'],
        plan,
        finished: 2,
        facts: { sub_question_index: 3, sub_question_text: 'Why did it end?', phase: 'reading', text: 'Reading 2 passages.' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-3"]').exists()).toBe(false)
    const reading = wrapper.get('[data-testid="research-flow-reading"]')
    expect(reading.text()).toContain('Reading 2 passages.')
    expect(reading.get('[data-testid="research-flow-working-on"]').text()).toContain('Why did it end?')
    wrapper.unmount()
  })

  it('collapses both working panels when a refresh lands on a finished job', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'done',
        total: 6,
        questions: ['q1', 'q2', 'q3', 'q4', 'q5', 'q6'],
        plan,
        finished: 6,
        facts: { sub_question_index: 6, sub_question_text: 'q6', phase: 'reviewing', text: 'Checking version 2.' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-writing"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-reviewing"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('shows every completed sub-question after a refresh lands straight in writing', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'writing',
        total: 6,
        questions: ['q1', 'q2', 'q3', 'q4', 'q5', 'q6'],
        plan,
        finished: 0,
        facts: { sub_question_index: 6, sub_question_text: 'q6', phase: 'writing', text: 'Writing the report.' },
      },
    })
    for (const n of [1, 2, 3, 4, 5, 6]) {
      expect(
        wrapper.find(`[data-testid="research-flow-collapsed-sub-${n}"]`).exists(),
        `sub-question ${n} should read as completed after a refresh`,
      ).toBe(true)
    }
    wrapper.unmount()
  })

  it('shows the writing panel with working on report and skeleton lines', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'writing',
        total: 3,
        questions: ['A?', 'B?', 'C?'],
        plan,
        facts: { sub_question_index: 2, sub_question_text: 'B?' },
      },
    })
    expect(wrapper.findAll('[data-testid^="research-flow-collapsed-sub-"]').length).toBe(3)
    const writing = wrapper.get('[data-testid="research-flow-writing"]')
    expect(writing.get('[data-testid="research-flow-working-on"]').text()).toContain('Drafting section 2 of 3 — B?')
    expect(writing.get('[data-testid="research-flow-skeleton"]').exists()).toBe(true)
    expect(writing.get('[data-testid="research-flow-section"]').text()).toContain('Section 2 of 3')
    wrapper.unmount()
  })

  it('shows the review panel with version and findings note', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'reviewing',
        total: 2,
        questions: ['A?', 'B?'],
        revision: 2,
        facts: { text: 'Two claims lack citations.' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(true)
    const review = wrapper.get('[data-testid="research-flow-review"]')
    expect(review.text()).toContain('Reviewing draft version 2')
    expect(review.get('[data-testid="research-flow-review-findings"]').text()).toContain(
      'Two claims lack citations.',
    )
    wrapper.unmount()
  })

  it('advances through unseen passages and holds the last one instead of repeating', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1 },
        passages: [
          { title: 'First', text: 'first text' },
          { title: 'Second', text: 'second text' },
        ],
      },
    })
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('first text')
    vi.advanceTimersByTime(6000)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('second text')
    vi.advanceTimersByTime(40000)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('second text')
    wrapper.unmount()
  })

  it('keeps its queue across sub-question changes and never re-adds shown passages', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 2,
        questions: ['A?', 'B?'],
        plan,
        facts: { sub_question_index: 1 },
        passages: [{ title: 'First', text: 'first text' }],
      },
    })
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('first text')
    await wrapper.setProps({
      facts: { sub_question_index: 2, sub_question_text: 'B?' },
      passages: [
        { title: 'First', text: 'first text' },
        { title: 'Second', text: 'second text' },
      ],
    })
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('first text')
    vi.advanceTimersByTime(6000)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('second text')
    wrapper.unmount()
  })

  it('treats distinct chunk ids as distinct passages and filters replayed chunk ids', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1 },
        passages: [{ title: 'Work', text: 'same words.', chunk_id: 11 }],
      },
    })
    await wrapper.setProps({
      passages: [
        { title: 'Work', text: 'same words.', chunk_id: 11 },
        { title: 'Work', text: 'same words.', chunk_id: 12 },
      ],
    })
    await vi.advanceTimersByTimeAsync(6000)
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(40000)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('same words.')
    wrapper.unmount()
  })

  it('interleaves passages across works so consecutive reads vary the source', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1 },
        passages: [
          { title: 'Work A', text: 'a1 text' },
          { title: 'Work A', text: 'a2 text' },
          { title: 'Work B', text: 'b1 text' },
          { title: 'Work B', text: 'b2 text' },
        ],
      },
    })
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('a1 text')
    vi.advanceTimersByTime(6000)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('b1 text')
    vi.advanceTimersByTime(6000)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('a2 text')
    wrapper.unmount()
  })

  it('trims trailing incomplete text defensively and shows placeholder when empty', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
      },
    })
    expect(wrapper.find('[data-testid="research-flow-reading-placeholder"]').exists()).toBe(true)
    await wrapper.setProps({
      passages: [{ title: 'Work', text: 'Complete sentence. Trailing fragment' }],
    })
    expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe('Complete sentence.')
    wrapper.unmount()
  })

  it('shares the collapsible green plan card once reading starts', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 2,
        questions: ['A?', 'B?'],
        plan: { question: 'What changed?', sub_questions: [{ id: 'sq1', text: 'A?' }, { id: 'sq2', text: 'B?' }] } as never,
        facts: { sub_question_index: 1 },
      },
    })
    const planCard = wrapper.get('[data-testid="research-plan"]')
    const trigger = planCard.get('[data-testid="research-plan-fold-trigger"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(trigger.classes().some((name) => name.includes('emerald'))).toBe(true)
    expect(planCard.get('[data-testid="research-plan-fold-check"]').classes()).toContain('bg-emerald-600')
    expect(planCard.get('[data-testid="research-plan-fold-chevron"]').exists()).toBe(true)
    expect(planCard.get('[data-testid="research-plan-fold"]').classes()).not.toContain('is-open')
    expect(wrapper.find('[data-testid="research-flow-collapsed-plan"]').exists()).toBe(false)
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    const body = planCard.get('[data-testid="research-plan-fold-body"]')
    expect(body.get('[data-testid="research-plan-questions"]').text()).toContain('A?')
    expect(body.get('[data-testid="research-plan-questions"]').text()).toContain('B?')
    expect(body.find('[data-testid="research-plan-card-remove-work"]').exists()).toBe(false)
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    wrapper.unmount()
  })

  it('keeps the shared plan card closed on every mount instead of restoring localStorage', async () => {
    const props = {
      state: 'harvesting',
      total: 2,
      questions: ['A?', 'B?'],
      plan: { question: 'What changed?', sub_questions: [{ id: 'sq1', text: 'A?' }, { id: 'sq2', text: 'B?' }] } as never,
      facts: { sub_question_index: 1 },
    }
    localStorage.setItem('ui.plan.row_open', 'true')
    localStorage.setItem('ui.plan.finished_open', 'true')
    const first = mount(ResearchFlowStack, { props })
    expect(first.get('[data-testid="research-plan-fold-trigger"]').attributes('aria-expanded')).toBe('false')
    await first.get('[data-testid="research-plan-fold-trigger"]').trigger('click')
    expect(first.emitted('plan-toggle')).toEqual([[true]])
    expect(localStorage.getItem('ui.plan.row_open')).toBe('true')
    first.unmount()

    const second = mount(ResearchFlowStack, { props })
    expect(second.get('[data-testid="research-plan-fold-trigger"]').attributes('aria-expanded')).toBe('false')
    expect(localStorage.getItem('ui.plan.finished_open')).toBe('true')
    second.unmount()
  })

  it('morphs the working-on panel in place into the completed green row before revealing it', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['A?', 'B?', 'C?'],
        plan,
        finished: 1,
        facts: { sub_question_index: 2, sub_question_text: 'B?' },
      },
    })
    expect(wrapper.get('.phase-wrap').classes()).toContain('grid-rows-[1fr]')
    await wrapper.setProps({ finished: 2, facts: { sub_question_index: 2, sub_question_text: 'B?' } })
    vi.advanceTimersByTime(2500)
    await wrapper.vm.$nextTick()
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-tint')
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-morphing')
    expect(wrapper.find('.phase-morph').classes()).toContain('morph-active')
    expect(wrapper.find('[data-testid="research-flow-morph-sub-2"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-morph-sub-2"]').classes()).toContain('is-visible')
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(960)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-settle')
    expect(wrapper.find('.phase-morph').classes()).toContain('morph-settled')
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(300)
    await wrapper.vm.$nextTick()
    const row = wrapper.get('[data-testid="research-flow-collapsed-sub-2"]')
    expect(row.classes()).toContain('research-flow-row-complete')
    expect(wrapper.find('[data-testid="research-flow-morph-sub-2"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('dwells then morphs into the row and expands the next panel in strict sequence', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['A?', 'B?', 'C?'],
        plan,
        finished: 1,
        facts: { sub_question_index: 2, sub_question_text: 'B?', phase: 'reading', text: 'Reading.' },
      },
    })
    expect(wrapper.get('[data-testid="research-flow-working-on"]').text()).toContain('B?')
    await wrapper.setProps({ finished: 2, facts: { sub_question_index: 2, sub_question_text: 'B?' } })
    vi.advanceTimersByTime(2499)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).not.toContain('phase-morphing')
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(1)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-morphing')
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(960)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-settle')
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(300)
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(true)
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-expand')
    expect(wrapper.get('[data-testid="research-flow-working-on"]').text()).toContain('C?')
    vi.advanceTimersByTime(500)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).not.toContain('phase-expand')
    expect(wrapper.emitted('collapse-start')).toHaveLength(1)
    expect(wrapper.emitted('phase-settled')).toHaveLength(1)
    wrapper.unmount()
  })

  it('morphs the writing panel into the completed write row before expanding the review panel', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'writing',
        total: 2,
        questions: ['A?', 'B?'],
        plan,
        revision: 1,
        facts: { sub_question_index: 2, sub_question_text: 'B?' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-writing"]').exists()).toBe(true)
    await wrapper.setProps({ state: 'reviewing', facts: { text: 'Check citations.' } })
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-morphing')
    expect(wrapper.find('[data-testid="research-flow-morph-write"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(false)
    vi.advanceTimersByTime(960)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-settle')
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(false)
    vi.advanceTimersByTime(300)
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(true)
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-expand')
    expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(true)
    vi.advanceTimersByTime(500)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).not.toContain('phase-expand')
    wrapper.unmount()
  })

  it.each(METHOD_ORDER.filter((method) => !methodShowsPlan(method)))(
    'morphs a finished %s planning panel into the write row before expanding the review panel',
    async (method) => {
      const wrapper = mount(ResearchFlowStack, {
        props: {
          state: 'planning',
          method,
          question: 'What does the corpus say?',
          plan: { question: 'What does the corpus say?', method } as never,
        },
      })
      expect(wrapper.find('[data-testid="research-flow-planning"]').exists()).toBe(true)
      await wrapper.setProps({ state: 'done' })
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-planning"]').exists()).toBe(true)
      expect(wrapper.get('.phase-wrap').classes()).toContain('phase-morphing')
      expect(wrapper.find('[data-testid="research-flow-morph-write"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(false)
      expect(wrapper.get('[data-testid="research-flow-planning"]').text()).not.toContain('Research complete.')
      expect(wrapper.emitted('phase-settled')).toBeUndefined()
      vi.advanceTimersByTime(960)
      await wrapper.vm.$nextTick()
      expect(wrapper.get('.phase-wrap').classes()).toContain('phase-settle')
      expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(false)
      vi.advanceTimersByTime(300)
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(true)
      expect(wrapper.get('.phase-wrap').classes()).toContain('phase-expand')
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
      vi.advanceTimersByTime(500)
      await wrapper.vm.$nextTick()
      expect(wrapper.get('.phase-wrap').classes()).not.toContain('phase-expand')
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(true)
      expect(wrapper.emitted('phase-settled')).toBeUndefined()
      await wrapper.vm.$nextTick()
      expect(wrapper.get('.phase-wrap').classes()).toContain('phase-morphing')
      expect(wrapper.find('[data-testid="research-flow-morph-review"]').exists()).toBe(true)
      vi.advanceTimersByTime(960)
      await wrapper.vm.$nextTick()
      vi.advanceTimersByTime(300)
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(false)
      expect(wrapper.emitted('collapse-start')?.length).toBeGreaterThanOrEqual(2)
      expect(wrapper.emitted('phase-settled')).toBeUndefined()
      vi.advanceTimersByTime(400)
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
      expect(wrapper.emitted('phase-settled')).toHaveLength(1)
      wrapper.unmount()
    },
  )

  it.each(METHOD_ORDER.filter((method) => !methodShowsPlan(method)))(
    'keeps the %s planning status while the finished panel collapses into the write card',
    async (method) => {
      const wrapper = mount(ResearchFlowStack, {
        props: {
          state: 'planning',
          method,
          question: 'What does the corpus say?',
          plan: { question: 'What does the corpus say?', method } as never,
          statusDetail: 'Reading the question and finding the works that answer it',
        },
      })
      await wrapper.setProps({
        state: 'done',
        reportFinishing: true,
        statusDetail: 'The report is ready — bringing it into view',
        statusFlavour: 'Opening the finished research report',
      })
      await wrapper.vm.$nextTick()
      const planning = wrapper.get('[data-testid="research-flow-planning"]')
      expect(planning.text()).not.toContain('The report is ready')
      expect(planning.text()).not.toContain('Research complete.')
      expect(planning.get('[data-testid="research-flow-status"]').text()).toContain(
        'Reading the question and finding the works that answer it',
      )
      wrapper.unmount()
    },
  )

  it.each(METHOD_ORDER)(
    'morphs a finished %s review panel into the review card',
    async (method) => {
      const wrapper = mount(ResearchFlowStack, {
        props: {
          state: 'reviewing',
          method,
          total: methodShowsPlan(method) ? 2 : 0,
          questions: methodShowsPlan(method) ? ['A?', 'B?'] : [],
          plan: { question: 'What does the corpus say?', method } as never,
          revision: 1,
          facts: { text: 'Check citations.' },
        },
      })
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(true)
      await wrapper.setProps({ state: 'done' })
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(true)
      expect(wrapper.get('.phase-wrap').classes()).toContain('phase-morphing')
      expect(wrapper.find('[data-testid="research-flow-morph-review"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
      vi.advanceTimersByTime(960)
      await wrapper.vm.$nextTick()
      vi.advanceTimersByTime(300)
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(false)
      expect(wrapper.emitted('phase-settled')).toBeUndefined()
      vi.advanceTimersByTime(400)
      await wrapper.vm.$nextTick()
      expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(methodShowsPlan(method))
      expect(wrapper.emitted('phase-settled')).toHaveLength(1)
      wrapper.unmount()
    },
  )

  it('collapses an open plan card and drops the completed rows when a run finishes', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'reviewing',
        total: 2,
        questions: ['A?', 'B?'],
        plan,
        revision: 1,
        facts: { text: 'Check citations.' },
      },
    })
    const trigger = wrapper.get('[data-testid="research-plan-fold-trigger"]')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    await wrapper.setProps({ state: 'done' })
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(960 + 300)
    await wrapper.vm.$nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    vi.advanceTimersByTime(400)
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-review"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-plan"]').exists()).toBe(true)
    expect(wrapper.emitted('phase-settled')).toHaveLength(1)
    wrapper.unmount()
  })

  it('does not reanimate earlier completed green rows when the next working panel appears', async () => {
    vi.useFakeTimers()
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['A?', 'B?', 'C?'],
        plan,
        finished: 1,
        facts: { sub_question_index: 2, sub_question_text: 'B?', phase: 'reading', text: 'Reading.' },
      },
    })
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(320)
    await wrapper.vm.$nextTick()
    const firstRow = wrapper.get('[data-testid="research-flow-collapsed-sub-1"]').element.parentElement?.parentElement
    const beforeClass = firstRow?.className ?? ''
    expect(beforeClass).toContain('row-open')
    await wrapper.setProps({ finished: 2, facts: { sub_question_index: 2, sub_question_text: 'B?' } })
    vi.advanceTimersByTime(2499)
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(1)
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(960)
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(300)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-expand')
    expect(wrapper.get('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(true)
    const afterRow = wrapper.get('[data-testid="research-flow-collapsed-sub-1"]').element.parentElement?.parentElement
    expect(afterRow).toBe(firstRow)
    expect(afterRow?.className ?? '').toBe(beforeClass)
    wrapper.unmount()
  })

  it('hands the most recently completed green row over from the morph overlay without replaying its entry animation', async () => {
    vi.useFakeTimers()
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['A?', 'B?', 'C?'],
        plan,
        finished: 1,
        facts: { sub_question_index: 2, sub_question_text: 'B?', phase: 'reading', text: 'Reading.' },
      },
    })
    await wrapper.vm.$nextTick()
    await wrapper.setProps({ finished: 2, facts: { sub_question_index: 2, sub_question_text: 'B?' } })
    vi.advanceTimersByTime(2499)
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(1)
    await wrapper.vm.$nextTick()
    vi.advanceTimersByTime(960)
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="research-flow-morph-sub-2"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(300)
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(true)
    const row = wrapper.get('[data-testid="research-flow-collapsed-sub-2"]').element.parentElement?.parentElement
    expect(row?.className ?? '').toContain('flow-row-settled')
    expect(wrapper.get('.phase-wrap').classes()).toContain('phase-expand')
    expect(wrapper.find('[data-testid="research-flow-morph-sub-2"]').exists()).toBe(false)
    vi.advanceTimersByTime(500)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('.phase-wrap').classes()).not.toContain('phase-expand')
    wrapper.unmount()
  })

  it('lets the reviewing panel grow instead of clipping multi-line questions', async () => {
    const question =
      'What did the Ghanaian independence leadership expect independence itself to deliver — economic development, industrialisation, unity of the Gold Coast and Togoland, or continental federation — and how did Cold War alignment choices bear on those expectations?'
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'reviewing',
        total: 1,
        questions: [question],
        revision: 1,
        facts: { text: 'Asking whether the party is defined rather than developed.' },
      },
    })
    const review = wrapper.get('[data-testid="research-flow-review"]')
    expect(review.classes()).toContain('min-h-56')
    expect(review.classes()).not.toContain('h-56')
    expect(review.find('[data-testid="research-flow-review-version"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('does not echo an active sub-question as the review heading note or status', async () => {
    const question = 'What organisational forms did the movement take?'
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'reviewing',
        total: 1,
        questions: [question],
        revision: 1,
        facts: { text: question, sub_question_text: question },
      },
    })
    const review = wrapper.get('[data-testid="research-flow-review"]')
    const workingOn = review.get('[data-testid="research-flow-working-on"]').text()
    expect(workingOn).not.toContain('—')
    expect(workingOn).not.toContain('organisational forms did the movement')
    wrapper.unmount()
  })

  it('collapses earlier revision rounds into green write and review rows', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'reviewing',
        total: 2,
        questions: ['A?', 'B?'],
        plan,
        revision: 2,
        facts: { text: 'Fix citations.' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-collapsed-write-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-review-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-write"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-flow-review"]').text()).toContain('Reviewing draft version 2')
    wrapper.unmount()
  })

  it('titles the plan, write, and review rows from the plan topic', async () => {
    const topicPlan = {
      sub_questions: [
        { id: 'sq1', text: 'What changed in 1867?' },
        { id: 'sq2', text: 'Who held the land?' },
      ],
      concepts: [{ id: 'c1', term: 'Houthi movement (Ansar Allah)', kind: 'actor' }],
    } as never
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'done',
        total: 2,
        questions: ['What changed in 1867?', 'Who held the land?'],
        plan: topicPlan,
        revision: 2,
      },
    })
    const planCard = wrapper.get('[data-testid="research-plan"]')
    const planTrigger = planCard.get('[data-testid="research-plan-fold-trigger"]')
    expect(planTrigger.text()).toContain('Research Plan')
    expect(planTrigger.text()).toContain('This plan is complete and can no longer be modified.')
    const writeOne = wrapper.get('[data-testid="research-flow-collapsed-write-1"]')
    expect(writeOne.text()).toContain('Draft report on 2 questions about Houthi movement')
    const reviewOne = wrapper.get('[data-testid="research-flow-collapsed-review-1"]')
    expect(reviewOne.text()).toContain('Reviewed draft version 1 of Houthi movement')
    expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-collapsed-review-2"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it.each(METHOD_ORDER)('draws a research plan card on a finished %s run only when the method has a plan', (method) => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'done',
        method,
        total: 0,
        questions: [],
        plan: {
          question: 'How does the Party manage labour unrest?',
          method,
        } as never,
        revision: 1,
      },
    })
    if (methodShowsPlan(method)) {
      expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="research-plan-fold-trigger"]').exists()).toBe(true)
    } else {
      expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(false)
      expect(wrapper.text()).not.toContain('Research Plan')
      expect(wrapper.get('[data-testid="research-flow-collapsed-write"]').text()).toContain('1.')
      expect(wrapper.get('[data-testid="research-flow-collapsed-review"]').text()).toContain('2.')
    }
    wrapper.unmount()
  })

  it('keeps completed rows and shows a terminal line on failure and cancellation', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'cancelled',
        total: 3,
        questions: ['A?', 'B?', 'C?'],
        plan,
        finished: 2,
        facts: { sub_question_index: 3 },
      },
    })
    expect(wrapper.find('[data-testid="research-plan"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-flow-terminal-cancelled"]').text()).toContain('Research stopped.')
    await wrapper.setProps({ state: 'failed', facts: { text: 'The corpus could not be searched.' } })
    expect(wrapper.get('[data-testid="research-flow-terminal-failed"]').text()).toContain('The corpus could not be searched.')
    wrapper.unmount()
  })

  it('shows the report finishing handoff panel instead of the done terminal line', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'done',
        total: 2,
        questions: ['A?', 'B?'],
        plan,
        finished: 2,
        statusDetail: 'The report is ready — bringing it into view',
        statusFlavour: 'Opening the finished research report',
        reportFinishing: true,
      },
    })
    expect(wrapper.find('[data-testid="research-flow-report-finishing"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-terminal-done"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('The report is ready — bringing it into view')
    expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(true)
    await wrapper.setProps({ reportFinishing: false, statusDetail: '', statusFlavour: '' })
    expect(wrapper.find('[data-testid="research-flow-report-finishing"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-flow-terminal-done"]').text()).toContain('Research complete.')
    wrapper.unmount()
  })

  it('shows the planning terminal with typed status, flavour, and question', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'planning',
        statusDetail: 'Drafting sub-questions from the question',
        statusFlavour: 'Working out how to answer this',
        question: 'What changed in 1867?',
        typing: true,
      },
    })
    const planning = wrapper.get('[data-testid="research-flow-planning"]')
    expect(planning.text()).toContain('Drafting sub-questions from the question')
    vi.advanceTimersByTime(28 * 'Working out how to answer this'.length + 28)
    await wrapper.vm.$nextTick()
    expect(planning.text()).toContain('Working out how to answer this')
    expect(planning.get('[data-testid="research-flow-working-on"]').text()).toContain('What changed in 1867?')
        wrapper.unmount()
  })

  it('announces the first working panel when harvesting begins from planning', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'planning',
        question: 'What changed in 1867?',
      },
    })
    await wrapper.setProps({
      state: 'harvesting',
      total: 2,
      questions: ['A?', 'B?'],
      plan,
    })
    expect(wrapper.emitted('phase-settled')).toHaveLength(1)
    wrapper.unmount()
  })

  it('never leaves the status line empty above the substatus', () => {
    const wrapper = mount(ResearchFlowStack, {
      props: { state: 'planning', question: 'What changed in 1867?', statusDetail: '', statusFlavour: 'Working out how to answer this' },
    })
    const status = wrapper.get('[data-testid="research-flow-status"]')
    expect(status.text().trim().length).toBeGreaterThan(0)
    wrapper.unmount()
  })

  it('uses the method-specific planning fallback in the status panel', () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'planning',
        question: 'What changed in 1867?',
        method: 'literature-review',
        statusDetail: '',
        statusFlavour: '',
      },
    })
    expect(wrapper.get('[data-testid="research-flow-status"]').text()).toContain(
      'Building the in-depth research plan and sketching questions',
    )
    wrapper.unmount()
  })

  it('animates only the status line and types the flavour without moving the question', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: { state: 'planning', question: 'What changed in 1867?', statusDetail: 'Raising questions', statusFlavour: 'Working out how to answer this' },
    })
    const working = wrapper.get('[data-testid="research-flow-working-on"]')
    expect(working.classes()).not.toContain('status-shimmer')
    expect(wrapper.get('[data-testid="research-flow-status"]').classes()).toContain('status-shimmer')
    expect(wrapper.find('[data-testid="research-flow-status-measure"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-flow-flavour"]').text()).toBe('')
    vi.advanceTimersByTime(28 * 8)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('[data-testid="research-flow-flavour"]').text().length).toBeGreaterThan(0)
    wrapper.unmount()
  })

  it('renders active reading, writing, and review panels inside the terminal shell', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1, sub_question_text: 'A?' },
      },
    })
    expect(wrapper.get('[data-testid="research-flow-reading"]').classes()).toContain('research-terminal-panel')
    await wrapper.setProps({ state: 'writing', facts: { sub_question_index: 1 } })
    await vi.advanceTimersByTimeAsync(3500)
    expect(wrapper.get('[data-testid="research-flow-writing"]').classes()).toContain('research-terminal-panel')
    await wrapper.setProps({ state: 'reviewing', revision: 1, facts: { text: 'Check citations.' } })
    await vi.advanceTimersByTimeAsync(1800)
    expect(wrapper.get('[data-testid="research-flow-review"]').classes()).toContain('research-terminal-panel')
    wrapper.unmount()
  })

  it('scrolls the passage slowly across the dwell and resets on the next passage', async () => {
    let clock = 0
    const nowSpy = vi.spyOn(performance, 'now').mockImplementation(() => clock)
    const raf = vi.spyOn(globalThis, 'requestAnimationFrame').mockImplementation((cb) => {
      clock += 16
      return setTimeout(() => cb(clock), 16) as unknown as number
    })
    const cancel = vi.spyOn(globalThis, 'cancelAnimationFrame').mockImplementation((id) => {
      clearTimeout(id as unknown as ReturnType<typeof setTimeout>)
    })
    try {
      const wrapper = mount(ResearchFlowStack, {
        props: {
          state: 'harvesting',
          total: 1,
          questions: ['A?'],
          plan,
          facts: { sub_question_index: 1 },
          passages: [
            {
              title: 'Work',
              text: 'one two three four five six seven eight nine ten eleven twelve.',
            },
          ],
        },
      })
      await wrapper.vm.$nextTick()
      await wrapper.vm.$nextTick()
      let scrollTop = 0
      const scrollHeight = 500
      const clientHeight = 120
      const scrollHeightDescriptor = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'scrollHeight')
      const clientHeightDescriptor = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'clientHeight')
      const scrollTopDescriptor = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'scrollTop')
      Object.defineProperty(HTMLElement.prototype, 'scrollHeight', {
        get: () => scrollHeight,
        configurable: true,
      })
      Object.defineProperty(HTMLElement.prototype, 'clientHeight', {
        get: () => clientHeight,
        configurable: true,
      })
      Object.defineProperty(HTMLElement.prototype, 'scrollTop', {
        get: () => scrollTop,
        set: (value: number) => {
          scrollTop = value
        },
        configurable: true,
      })
      try {
        await wrapper.setProps({ state: 'writing' })
        await wrapper.setProps({ state: 'harvesting' })
        await vi.advanceTimersByTimeAsync(2400)
        expect(scrollTop).toBeGreaterThan(0)
        expect(wrapper.get('[data-testid="research-flow-passage"]').classes()).toContain('passage-scroll')
        expect(wrapper.get('[data-testid="research-flow-passage"]').text()).toBe(
          'one two three four five six seven eight nine ten eleven twelve.',
        )
        expect(wrapper.find('[data-testid="research-flow-passage-revealed"]').exists()).toBe(false)
      } finally {
        if (scrollHeightDescriptor) Object.defineProperty(HTMLElement.prototype, 'scrollHeight', scrollHeightDescriptor)
        if (clientHeightDescriptor) Object.defineProperty(HTMLElement.prototype, 'clientHeight', clientHeightDescriptor)
        if (scrollTopDescriptor) Object.defineProperty(HTMLElement.prototype, 'scrollTop', scrollTopDescriptor)
      }
      wrapper.unmount()
    } finally {
      raf.mockRestore()
      cancel.mockRestore()
      nowSpy.mockRestore()
    }
  })

  it('shows full question text on completed sub-question rows and no tooltip or title flashes', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 2,
        questions: ['What changed in 1867?', 'Who held the land?'],
        plan,
        finished: 1,
        facts: { sub_question_index: 2, sub_question_text: 'Who held the land?' },
      },
    })
    const row = wrapper.get('[data-testid="research-flow-collapsed-sub-1"]')
    expect(row.text()).toContain('What changed in 1867?')
    expect(row.text()).not.toContain('Sub-question 1')
    expect(wrapper.find('[title]').exists()).toBe(false)
    expect(wrapper.find('[data-slot="tooltip-trigger"]').exists()).toBe(false)
    expect(wrapper.find('[data-slot="tooltip-content"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps completed sub-question rows after an event omits the index', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['What changed in 1867?', 'Who held the land?', 'Why did it end?'],
        plan,
        finished: 2,
        facts: { sub_question_index: 3, sub_question_text: 'Why did it end?' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(true)
    await wrapper.setProps({ facts: { phase: 'reading', text: 'Reading 2 passages.' } })
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-flow-reading"]').text()).toContain('Reading 2 passages.')
    wrapper.unmount()
  })

  it('puts the visual-order current question at the top of the active panel', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 2,
        questions: ['What changed in 1867?', 'Who held the land?'],
        plan,
        finished: 1,
        facts: { sub_question_index: 2, sub_question_text: 'Who held the land?' },
      },
    })
    const reading = wrapper.get('[data-testid="research-flow-reading"]')
    expect(reading.get('[data-testid="research-flow-working-on"]').text()).toContain('Who held the land?')
    expect(reading.text().indexOf('Who held the land?')).toBeLessThan(
      reading.text().indexOf('Reading sources…'),
    )
    wrapper.unmount()
  })

  it('shows the visual-order question while concurrent sub-questions report progress', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 3,
        questions: ['What changed in 1867?', 'Who held the land?', 'Why did it end?'],
        plan,
        finished: 0,
        facts: { sub_question_index: 3, sub_question_text: 'Why did it end?', phase: 'reading', text: 'Reading 2 passages.' },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-flow-collapsed-sub-2"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-flow-working-on"]').text()).toContain('What changed in 1867?')
    wrapper.unmount()
  })

  it('toggles the passage panel with a smooth collapse button', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1 },
        passages: [{ title: 'Work', text: 'A full passage to read.' }],
      },
    })
    const toggle = wrapper.get('[data-testid="research-flow-passage-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('.passage-collapse').classes()).toContain('is-open')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('.passage-collapse').classes()).not.toContain('is-open')
    await toggle.trigger('click')
    expect(wrapper.find('.passage-collapse').classes()).toContain('is-open')
    wrapper.unmount()
  })

  it('keeps the active panels at fixed heights and renders theme-token monospace chrome', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1 },
      },
    })
    const reading = wrapper.get('[data-testid="research-flow-reading"]')
    expect(reading.classes()).toContain('h-[21.5rem]')
    expect(reading.classes()).toContain('font-mono')
    expect(reading.classes()).toContain('border-border')
    expect(reading.find('[data-testid="research-terminal-phase"]').exists()).toBe(false)
    await wrapper.setProps({ state: 'writing', facts: { sub_question_index: 1 } })
    await vi.advanceTimersByTimeAsync(3500)
    expect(wrapper.get('[data-testid="research-flow-writing"]').classes()).toContain('min-h-56')
    expect(wrapper.get('[data-testid="research-flow-writing"]').classes()).not.toContain('h-56')
    wrapper.unmount()
  })

  it('shimmers the locating-passage line with a pulsing dot until a passage arrives', async () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'harvesting',
        total: 1,
        questions: ['A?'],
        plan,
        facts: { sub_question_index: 1 },
      },
    })
    expect(wrapper.find('[data-testid="research-flow-locating-dot"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-flow-passage-title"]').classes()).toContain('status-shimmer')
    await wrapper.setProps({ passages: [{ title: 'A real passage', text: 'Text.' }] })
    expect(wrapper.find('[data-testid="research-flow-locating-dot"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-flow-passage-title"]').classes()).not.toContain('status-shimmer')
    wrapper.unmount()
  })

  it('numbers and tints completed phase cards, with the plan card green and collapsible', () => {
    const wrapper = mount(ResearchFlowStack, {
      props: {
        state: 'done',
        total: 2,
        questions: ['A?', 'B?'],
        plan,
        revision: 2,
      },
    })
    const planCard = wrapper.get('[data-testid="research-plan"]')
    const planTrigger = planCard.get('[data-testid="research-plan-fold-trigger"]')
    expect(planTrigger.classes().some((name) => name.includes('emerald'))).toBe(true)
    expect(planTrigger.classes().some((name) => name.includes('blue'))).toBe(false)
    expect(planCard.get('[data-testid="research-plan-fold-check"]').classes()).toContain('bg-emerald-600')
    expect(planCard.find('[data-testid="research-plan-fold-chevron"]').exists()).toBe(true)
    const subOne = wrapper.get('[data-testid="research-flow-collapsed-sub-1"]')
    expect(subOne.classes()).toContain('research-flow-row-complete')
    expect(subOne.find('[data-testid="research-flow-plan-chevron"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-flow-collapsed-number-sub-1"]').text()).toBe('2.')
    expect(wrapper.get('[data-testid="research-flow-collapsed-number-sub-2"]').text()).toBe('3.')
    const writeOne = wrapper.get('[data-testid="research-flow-collapsed-write-1"]')
    expect(writeOne.text()).toContain('4.')
    const reviewOne = wrapper.get('[data-testid="research-flow-collapsed-review-1"]')
    expect(reviewOne.text()).toContain('5.')
    expect(wrapper.get('[data-testid="research-flow-collapsed-write"]').text()).toContain('6.')
    expect(wrapper.find('[data-testid="research-flow-collapsed-review"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('dwells 10-20 seconds per background-completed question scaled by passage length', async () => {
    const measure = async (passages: { title: string; text: string }[]): Promise<number> => {
      const wrapper = mount(ResearchFlowStack, {
        props: {
          state: 'harvesting',
          total: 4,
          questions: ['A?', 'B?', 'C?', 'D?'],
          plan,
          finished: 1,
          facts: { sub_question_index: 2, sub_question_text: 'B?', phase: 'reading', text: 'Reading 2 passages.' },
          passages,
        },
      })
      await wrapper.setProps({
        finished: 4,
        facts: { sub_question_index: 2, sub_question_text: 'B?', phase: 'reading', text: 'Reading 2 passages.' },
      })
      let elapsed = 0
      while (elapsed < 20000) {
        vi.advanceTimersByTime(250)
        elapsed += 250
        await wrapper.vm.$nextTick()
        if (wrapper.get('.phase-wrap').classes().includes('phase-morphing')) break
      }
      wrapper.unmount()
      return elapsed
    }
    const shortDwell = await measure([{ title: 'Work', text: 'Short passage.' }])
    const longDwell = await measure([
      { title: 'Work', text: 'The committee reviewed the evidence carefully. '.repeat(60) },
    ])
    expect(shortDwell).toBeGreaterThanOrEqual(10000)
    expect(longDwell).toBeLessThanOrEqual(20000)
    expect(longDwell).toBeGreaterThan(shortDwell)
  })
})
