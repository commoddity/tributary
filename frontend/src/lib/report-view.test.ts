import { describe, expect, it } from 'vitest'

import { columnWork, groupByWork, reportView, type ReportSection } from './report-view'

const work = (identity: string, title: string): ReportSection => ({
  identity,
  identity_kind: 'work',
  title,
  blocks: [{ text: `What ${identity} holds [1].`, footnotes: [1] }],
})

const period = (identity: string, title: string): ReportSection => ({
  identity,
  identity_kind: 'period',
  title,
  blocks: [{ text: `What ${identity} changed [2].`, footnotes: [2] }],
})

describe('reportView', () => {
  it('reads a comparison off the method', () => {
    expect(reportView({ method: 'compare-sources' })).toBe('comparison')
  })

  it('reads a timeline off the method', () => {
    expect(reportView({ method: 'build-a-timeline' })).toBe('timeline')
  })

  it('renders a survey as prose', () => {
    expect(reportView({ method: 'literature-review' })).toBe('prose')
  })

  it('keeps a survey as prose when its sections happen to declare works', () => {
    const payload = { method: 'literature-review', sections: [work('A Study', 'What it argues')] }
    expect(reportView(payload)).toBe('prose')
  })

  it('renders a payload with no method as prose', () => {
    expect(reportView({})).toBe('prose')
    expect(reportView({ sections: [work('A Study', 'What it argues')] })).toBe('prose')
  })

  it('renders a compiled thread as prose, since one work can appear twice', () => {
    expect(reportView({ method: 'compare-sources', compiled: true })).toBe('prose')
  })

  it('leaves an operator method as prose until it has a view of its own', () => {
    expect(reportView({ method: 'annotated-bibliography' })).toBe('prose')
  })
})

describe('groupByWork', () => {
  it('keeps the payload order, which is the plan\'s work order', () => {
    const columns = groupByWork([work('A Study', 'Its position'), work('Another Study', 'Its position')])
    expect(columns.map((column) => column.work)).toEqual(['A Study', 'Another Study'])
  })

  it('gives each work its own sections', () => {
    const columns = groupByWork([work('A Study', 'First'), work('A Study', 'Second')])
    expect(columns).toHaveLength(1)
    expect(columns[0]?.sections.map((section) => section.title)).toEqual(['First', 'Second'])
  })

  it('keeps a section that declares no work in its own column rather than dropping it', () => {
    const loose: ReportSection = { identity: 'q1', identity_kind: 'sub_question', title: 'Loose', blocks: [] }
    const columns = groupByWork([work('A Study', 'Its position'), loose])
    expect(columns.map((column) => column.work)).toEqual(['A Study', 'Loose'])
    expect(columns[1]?.kind).toBe('sub_question')
  })

  it('groups a section written before the identity was sent by its title', () => {
    const old: ReportSection = { title: 'Older work', blocks: [] }
    const columns = groupByWork([old])
    expect(columns.map((column) => column.work)).toEqual(['Older work'])
  })
})

describe('columnWork', () => {
  it('reads the declared work', () => {
    expect(columnWork(work('A Study', 'Its position'))).toBe('A Study')
  })

  it('reads the declared period', () => {
    expect(columnWork(period('after independence', 'What changed'))).toBe('after independence')
  })

  it('falls back to the title when the payload predates the identity', () => {
    expect(columnWork({ title: 'Older work', blocks: [] })).toBe('Older work')
  })
})
