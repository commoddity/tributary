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
  {
    n: 2,
    quote: 'It fell.',
    title: 'Other Notes',
    source_name: 'Example Gazette',
    authors: ['B. Writer'],
  },
]

function mountReport(props: Record<string, unknown>) {
  return mount(ResearchReportMessage, { props: props as never })
}

describe('ResearchReportMessage', () => {
  it('offers the three exports as buttons, never as unauthenticated links', () => {
    const wrapper = mountReport({ payload, citations, content: 'The term narrowed [1].' })
    const controls = wrapper.get('[data-testid="research-report-exports"]')
    expect(controls.findAll('a')).toHaveLength(0)
    const buttons = controls.findAll('button')
    expect(buttons.map((b) => b.text())).toEqual(['Markdown', 'Print / PDF', 'EPUB'])
    expect(buttons[0].attributes('type')).toBe('button')
  })

  it('emits the format when an export is asked for', async () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    const epub = wrapper
      .get('[data-testid="research-report-exports"]')
      .findAll('button')
      .find((b) => b.text() === 'EPUB')
    await epub?.trigger('click')
    expect(wrapper.emitted('export')).toEqual([['epub']])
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

  it('shows contradictions as chips on each side', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    const text = wrapper.get('[data-testid="research-report-contradictions"]').text()
    expect(text).toContain('It rose.')
    expect(text).toContain('It fell.')
    const chips = wrapper
      .findAll('[data-testid="research-report-contradictions"] button')
      .filter((button) => /^\[[0-9]+\]$/.test(button.text().trim()))
    expect(chips.map((chip) => chip.text().trim())).toEqual(['[1]', '[2]'])
  })

  it('says what a continued report extends', () => {
    const wrapper = mountReport({
      payload: { ...payload, continues: 'This report continues an earlier one on: Why?' },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.get('[data-testid="research-report-continues"]').text()).toContain('Why?')
  })

  it('says nothing about continuing on a first report', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    expect(wrapper.find('[data-testid="research-report-continues"]').exists()).toBe(false)
  })

  it('says a revised report was rewritten', () => {
    const wrapper = mountReport({
      payload: { ...payload, revision: 3 },
      citations,
      content: 'x [1].',
    })
    const note = wrapper.get('[data-testid="research-report-revision"]').text()
    expect(note).toContain('Version 3')
    expect(note).toMatch(/rewritten|review/i)
  })

  it('says nothing about revisions on a first report', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    expect(wrapper.find('[data-testid="research-report-revision"]').exists()).toBe(false)
  })

  it('heads a compiled report as one', () => {
    const wrapper = mountReport({ payload: { ...payload, compiled: true }, citations, content: 'x [1].' })
    const heading = wrapper.text()
    expect(heading).toContain('Compiled report')
    expect(heading).not.toContain('Research result')
  })
})
