import { describe, expect, it } from 'vitest'

import { moveSubQuestion } from './research'

const rows = [
  { id: 'q1' },
  { id: 'q2' },
  { id: 'q3' },
]

describe('moveSubQuestion', () => {
  it('moves a row up and leaves the original alone', () => {
    const moved = moveSubQuestion(rows, 2, 0)
    expect(moved.map((r) => r.id)).toEqual(['q3', 'q1', 'q2'])
    expect(rows.map((r) => r.id)).toEqual(['q1', 'q2', 'q3'])
  })

  it('ignores an out-of-range move', () => {
    expect(moveSubQuestion(rows, 0, 9).map((r) => r.id)).toEqual(['q1', 'q2', 'q3'])
  })
})
