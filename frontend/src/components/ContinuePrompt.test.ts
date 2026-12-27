// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ContinuePrompt from './ContinuePrompt.vue'

describe('ContinuePrompt', () => {
  it('keeps an ordinary question as plain text', () => {
    const wrapper = mount(ContinuePrompt, { props: { content: 'What made the concept useful?' } })
    expect(wrapper.text()).toBe('What made the concept useful?')
    expect(wrapper.find('[data-testid="follow-up-asked-question"]').exists()).toBe(false)
  })

  it('keeps a framed follow-up as headings and bullets', () => {
    const wrapper = mount(ContinuePrompt, {
      props: {
        content: [
          'Widen this to reception.',
          '',
          'Please address these open questions:',
          '- What remains?',
        ].join('\n'),
      },
    })
    expect(wrapper.get('[data-testid="continue-prompt"]').text()).toContain('Widen this to reception.')
    expect(wrapper.get('[data-testid="continue-prompt"]').text()).toContain(
      'Please address these open questions:',
    )
    expect(wrapper.get('[data-testid="continue-prompt"] li').text()).toBe('What remains?')
    expect(wrapper.find('[data-testid="follow-up-asked"]').exists()).toBe(false)
  })
})
