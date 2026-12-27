import { describe, expect, it } from 'vitest'

import { threadSources } from './thread-sources'

describe('threadSources', () => {
  it('stamps each research report with the round that added its citations', () => {
    const sources = threadSources([
      {
        kind: 'research_report',
        payload: { job_id: 'job-1' },
        citations: [{ n: 1, quote: 'a', title: 'First Book' }],
      },
      {
        kind: 'research_report',
        payload: { job_id: 'job-2' },
        citations: [{ n: 2, quote: 'b', title: 'Later Essay' }],
      },
    ])
    expect(sources.map((source) => ({ n: source.n, round: source.round }))).toEqual([
      { n: 1, round: 1 },
      { n: 2, round: 2 },
    ])
  })

  it('does not count a compiled report as a new round', () => {
    const sources = threadSources([
      {
        kind: 'research_report',
        payload: { job_id: 'job-1' },
        citations: [{ n: 1, quote: 'a', title: 'First Book' }],
      },
      {
        kind: 'research_report',
        payload: { job_id: 'job-2' },
        citations: [{ n: 2, quote: 'b', title: 'Later Essay' }],
      },
      {
        kind: 'research_report',
        payload: { job_id: 'job-2', compiled: true },
        citations: [{ n: 1, quote: 'a', title: 'First Book' }],
      },
    ])
    expect(sources.map((source) => source.round)).toEqual([1, 2])
  })

  it('stamps a clarification with the round it follows', () => {
    const sources = threadSources([
      {
        kind: 'research_report',
        payload: { job_id: 'job-1' },
        citations: [{ n: 1, quote: 'a', title: 'First Book' }],
      },
      {
        kind: 'chat',
        citations: [{ n: 2, quote: 'b', title: 'Clarified Passage' }],
      },
      {
        kind: 'research_report',
        payload: { job_id: 'job-2' },
        citations: [{ n: 3, quote: 'c', title: 'Later Essay' }],
      },
    ])
    expect(sources.map((source) => ({ n: source.n, round: source.round }))).toEqual([
      { n: 1, round: 1 },
      { n: 2, round: 1 },
      { n: 3, round: 2 },
    ])
  })

  it('leaves chat citations without a round', () => {
    const sources = threadSources([
      { kind: 'chat', citations: [{ n: 1, quote: 'a', title: 'A Work' }] },
      { kind: 'chat', citations: [{ n: 1, quote: 'b', title: 'Another Work' }] },
    ])
    expect(sources.every((source) => source.round === undefined)).toBe(true)
  })
})
