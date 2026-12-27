// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchReportGaps from './ResearchReportGaps.vue'

const questions = ['Which edition?', 'What would settle it?']

function mountGaps(props: Record<string, unknown> = {}) {
  return mount(ResearchReportGaps, {
    props: { contradictions: [], questions, citations: [], ...props },
    attachTo: document.body,
  })
}

describe('ResearchReportGaps open questions', () => {
  it('offers a pen and a red trash control on every question', () => {
    const wrapper = mountGaps()
    expect(wrapper.findAll('[data-testid="research-report-open-question-edit"]')).toHaveLength(2)
    const dismiss = wrapper.findAll('[data-testid="research-report-open-question-dismiss"]')[0]!
    expect(dismiss.classes().join(' ')).toContain('text-red-600')
    expect(dismiss.find('svg').exists()).toBe(true)
    wrapper.unmount()
  })

  it('rewrites a question through the pen and emits the change', async () => {
    const wrapper = mountGaps()
    await wrapper.findAll('[data-testid="research-report-open-question-edit"]')[0]!.trigger('click')

    const draft = wrapper.get('[data-testid="research-report-open-question-draft"]')
    expect((draft.element as HTMLTextAreaElement).value).toBe('Which edition?')
    await draft.setValue('Which edition of the Critique?')
    await wrapper.get('[data-testid="research-report-open-question-save"]').trigger('click')

    expect(wrapper.emitted('edit-question')).toEqual([['Which edition?', 'Which edition of the Critique?']])
    wrapper.unmount()
  })

  it('cancels an edit without emitting', async () => {
    const wrapper = mountGaps()
    await wrapper.findAll('[data-testid="research-report-open-question-edit"]')[0]!.trigger('click')
    await wrapper.get('[data-testid="research-report-open-question-draft"]').setValue('Something else')
    await wrapper.get('[data-testid="research-report-open-question-cancel"]').trigger('click')

    expect(wrapper.emitted('edit-question')).toBeUndefined()
    expect(wrapper.text()).toContain('Which edition?')
    wrapper.unmount()
  })

  it('ignores a blank rewrite', async () => {
    const wrapper = mountGaps()
    await wrapper.findAll('[data-testid="research-report-open-question-edit"]')[0]!.trigger('click')
    await wrapper.get('[data-testid="research-report-open-question-draft"]').setValue('   ')
    await wrapper.get('[data-testid="research-report-open-question-save"]').trigger('click')
    expect(wrapper.emitted('edit-question')).toBeUndefined()
    wrapper.unmount()
  })

  it('emits a dismissal from the trash control', async () => {
    const wrapper = mountGaps()
    await wrapper.findAll('[data-testid="research-report-open-question-dismiss"]')[1]!.trigger('click')
    expect(wrapper.emitted('dismiss-question')).toEqual([['What would settle it?']])
    wrapper.unmount()
  })

  it('hides a dismissed question and shows a rewritten one', () => {
    const wrapper = mountGaps({
      dismissedQuestions: ['What would settle it?'],
      editedQuestions: { 'Which edition?': 'Which edition of the Critique?' },
    })
    expect(wrapper.text()).not.toContain('What would settle it?')
    expect(wrapper.text()).toContain('Which edition of the Critique?')
    expect(wrapper.findAll('[data-testid="research-report-open-question"]')).toHaveLength(1)
    wrapper.unmount()
  })

  it('draws no still-open block once every question is dismissed', () => {
    const wrapper = mountGaps({ dismissedQuestions: questions })
    expect(wrapper.find('[data-testid="research-report-still-open"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('reads as a notification in report mode and opens Continue report from the card', async () => {
    const wrapper = mountGaps({
      mode: 'notify',
      contradictions: [{ claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Scale' }],
      citations: [
        { n: 1, quote: 'rose', title: 'River Notes' },
        { n: 2, quote: 'fell', title: 'Other Notes' },
      ],
    })
    expect(wrapper.find('[data-testid="research-report-disagreement-toggle"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-report-open-question-edit"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Continue report')
    await wrapper.get('[data-testid="research-report-open-question"]').trigger('click')
    expect(wrapper.emitted('open-continue')?.[0]).toEqual([{ kind: 'question', question: 'Which edition?' }])
    wrapper.unmount()
  })
})
