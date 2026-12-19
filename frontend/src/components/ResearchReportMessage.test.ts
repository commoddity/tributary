// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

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

/** mountSettled waits for the markdown renderer, which parses on a promise, so a
 * test can read the prose it draws rather than an empty container. */
async function mountSettled(props: Record<string, unknown>, expectText: string) {
  const wrapper = mountReport(props)
  await flushPromises()
  await vi.waitFor(() => {
    expect(wrapper.text()).toContain(expectText)
  })
  return wrapper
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

  it('shows every extra marker a contradiction side cites', () => {
    const wrapper = mountReport({
      payload: {
        ...payload,
        contradictions: [
          { claim_a: 'It rose.', evidence_a: 1, extra_a: [3], claim_b: 'It fell.', evidence_b: 2, extra_b: [4], note: '' },
        ],
      },
      citations: [
        ...citations,
        { ...citations[0], n: 3, title: 'Third Notes' },
        { ...citations[1], n: 4, title: 'Fourth Notes' },
      ],
      content: 'x [1].',
    })
    const chips = wrapper
      .findAll('[data-testid="research-report-contradictions"] button')
      .filter((button) => /^\[[0-9]+\]$/.test(button.text().trim()))
    expect(chips.map((chip) => chip.text().trim())).toEqual(['[1]', '[3]', '[2]', '[4]'])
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

  const revisions = {
    rounds: 2,
    unresolved: ['a gap about the second chapter', 'one claim unsupported'],
  }

  it('draws a report\'s revision rounds as one block above its prose', async () => {
    const wrapper = await mountSettled(
      { payload, citations, content: 'The term narrowed [1].', revisions },
      'The term narrowed',
    )
    const block = wrapper.get('[data-testid="research-report-revisions"]')
    expect(block.text()).toContain('2 rounds')
    expect(block.text()).toContain('2 open')
    const blockEl = block.element
    const prose = wrapper.get('[data-testid="works-read"]').element
    expect(
      blockEl.compareDocumentPosition(prose) & Node.DOCUMENT_POSITION_FOLLOWING,
      'the history sits above the prose it explains, which is the whole point of grouping it',
    ).toBeTruthy()
  })

  it('keeps the block shut once the job is done', async () => {
    const wrapper = await mountSettled(
      { payload, citations, content: 'The term narrowed [1].', revisions },
      'The term narrowed',
    )
    expect(wrapper.find('[data-testid="research-report-revision-item"]').exists()).toBe(false)
  })

  it('leaves it open while the job is still working', async () => {
    const wrapper = await mountSettled(
      { payload, citations, content: 'The term narrowed [1].', revisions, revisionOpen: true },
      'The term narrowed',
    )
    const block = wrapper.get('[data-testid="research-report-revisions"]')
    expect(block.attributes('data-state')).toBe('open')
  })

  it('lists each unresolved item the job left open', async () => {
    const wrapper = await mountSettled(
      { payload, citations, content: 'The term narrowed [1].', revisions, revisionOpen: true },
      'The term narrowed',
    )
    const rows = wrapper.findAll('[data-testid="research-report-revision-item"]')
    expect(rows.map((row) => row.text())).toEqual([
      'a gap about the second chapter',
      'one claim unsupported',
    ])
  })

  it('toggles the revision block on click, from shut to open and back', async () => {
    const wrapper = await mountSettled(
      { payload, citations, content: 'The term narrowed [1].', revisions },
      'The term narrowed',
    )
    const trigger = wrapper.get('[data-testid="research-report-revisions-trigger"]')
    expect(wrapper.get('[data-testid="research-report-revisions"]').attributes('data-state')).toBe(
      'closed',
    )
    await trigger.trigger('click')
    expect(wrapper.get('[data-testid="research-report-revisions"]').attributes('data-state')).toBe(
      'open',
    )
    await trigger.trigger('click')
    expect(wrapper.get('[data-testid="research-report-revisions"]').attributes('data-state')).toBe(
      'closed',
    )
  })

  it('draws no revision block when the job wrote no round', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    expect(wrapper.find('[data-testid="research-report-revisions"]').exists()).toBe(false)
  })

  it('heads a compiled report as one', () => {
    const wrapper = mountReport({ payload: { ...payload, compiled: true }, citations, content: 'x [1].' })
    const heading = wrapper.text()
    expect(heading).toContain('Compiled report')
    expect(heading).not.toContain('Research result')
  })

  it('draws a comparison\'s section once, in its column, and never also in the body copy', async () => {
    const wrapper = await mountSettled(
      {
        payload: {
          job_id: 'job-1',
          method: 'compare-sources',
          summary: 'It narrowed.',
          sections: [
            {
              identity: 'River Notes',
              identity_kind: 'work',
              title: 'Its position',
              blocks: [{ text: 'It rose [1].', footnotes: [1] }],
            },
          ],
          contradictions: [],
        },
        citations,
        content: 'It narrowed.\n\n## Its position\n\nIt rose [1].',
      },
      'It rose',
    )
    expect(wrapper.find('[data-testid="comparison-view"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid="comparison-column"]')).toHaveLength(1)
    expect(wrapper.text().match(/It rose/g) ?? []).toHaveLength(1)
  })

  it('keeps a survey as prose even when its sections carry work identities', async () => {
    const wrapper = await mountSettled(
      {
        payload: {
          ...payload,
          method: 'literature-review',
          sections: [
            {
              identity: 'River Notes',
              identity_kind: 'work',
              title: 'Its position',
              blocks: [{ text: 'It rose [1].', footnotes: [1] }],
            },
          ],
        },
        citations,
        content: 'The term narrowed [1].',
      },
      'The term narrowed',
    )
    expect(wrapper.find('[data-testid="comparison-view"]').exists()).toBe(false)
  })

  it('draws a timeline as an axis and no comparison columns', async () => {
    const wrapper = await mountSettled(
      {
        payload: {
          job_id: 'job-1',
          method: 'build-a-timeline',
          sections: [
            {
              identity: 'after independence',
              identity_kind: 'period',
              title: 'What changed',
              blocks: [{ text: 'It turned [1].', footnotes: [1] }],
            },
          ],
          contradictions: [],
        },
        citations,
        content: 'It turned [1].',
      },
      'It turned',
    )
    expect(wrapper.find('[data-testid="timeline-view"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid="timeline-period"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="comparison-view"]').exists()).toBe(false)
    expect(wrapper.text().match(/It turned/g) ?? []).toHaveLength(1)
  })

  it('draws no axis for a comparison or a survey', async () => {
    const comparison = await mountSettled(
      {
        payload: { ...payload, method: 'compare-sources', sections: [] },
        citations,
        content: 'It narrowed.',
      },
      'Compared side by side',
    )
    expect(comparison.find('[data-testid="timeline-view"]').exists()).toBe(false)

    const survey = await mountSettled(
      { payload: { ...payload, method: 'literature-review' }, citations, content: 'The term narrowed [1].' },
      'The term narrowed',
    )
    expect(survey.find('[data-testid="timeline-view"]').exists()).toBe(false)
  })

  it('keeps the copy action on a comparison whose prose is only its sections', async () => {
    const wrapper = await mountSettled(
      {
        payload: {
          job_id: 'job-1',
          method: 'compare-sources',
          sections: [
            {
              identity: 'River Notes',
              identity_kind: 'work',
              title: 'Its position',
              blocks: [{ text: 'It rose [1].', footnotes: [1] }],
            },
          ],
          contradictions: [],
        },
        citations,
        content: 'It rose [1].',
      },
      'It rose',
    )
    expect(wrapper.find('[aria-label="Copy answer"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="works-read"]').exists()).toBe(true)
  })

  it('draws a simple-retrieval answer with its intro once and its kind lists', async () => {
    const wrapper = await mountSettled(
      {
        payload: {
          job_id: 'job-1',
          method: 'simple-retrieval',
          summary: 'These works answer it [1].',
          sections: [
            {
              identity: 'River Notes',
              identity_kind: 'work',
              title: 'River Notes',
              blocks: [{ text: 'It explains the river [1].', footnotes: [1] }],
            },
          ],
          contradictions: [],
        },
        citations: [{ ...citations[0], kind: 'book', document_id: 42 }],
        content: 'These works answer it [1].',
      },
      'It explains the river',
    )
    expect(wrapper.find('[data-testid="simple-retrieval-view"]').exists()).toBe(true)
    expect(wrapper.text().match(/These works answer it/g) ?? []).toHaveLength(1)
    expect(wrapper.findAll('[data-testid="simple-item"]')).toHaveLength(1)
    wrapper.unmount()
  })

  it('keeps a comparison\'s disagreements in their columns rather than in a second list', () => {
    const wrapper = mountReport({
      payload: { ...payload, method: 'compare-sources', sections: [] },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.find('[data-testid="research-report-contradictions"]').exists()).toBe(false)
  })
})
