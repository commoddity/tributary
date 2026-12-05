// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchReportView from './ResearchReportView.vue'

const report = {
  summary: 'It narrowed.',
  partial: false,
  sections: [
    {
      id: 'q1',
      title: 'Early use',
      blocks: [{ text: 'It named a relation.', footnotes: [1] }],
    },
  ],
  synthesis: [],
  contradictions: [
    { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Both survive.' },
  ],
  open_questions: ['Which edition?'],
  sources: [
    {
      n: 1,
      title: 'River Notes',
      kind: 'article',
      authors: ['A. Writer'],
      source_name: 'Example Gazette',
      section_path: ['Part I'],
      deep_link: 'https://example.org/read#a',
      source_link: '',
      quote: 'It named a relation.',
      truncated: false,
    },
    {
      n: 2,
      title: '',
      kind: 'book',
      authors: [],
      source_name: '',
      section_path: [],
      deep_link: '',
      source_link: 'https://example.org/book.epub',
      quote: 'It fell.',
      truncated: true,
    },
  ],
}

describe('ResearchReportView', () => {
  it('renders sections, markers, contradictions and sources', () => {
    const wrapper = mount(ResearchReportView, { props: { report } })
    expect(wrapper.text()).toContain('It named a relation.')
    expect(wrapper.find('a[aria-label="Footnote 1"]').attributes('href')).toBe('#footnote-1')
    expect(wrapper.get('#footnote-1').text()).toContain('A. Writer')
    expect(wrapper.get('[data-testid="report-contradictions"]').text()).toContain('against')
    expect(wrapper.text()).toContain('Which edition?')
    expect(wrapper.text()).toContain('section supplied in part')
    expect(wrapper.text()).toContain('Open original')
  })

  it('offsets the export buttons to the job', () => {
    const wrapper = mount(ResearchReportView, { props: { report, jobId: 'abc' } })
    const exports = wrapper.get('[data-testid="report-exports"]')
    expect(exports.html()).toContain('/v1/research/abc/export.md')
    expect(exports.html()).toContain('/v1/research/abc/export.epub')
  })

  it('marks a partial report', () => {
    const wrapper = mount(ResearchReportView, { props: { report: { ...report, partial: true } } })
    expect(wrapper.get('[data-testid="report-partial"]').text()).toContain('Partial report')
  })

  it('renders an empty report without crashing', () => {
    const wrapper = mount(ResearchReportView, {
      props: { report: { summary: '', partial: false, sections: [], synthesis: [], contradictions: [], open_questions: [], sources: [] } },
    })
    expect(wrapper.text().trim()).toBe('')
  })
})
