// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchReportMessage from './ResearchReportMessage.vue'

const citations = [
  { n: 1, quote: 'It named a relation.', title: 'River Notes', source_name: 'Example Gazette' },
]

describe('ResearchReportMessage glossary', () => {
  it('omits the Terms disclosure even when the report carries a glossary', () => {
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
    expect(wrapper.find('[data-testid="research-report-glossary"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-report-glossary-trigger"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Terms (2)')
    expect(wrapper.get('[data-testid="research-report-heading"]').exists()).toBe(true)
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
