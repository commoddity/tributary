// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchReportMessage from './ResearchReportMessage.vue'

const citations = [
  { n: 1, quote: 'It named a relation.', title: 'River Notes', source_name: 'Example Gazette' },
]

describe('ResearchReportMessage glossary', () => {
  it('renders a collapsed Terms (N) disclosure before the summary', async () => {
    const wrapper = mount(ResearchReportMessage, {
      props: {
        payload: {
          job_id: 'job-1',
          summary: 'It narrowed [1].',
          sections: [],
          glossary: [
            { term: 'FRELIMO', definition: 'The Mozambique Liberation Front.' },
            { term: 'RENAMO', definition: 'Mozambican National Resistance.' },
          ],
        },
        citations,
        content: 'It narrowed [1].',
      },
    })
    const trigger = wrapper.get('[data-testid="research-report-glossary-trigger"]')
    expect(trigger.text()).toContain('Terms (2)')
    expect(wrapper.find('[data-testid="research-report-glossary-list"]').exists()).toBe(false)
    await trigger.trigger('click')
    const list = wrapper.get('[data-testid="research-report-glossary-list"]')
    expect(list.text()).toContain('FRELIMO')
    expect(list.text()).toContain('The Mozambique Liberation Front.')
  })

  it('omits the Terms disclosure when the report has no glossary', () => {
    const wrapper = mount(ResearchReportMessage, {
      props: {
        payload: { job_id: 'job-1', summary: 'It narrowed [1].', sections: [] },
        citations,
        content: 'It narrowed [1].',
      },
    })
    expect(wrapper.find('[data-testid="research-report-glossary"]').exists()).toBe(false)
  })
})
