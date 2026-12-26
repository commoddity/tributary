import { describe, expect, it } from 'vitest'

import {
  axisOutOfOrder,
  columnWork,
  groupByWork,
  periodRanges,
  rangeOver,
  placeDisagreements,
  proseWithoutSections,
  readDisagreements,
  readGlossary,
  reportView,
  simpleRetrievalGroups,
  type ReportSection,
} from './report-view'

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

const citations = [
  { n: 1, quote: 'It rose.', title: 'A Study' },
  { n: 2, quote: 'It fell.', title: 'Another Study' },
  { n: 3, quote: 'It stood.', title: 'A Third Study' },
]

const pair = (a: number, b: number) => ({
  claim_a: 'It rose.',
  evidence_a: a,
  claim_b: 'It fell.',
  evidence_b: b,
  note: '',
})

describe('periodRanges', () => {
  const dated = [
    { n: 1, quote: 'a', title: 'A Study', published_at: '1990-05-01T00:00:00Z' },
    { n: 2, quote: 'b', title: 'A Study', published_at: '1975-03-02T00:00:00Z' },
    { n: 3, quote: 'c', title: 'A Study' },
    { n: 4, quote: 'd', title: 'Another Study', published_at: '2010-01-01T00:00:00Z' },
  ]

  const section = (identity: string, footnotes: number[], title = identity): ReportSection => ({
    identity,
    identity_kind: 'period',
    title,
    blocks: [{ text: `What changed [${footnotes[0] ?? 0}].`, footnotes }],
  })

  it('states the earliest and latest date its own evidence carries', () => {
    const [range] = periodRanges([section('after independence', [1, 2])], dated)
    expect(range?.earliest).toBe('1975-03-02T00:00:00Z')
    expect(range?.latest).toBe('1990-05-01T00:00:00Z')
    expect(range?.dated).toBe(true)
  })

  it('makes a range of one from a single date', () => {
    const [range] = periodRanges([section('after independence', [4])], dated)
    expect(range?.earliest).toBe('2010-01-01T00:00:00Z')
    expect(range?.latest).toBe('2010-01-01T00:00:00Z')
    expect(range?.dated).toBe(true)
  })

  it('says a period whose evidence carries no date states none', () => {
    const [range] = periodRanges([section('after independence', [3])], dated)
    expect(range?.dated).toBe(false)
    expect(range?.earliest).toBe('')
    expect(range?.latest).toBe('')
  })

  it('reads only the period\'s own footnotes and never a neighbour\'s date', () => {
    const ranges = periodRanges(
      [section('first', [3]), section('second', [4])],
      dated,
    )
    expect(ranges[0]?.dated).toBe(false)
    expect(ranges[1]?.earliest).toBe('2010-01-01T00:00:00Z')
  })

  it('keeps the payload order, which is the plan\'s period order', () => {
    const ranges = periodRanges(
      [section('later period', [4]), section('earlier period', [1, 2])],
      dated,
    )
    expect(ranges[0]?.period).toBe('later period')
    expect(ranges[1]?.period).toBe('earlier period')
  })

  it('reads one range over a period split across two sections', () => {
    const split = [section('after independence', [4]), section('after independence', [1, 2])]
    const range = rangeOver(split, dated)
    expect(range.earliest).toBe('1975-03-02T00:00:00Z')
    expect(range.latest).toBe('2010-01-01T00:00:00Z')
    expect(range.dated).toBe(true)
  })

  it('ignores a footnote that resolves to no citation', () => {
    const [range] = periodRanges([section('after independence', [99])], dated)
    expect(range?.dated).toBe(false)
  })
})

