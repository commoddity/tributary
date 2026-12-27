// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import ResearchReportMessage from './ResearchReportMessage.vue'
import ResearchReportGaps from './ResearchReportGaps.vue'
import { continueReportConfig } from '@/lib/continue-modal-config'
import { METHOD_ORDER } from '@/lib/method-label'
import { reportView } from '@/lib/report-view'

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
  it('keeps no in-chat export block, since the rail owns exporting', () => {
    const wrapper = mountReport({ payload, citations, content: 'The term narrowed [1].' })
    expect(wrapper.find('[data-testid="research-report-exports"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Take the report with you')
    expect(wrapper.findAll('a').filter((a) => (a.attributes('href') ?? '').includes('export'))).toHaveLength(0)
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

  it('formats contradictions as green and red claim panels', () => {
    const wrapper = mountReport({
      payload: {
        ...payload,
        contradictions: [
          {
            claim_a: 'Distribution follows work.',
            evidence_a: 1,
            claim_b: 'Distribution follows need.',
            evidence_b: 1,
          },
        ],
      },
      citations,
      content: 'x [1].',
    })
    const heading = wrapper.get('[data-testid="research-report-disagreements-heading"]')
    expect(heading.text()).toContain('Where the sources disagree')
    const pairs = wrapper.findAll('[data-testid="research-report-disagreement"]')
    expect(pairs).toHaveLength(1)
    expect(pairs[0]!.text()).toContain('Distribution follows work.')
    expect(pairs[0]!.text()).toContain('Distribution follows need.')
    expect(pairs[0]!.html()).toContain('border-emerald')
    expect(pairs[0]!.html()).toContain('border-red')
  })

  it('does not print a partial-report banner', () => {
    const wrapper = mountReport({ payload: { ...payload, partial: true }, citations, content: 'x [1].' })
    expect(wrapper.text()).not.toContain('cut short')
  })

  it('lists the open questions under the disagreements and draws no second gap banner', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    expect(wrapper.find('[data-testid="research-report-gaps-pointer"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-report-still-open"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-report-open-question"]').text()).toContain('Which edition?')
    const html = wrapper.html()
    expect(html.indexOf('research-report-disagreements-heading')).toBeLessThan(
      html.indexOf('research-report-still-open'),
    )
  })

  it.each(METHOD_ORDER)('draws the shared gap surfaces on a finished %s report', (method) => {
    const wrapper = mountReport({
      payload: { ...payload, method },
      citations,
      content: 'x [1].',
    })
    const config = continueReportConfig(method)
    expect(wrapper.find('[data-testid="research-report-gaps-pointer"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-report-disagreements-heading"]').text()).toContain(
      config.disagreementsHeading,
    )
    expect(wrapper.get('[data-testid="research-report-still-open"]').text()).toContain(
      config.openQuestionsHeading,
    )
    expect(wrapper.find('[data-testid="research-report-open-question"]').exists()).toBe(true)
  })

  it('emits open-continue when an open-question card is clicked', async () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    await wrapper.get('[data-testid="research-report-open-question"]').trigger('click')
    expect(wrapper.emitted('open-continue')?.[0]).toEqual([{ kind: 'question', question: 'Which edition?' }])
  })

  it('opens Continue report from a disagreement notification and leaves a citation click on the passage', async () => {
    const wrapper = mount(ResearchReportMessage, {
      props: { payload, citations, content: 'x [1].' },
      attachTo: document.body,
    })
    await wrapper.get('[data-testid="research-report-disagreement"]').trigger('click')
    expect(wrapper.emitted('open-continue')?.[0]).toEqual([{
      kind: 'disagreement',
      aim: 'Resolve the disagreement over Both survive.: It rose. (against It fell.)',
    }])
    const chip = wrapper
      .findAll('[data-testid="research-report-disagreement"] button')
      .find((button) => button.text().trim() === '[1]')
    await chip!.trigger('click')
    await flushPromises()
    expect(wrapper.emitted('open-continue')).toHaveLength(1)
    const context = [...document.body.querySelectorAll('[data-testid="citation-actions"] button')]
      .find((button) => button.getAttribute('aria-label') === 'Show in context')
    context!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ n: 1 })
    wrapper.unmount()
  })

  it('heads a simple-retrieval report with the works heading and draws one disagreement block', () => {
    const wrapper = mountReport({
      payload: {
        ...payload,
        method: 'simple-retrieval',
        sections: [
          {
            identity: 'River Notes',
            identity_kind: 'work',
            title: 'River Notes',
            blocks: [{ text: 'It rose [1].', footnotes: [1] }],
          },
        ],
      },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.get('[data-testid="research-report-disagreements-heading"]').text()).toContain(
      'Where the works disagree',
    )
    expect(wrapper.find('[data-testid="simple-disagreements"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="simple-open-questions"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid="research-report-disagreement"]')).toHaveLength(1)
  })

  it.each(METHOD_ORDER)('hides leftover Limit and Disagreement lines on a finished %s report', async (method) => {
    const prose = reportView({ method }) === 'prose'
    const wrapper = await mountSettled(
      {
        payload: {
          ...payload,
          method,
          summary: prose ? payload.summary : 'It narrowed.\n\nLimit: the passages stop before a date [1].',
        },
        citations,
        content: 'The term narrowed [1].\n\nLimit: the passages stop before a date [1].',
      },
      prose ? 'The term narrowed' : 'It narrowed.',
    )
    expect(wrapper.find('[data-testid="research-notes"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Limit.')
    wrapper.unmount()
  })

  it('marks a staged disagreement on the finished report', () => {
    const wrapper = mountReport({
      payload,
      citations,
      content: 'x [1].',
      stagedAims: ['Resolve the disagreement over Both survive.: It rose. (against It fell.)'],
    })
    expect(wrapper.get('[data-testid="research-report-disagreement"]').classes().join(' ')).toContain(
      'border-emerald-400',
    )
  })

  it('says what a continued report extends', () => {
    const wrapper = mountReport({
      payload: { ...payload, continues: 'This report continues an earlier one on: Why?' },
      citations,
      content: 'x [1].',
      asked: 'Please address these open questions:\n- What remains?',
    })
    const banner = wrapper.get('[data-testid="research-report-continues"]')
    expect(banner.findAll('li').length).toBeGreaterThan(0)
    expect(banner.get('[data-testid="research-report-continues-question"]').text()).toContain('Why?')
    expect(banner.text()).not.toContain('This report continues an earlier one on:')
    const heading = wrapper.get('[data-testid="research-report-heading"]')
    expect(heading.find('[data-testid="follow-up-asked-question"]').exists()).toBe(false)
    const asked = heading.get('[data-testid="follow-up-asked-open-question"]')
    expect(asked.text()).toContain('This research report is focused on answering this open question.')
    expect(asked.text()).toContain('What remains?')
    expect(asked.attributes('aria-readonly')).toBe('true')
    expect(heading.get('[data-testid="follow-up-asked"]').classes().join(' ')).toContain('mx-auto')
  })


  it('lays a structured continuation out as bullets, untruncated', () => {
    const summary = 'The evidence explains the conflict as a struggle over state power and resources, shaped by rivalry and foreign backers, with colonial divide-and-rule and centre-periphery extraction offered as deeper causes.'
    const wrapper = mountReport({
      payload: {
        ...payload,
        continues: 'This report continues an earlier one on: Why?',
        continuation: {
          question: 'Why?',
          summary,
          asked: 'Resolve these disagreements from the earlier report:\n- Resolve the disagreement over Scale: It rose. (against It fell.)\n\nPlease address these open questions:\n- What remains?',
        },
      },
      citations,
      content: 'x [1].',
      round: 2,
    })
    const heading = wrapper.get('[data-testid="research-report-heading"]')
    expect(heading.text()).toContain('Research report - Round two')
    expect(heading.text()).not.toContain('Continued question')
    expect(heading.text()).not.toContain('continues the question above')
    const banner = heading.get('[data-testid="research-report-continues"]')
    expect(banner.get('[data-testid="research-report-continues-question"]').text()).toContain('Why?')
    expect(banner.get('[data-testid="research-report-continues-summary"]').text()).toContain(summary)
    expect(banner.find('[data-testid="research-report-continues-asked"]').exists()).toBe(false)
    expect(heading.find('[data-testid="follow-up-asked-question"]').exists()).toBe(false)
    const disagreement = heading.get('[data-testid="follow-up-asked-disagreement"]')
    expect(disagreement.text()).toContain('Scale')
    expect(disagreement.text()).toContain('It rose.')
    expect(disagreement.text()).toContain('It fell.')
    expect(disagreement.attributes('aria-readonly')).toBe('true')
    const asked = heading.get('[data-testid="follow-up-asked-open-question"]')
    expect(asked.text()).toContain('What remains?')
    expect(asked.attributes('aria-readonly')).toBe('true')
  })

  it('shows the question the reader typed under a continued report heading', () => {
    const wrapper = mountReport({
      payload: {
        ...payload,
        continues: 'This report continues an earlier one on: Why?',
        continuation: {
          question: 'Why?',
          asked: 'Widen this to reception.\n\nPlease address these open questions:\n- What remains?',
        },
      },
      citations,
      content: 'x [1].',
      round: 2,
    })
    const heading = wrapper.get('[data-testid="research-report-heading"]')
    const banner = heading.get('[data-testid="follow-up-asked-question"]')
    expect(banner.text()).toContain('This research report is focused on answering your question.')
    expect(banner.text()).toContain('Widen this to reception.')
    expect(banner.attributes('aria-readonly')).toBe('true')
    expect(heading.get('[data-testid="follow-up-asked-open-question"]').text()).toContain('What remains?')
    expect(heading.get('[data-testid="follow-up-asked"]').classes().join(' ')).toContain('mx-auto')
  })

  it('places the asked cards under a later round heading from the follow-up prompt', () => {
    const wrapper = mountReport({
      payload: { ...payload, method: 'simple-retrieval' },
      citations,
      content: 'x [1].',
      round: 2,
      asked: 'Please address these open questions:\n- What remains?',
    })
    const heading = wrapper.get('[data-testid="research-report-heading"]')
    expect(heading.text()).toContain('Research report - Round two')
    const asked = heading.get('[data-testid="follow-up-asked-open-question"]')
    expect(asked.text()).toContain('This research report is focused on answering this open question.')
    expect(asked.text()).toContain('What remains?')
    const headingEl = heading.element
    const askedEl = asked.element
    expect(Boolean(headingEl.compareDocumentPosition(askedEl) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
  })


  it('says nothing about continuing on a first report', () => {
    const wrapper = mountReport({ payload, citations, content: 'x [1].' })
    expect(wrapper.find('[data-testid="research-report-continues"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="follow-up-asked-question"]').exists()).toBe(false)
  })

  it('does not print a version banner on a revised report', () => {
    const wrapper = mountReport({
      payload: { ...payload, revision: 3 },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.text()).not.toContain('Version 3')
    expect(wrapper.find('[data-testid="research-report-revision"]').exists()).toBe(false)
  })

  it('never renders a revision history block', () => {
    const wrapper = mountReport({
      payload: { ...payload, revision: 3 },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.find('[data-testid="research-report-revisions"]').exists()).toBe(false)
  })

  it('heads a compiled report as one', () => {
    const wrapper = mountReport({ payload: { ...payload, compiled: true }, citations, content: 'x [1].' })
    const heading = wrapper.text()
    expect(heading).toContain('Compiled report')
    expect(heading).not.toContain('Research report')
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

  it('keeps the cited works on a comparison whose prose is only its sections', async () => {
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
    expect(wrapper.find('[aria-label="Copy answer"]').exists()).toBe(false)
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

  it('does not print suggested-lens hints on a continued report', () => {
    const wrapper = mountReport({
      payload: {
        ...payload,
        continues: 'This report continues an earlier one on: Why?',
        continuation: { question: 'Why?' },
        sections: [
          { title: 'The tension', lens: 'principal_tension', blocks: [{ text: 'x [1].', footnotes: [1] }] },
          { title: 'Unlabelled', blocks: [{ text: 'y [2].', footnotes: [2] }] },
        ],
        contradictions: [],
        open_questions: [],
      },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.find('[data-testid="research-report-lens"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('suggested lens')
  })

  it('keeps a comparison\'s disagreements in their columns rather than in a second list', () => {
    const wrapper = mountReport({
      payload: {
        ...payload,
        method: 'compare-sources',
        sections: [
          {
            identity: 'River Notes',
            identity_kind: 'work',
            title: 'River Notes',
            blocks: [{ text: 'It rose [1].', footnotes: [1] }],
          },
          {
            identity: 'Other Notes',
            identity_kind: 'work',
            title: 'Other Notes',
            blocks: [{ text: 'It fell [2].', footnotes: [2] }],
          },
        ],
      },
      citations,
      content: 'x [1].',
    })
    expect(wrapper.find('[data-testid="research-report-disagreement"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="comparison-disagreement"]').exists()).toBe(true)
  })
})

describe('ResearchReportGaps', () => {
  const contradictions = [{ claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Both survive.' }]
  const questions = ['Which edition?']

  it('shows contradictions as chips on each side', () => {
    const wrapper = mount(ResearchReportGaps, { props: { contradictions, questions, citations } })
    const text = wrapper.get('[data-testid="research-report-contradictions"]').text()
    expect(text).toContain('It rose.')
    expect(text).toContain('It fell.')
    const chips = wrapper
      .findAll('[data-testid="research-report-contradictions"] button')
      .filter((button) => /^\[[0-9]+\]$/.test(button.text().trim()))
    expect(chips.map((chip) => chip.text().trim())).toEqual(['[1]', '[2]'])
  })

  it('shows every extra marker a contradiction side cites', () => {
    const wrapper = mount(ResearchReportGaps, {
      props: {
        contradictions: [
          { claim_a: 'It rose.', evidence_a: 1, extra_a: [3], claim_b: 'It fell.', evidence_b: 2, extra_b: [4], note: '' },
        ],
        questions,
        citations: [
          ...citations,
          { ...citations[0], n: 3, title: 'Third Notes' },
          { ...citations[1], n: 4, title: 'Fourth Notes' },
        ],
      },
    })
    const chips = wrapper
      .findAll('[data-testid="research-report-contradictions"] button')
      .filter((button) => /^\[[0-9]+\]$/.test(button.text().trim()))
    expect(chips.map((chip) => chip.text().trim())).toEqual(['[1]', '[3]', '[2]', '[4]'])
  })

  it('lets the whole disagreement card toggle an aim and hides the note when it is the heading', async () => {
    const wrapper = mount(ResearchReportGaps, { props: { contradictions, questions, citations } })
    await wrapper.get('[data-testid="research-report-disagreement"]').trigger('click')
    expect(wrapper.emitted('toggle-aim')).toEqual([[
      'Resolve the disagreement over Both survive.: It rose. (against It fell.)',
    ]])
    expect(wrapper.get('[data-testid="research-report-disagreement"]').text().match(/Both survive\./g)).toHaveLength(1)
    await wrapper.get('[data-testid="research-report-open-question"]').trigger('click')
    expect(wrapper.emitted('toggle-aim')![1]).toEqual(['Which edition?'])
  })

  it('heads compare-sources disagreements by the pair of works', () => {
    const wrapper = mount(ResearchReportGaps, {
      props: { contradictions, questions, citations, method: 'compare-sources' },
    })
    const heading = wrapper.get('[data-testid="research-report-disagreement"] p').text()
    expect(heading).toBe('Where River Notes and Other Notes disagree')
    expect(wrapper.text()).toContain('Where the works disagree')
  })

  it('heads timeline disagreements by the pair of periods', () => {
    const sections = [
      {
        identity: 'before independence',
        identity_kind: 'period' as const,
        title: 'Earlier',
        blocks: [{ text: 'It rose [1].', footnotes: [1] }],
      },
      {
        identity: 'after independence',
        identity_kind: 'period' as const,
        title: 'Later',
        blocks: [{ text: 'It fell [2].', footnotes: [2] }],
      },
    ]
    const wrapper = mount(ResearchReportGaps, {
      props: { contradictions, questions, citations, method: 'build-a-timeline', sections },
    })
    const heading = wrapper.get('[data-testid="research-report-disagreement"] p').text()
    expect(heading).toBe('Where before independence and after independence disagree')
    expect(wrapper.text()).toContain('Where the periods disagree')
    expect(wrapper.text()).toContain('Periods the evidence leaves open')
  })

  it('marks staged cards, shows the combined summary, and blocks a full cap', async () => {
    const wrapper = mount(ResearchReportGaps, {
      props: {
        contradictions: [{ claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Scale' }],
        questions,
        citations,
        stagedAims: ['Resolve the disagreement over Scale: It rose. (against It fell.)', 'Which edition?'],
      },
    })
    const footer = wrapper.get('[data-testid="research-report-aims-summary"]').text()
    expect(footer).toContain('2 selected')
    expect(footer).toContain('1 disagreement')
    expect(wrapper.get('[data-testid="research-report-disagreement"]').classes()).toContain('border-emerald-400')
    expect(wrapper.get('[data-testid="research-report-open-question"]').classes()).toContain('border-emerald-400')

    const capped = mount(ResearchReportGaps, {
      props: {
        contradictions,
        questions: ['Next gap?'],
        citations,
        stagedAims: ['a', 'b'],
        aimLimit: 2,
      },
    })
    expect(
      (capped.get('[data-testid="research-report-open-question-toggle"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    await capped.get('[data-testid="research-report-open-question"]').trigger('click')
    expect(capped.emitted('toggle-aim')).toBeUndefined()
  })
})

describe('ResearchReportMessage reveal', () => {
  it('steps the answer prose blocks top to bottom and then finishes the turn', async () => {
    vi.useFakeTimers()
    try {
      const body = 'First paragraph [1].\n\nSecond paragraph [2].\n\nThird paragraph [1].'
      const wrapper = mountReport({ payload, citations, content: body, reveal: true })
      await flushPromises()
      await vi.waitFor(() => {
        expect(wrapper.find('.stream-markdown').exists()).toBe(true)
      })
      const blocks = wrapper.findAll('.stream-markdown > *')
      expect(blocks.length).toBeGreaterThanOrEqual(2)
      expect(wrapper.emitted('reveal-tick')).toBeTruthy()
      await vi.advanceTimersByTimeAsync(4000)
      await flushPromises()
      for (const block of blocks) {
        expect(block.attributes('data-reveal-item')).toBe('true')
      }
      expect(wrapper.emitted('reveal-done')).toBeTruthy()
      expect(wrapper.emitted('reveal-tick')!.length).toBeGreaterThan(1)
      const progress = wrapper.emitted('reveal-progress')?.map((args) => args[0] as number) ?? []
      expect(progress.length).toBeGreaterThan(1)
      expect(progress.at(-1)).toBe(1)
      expect(progress.some((value) => value > 0 && value < 1)).toBe(true)
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('shows the whole report at once when reveal is off', async () => {
    const wrapper = await mountSettled(
      { payload, citations, content: 'First paragraph [1].\n\nSecond paragraph [2].' },
      'First paragraph',
    )
    expect(wrapper.find('.stream-markdown').attributes('data-reveal-item')).toBeUndefined()
    expect(wrapper.emitted('reveal-done')).toBeUndefined()
    wrapper.unmount()
  })

  it('greys out the disagreement and open-question cards while Continue is in clarify mode', () => {
    const wrapper = mountReport({
      payload,
      citations,
      content: 'The term narrowed [1].',
      continueDisabled: true,
    })
    expect(wrapper.find('[data-testid="research-report-gaps-pointer"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="research-report-disagreement"]').classes().join(' ')).toContain(
      'opacity-50',
    )
    expect(wrapper.get('[data-testid="research-report-open-question"]').classes().join(' ')).toContain(
      'opacity-50',
    )
  })

  it('sizes the report heading as the answer title, not as a section label', async () => {
    const wrapper = mount(ResearchReportMessage, {
      props: { payload: { job_id: 'job-1', sections: [] }, citations: [] },
    })
    await flushPromises()

    const title = wrapper.get('[data-testid="research-report-heading"] h3')
    expect(title.classes()).toContain('text-2xl')
    expect(title.classes()).not.toContain('text-xs')
    wrapper.unmount()
  })

  it('keeps a section heading inside the report small', async () => {
    const wrapper = mount(ResearchReportMessage, {
      props: {
        payload: {
          job_id: 'job-1',
          sections: [],
          contradictions: [
            { claim_a: 'It rose.', evidence_a: 1, claim_b: 'It fell.', evidence_b: 2, note: 'Both survive.' },
          ],
        },
        citations: [],
      },
    })
    await flushPromises()

    const title = wrapper.get('[data-testid="research-report-disagreements-heading"]')
    expect(title.classes()).toContain('text-xs')
    wrapper.unmount()
  })
})
