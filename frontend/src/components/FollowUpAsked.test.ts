// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import FollowUpAsked from './FollowUpAsked.vue'

describe('FollowUpAsked', () => {
  it('says the report is focused on the question the reader typed', () => {
    const typed = mount(FollowUpAsked, {
      props: { content: 'Widen this to reception.' },
    })
    const banner = typed.get('[data-testid="follow-up-asked-question"]')
    expect(banner.attributes('aria-readonly')).toBe('true')
    expect(banner.text()).toContain('This research report is focused on answering your question.')
    expect(banner.text()).toContain('Widen this to reception.')
    expect(typed.find('textarea').exists()).toBe(false)
    expect(typed.find('input').exists()).toBe(false)

    const aimsOnly = mount(FollowUpAsked, {
      props: { content: 'Please address these open questions:\n- What remains?' },
    })
    expect(aimsOnly.find('[data-testid="follow-up-asked-question"]').exists()).toBe(false)
  })

  it('says the report is focused on answering each open question and resolving each disagreement', () => {
    const wrapper = mount(FollowUpAsked, {
      props: {
        content: [
          'Resolve these disagreements from the earlier report:',
          '- Resolve the disagreement over Scale: It rose. (against It fell.)',
          '',
          'Please address these open questions:',
          '- What remains?',
        ].join('\n'),
      },
    })
    const disagreement = wrapper.get('[data-testid="follow-up-asked-disagreement"]')
    expect(disagreement.attributes('aria-readonly')).toBe('true')
    expect(disagreement.text()).toContain(
      'This research report is focused on resolving this disagreement.',
    )
    expect(disagreement.text()).toContain('Scale')
    expect(disagreement.text()).toContain('It rose.')
    expect(disagreement.text()).toContain('It fell.')
    expect(disagreement.find('button').exists()).toBe(false)

    const question = wrapper.get('[data-testid="follow-up-asked-open-question"]')
    expect(question.attributes('aria-readonly')).toBe('true')
    expect(question.text()).toContain(
      'This research report is focused on answering this open question.',
    )
    expect(question.text()).toContain('What remains?')
    expect(question.find('button').exists()).toBe(false)
  })
})