describe('axisOutOfOrder', () => {
  const at = (period: string, earliest: string, dated = true) => ({ period, earliest, latest: earliest, dated })

  it('names a period whose evidence starts before the one above it', () => {
    const marked = axisOutOfOrder([at('first', '1990-01-01T00:00:00Z'), at('second', '1975-01-01T00:00:00Z')])
    expect(marked).toEqual(['second'])
  })

  it('marks nothing when the dates agree with the plan\'s order', () => {
    const marked = axisOutOfOrder([at('first', '1975-01-01T00:00:00Z'), at('second', '1990-01-01T00:00:00Z')])
    expect(marked).toEqual([])
  })

  it('does not mark across a period whose evidence has no date', () => {
    const marked = axisOutOfOrder([
      at('first', '1975-01-01T00:00:00Z'),
      at('undated', '', false),
      at('third', '1990-01-01T00:00:00Z'),
    ])
    expect(marked).toEqual([])
  })

  it('leaves a single undated period unmarked', () => {
    expect(axisOutOfOrder([at('undated', '', false)])).toEqual([])
  })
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

  it('reads simple retrieval off the method', () => {
    expect(reportView({ method: 'simple-retrieval' })).toBe('simple')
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

describe('readDisagreements', () => {
  it('names each side by the work its citation belongs to', () => {
    const [item] = readDisagreements([pair(1, 2)], citations)
    expect(item?.work).toBe('A Study')
    expect(item?.otherWork).toBe('Another Study')
    expect(item?.claim).toBe('It rose.')
    expect(item?.otherClaim).toBe('It fell.')
  })

  it('leaves a side unnamed when its number has no citation', () => {
    const [item] = readDisagreements([pair(1, 99)], citations)
    expect(item?.work).toBe('A Study')
    expect(item?.otherWork).toBe('')
  })

  it('keeps the note so an open disagreement can say so', () => {
    const [item] = readDisagreements([{ ...pair(1, 2), note: 'Both survive.' }], citations)
    expect(item?.note).toBe('Both survive.')
  })

  it('carries every extra citation number on each side', () => {
    const [item] = readDisagreements(
      [{ ...pair(1, 2), extra_a: [3, 1], extra_b: [4] }],
      citations,
    )
    expect(item?.evidenceNumbers).toEqual([1, 3])
    expect(item?.otherEvidenceNumbers).toEqual([2, 4])
    expect(item?.evidence).toBe(1)
    expect(item?.otherEvidence).toBe(2)
  })
})

describe('proseWithoutSections', () => {
  it('keeps the summary and the synthesis', () => {
    const body = proseWithoutSections({
      summary: 'It narrowed.',
      synthesis: [{ text: 'Both hold.', footnotes: [1] }],
    })
    expect(body).toBe('It narrowed.\n\nBoth hold.')
  })

  it('drops the sections, because a shaped view draws them itself', () => {
    const body = proseWithoutSections({
      summary: 'It narrowed.',
      sections: [work('A Study', 'Its position')],
    })
    expect(body).toBe('It narrowed.')
    expect(body).not.toContain('What A Study holds')
  })

  it('is empty when the report has nothing outside its sections', () => {
    expect(proseWithoutSections({ sections: [work('A Study', 'Its position')] })).toBe('')
  })
})

describe('placeDisagreements', () => {
  const columns = groupByWork([
    work('A Study', 'Its position'),
    work('Another Study', 'Its position'),
    work('A Third Study', 'Its position'),
  ])

  it('files a pair under the column that comes first', () => {
    const placed = placeDisagreements(readDisagreements([pair(3, 1)], citations), columns)
    expect([...placed.byWork.keys()]).toEqual(['A Study'])
  })

  it('draws a pair once, not once per side', () => {
    const placed = placeDisagreements(readDisagreements([pair(1, 2)], citations), columns)
    const total = [...placed.byWork.values()].reduce((sum, held) => sum + held.length, 0)
    expect(total).toBe(1)
  })

  it('keeps a pair that names no column out of every work, rather than blaming one', () => {
    const placed = placeDisagreements(readDisagreements([pair(98, 99)], citations), columns)
    expect([...placed.byWork.keys()]).toEqual([])
    expect(placed.unplaced).toHaveLength(1)
  })

  it('files a pair naming one known work under that work', () => {
    const placed = placeDisagreements(readDisagreements([pair(98, 2)], citations), columns)
    expect([...placed.byWork.keys()]).toEqual(['Another Study'])
    expect(placed.unplaced).toHaveLength(0)
  })
})


describe('simpleRetrievalGroups', () => {
  const sections: ReportSection[] = [
    { identity: 'A Book', identity_kind: 'work', title: 'A Book', blocks: [{ text: 'It explains [1].', footnotes: [1] }] },
    { identity: 'An Article', identity_kind: 'work', title: 'An Article', blocks: [{ text: 'It argues [2].', footnotes: [2] }] },
  ]
  const refs = [
    { n: 1, quote: 'q', title: 'A Book', kind: 'book' },
    { n: 2, quote: 'q', title: 'An Article', kind: 'article' },
  ]

  it('splits books and articles into their own lists', () => {
    const grouped = simpleRetrievalGroups(sections, refs)
    expect(grouped.books.map((item) => item.title)).toEqual(['A Book'])
    expect(grouped.articles.map((item) => item.title)).toEqual(['An Article'])
  })

  it('leaves a kind with no work empty so the view can omit it', () => {
    const grouped = simpleRetrievalGroups([sections[1]!], refs)
    expect(grouped.books).toEqual([])
    expect(grouped.articles).toHaveLength(1)
  })
})

describe('readGlossary', () => {
  it('reads both the wire names and the older Go field names', () => {
    expect(
      readGlossary([
        { term: 'value', definition: 'a relation' },
        { Term: 'Gotha programme', Definition: 'The 1875 draft.' },
      ]),
    ).toEqual([
      { term: 'value', definition: 'a relation' },
      { term: 'Gotha programme', definition: 'The 1875 draft.' },
    ])
  })

  it('drops an entry that names neither a term nor a definition', () => {
    expect(readGlossary([{ Term: '', Definition: '' }])).toEqual([])
  })
})
