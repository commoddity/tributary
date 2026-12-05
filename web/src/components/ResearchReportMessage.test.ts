// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchReportMessage from './ResearchReportMessage.vue'

const payload = {
  job_id: 'job-1',
  partial: false,
  unanswered: [],
  summary: 'It narrowed.',
  exports: {
    markdown: '/v1/research/job-1/export.md',
    html: '/v1/research/job-1/export.html',
    epub: '/v1/research/job-1/export.epub',
  },
  contradictions: [
    { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Both survive.' },
  ],
  open_questions: ['Which edition?'],
}

const citations = [
  {
    n: 1,
    quote: 'It named a relation.',
    title: 'River Notes',
    source_name: 'Example Gazette',
    authors: ['A. Writer'],
  },
]

function mountReport(props: Record<string, unknown>) {
  return mount(ResearchReportMessage, { props: props as never })
}

describe('ResearchReportMessage', () => {
  it('renders the answer and three download links', () => {
    const wrapper = mountReport({ payload, citations, content: 'The term narrowed [1].' })
    const links = wrapper.get('[data-testid="research-report-exports"]').findAll('a')
    expect(links.map((a) => a.text())).toEqual(['Markdown', 'Print / PDF', 'EPUB'])
    expect(links[0].attributes('href')).toBe('/v1/research/job-1/export.md')
  })

  it('names the sub-questions the corpus could not answer', () => {
    const wrapper = mountReport({
      payload: { ...payload, unanswered: ['What did independence change?'] },
      citations,
      content: 'The term narrowed [1].',
    })
    expect(wrapper.get('[data-testid="research-report-unanswered"]').text()).toContain(
      'What did independence change?',
    )
  })

  it('marks a partial report', () => {
    const wrapper = mountReport({ payload: { ...payload, partial: true }, citations, content: 'x [1].' })
    expect(wrapper.text()).toContain('cut short')
  })

  it('shows contradictions with a citation on each side', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    const text = wrapper.get('[data-testid="research-report-contradictions"]').text()
    expect(text).toContain('[1]')
    expect(text).toContain('[2]')
  })
})
