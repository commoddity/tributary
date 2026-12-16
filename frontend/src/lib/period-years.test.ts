import { describe, expect, it } from 'vitest'

import { periodFor, spanOf, yearsIn } from './period-years'

const NOW = 2026

describe('a question that states two years', () => {
  it('reads them in the order they appear', () => {
    expect(spanOf('How did Cuba\'s foreign policy in Africa change between 1960 and 1991, and what ended that engagement?', NOW))
      .toEqual({ from: 1960, to: 1991 })
  })

  it('orders them even when the later one comes first', () => {
    expect(spanOf('How did the policy from 1991 back to 1960 change?', NOW)).toEqual({ from: 1960, to: 1991 })
  })
})

describe('a question that opens its period at one end', () => {
  it('runs a "since" question from its year to the present', () => {
    expect(spanOf('How has the movement\'s strategy shifted since 1989?', NOW)).toEqual({ from: 1989, to: NOW })
  })

  it('runs an "after" question the same way', () => {
    expect(spanOf('What changed in the party after 1975?', NOW)).toEqual({ from: 1975, to: NOW })
  })

  it('takes a "before" question back to the library\'s floor', () => {
    expect(spanOf('How did the doctrine form in the decades before 1914?', NOW)).toEqual({ from: 1700, to: 1914 })
  })

  it('takes "up to" the same way', () => {
    expect(spanOf('How did the practice change up to 1979?', NOW)).toEqual({ from: 1700, to: 1979 })
  })
})

describe('a question whose period is not a span', () => {
  it('finds nothing in a question with no year', () => {
    expect(spanOf('How did the reform change over time?', NOW)).toBeNull()
  })

  it('does not treat a single bare year as a period', () => {
    expect(spanOf('What happened in 1968?', NOW)).toBeNull()
  })

  it('ignores a number that is not a year in the library\'s range', () => {
    expect(spanOf('How did 1234 and 1917 compare?', NOW)).toBeNull()
  })
})

describe('yearsIn', () => {
  it('wants both ends, so an open-ended question returns nothing', () => {
    expect(yearsIn('How has it shifted since 1989?')).toBeNull()
    expect(yearsIn('How did it change between 1960 and 1991?')).toEqual({ from: 1960, to: 1991 })
  })
})

describe('periodFor', () => {
  it('bounds the period at the start of the first year and the end of the last', () => {
    const bounds = periodFor({ from: 1960, to: 1991 })
    expect(new Date(bounds.after).getFullYear()).toBe(1960)
    expect(new Date(bounds.after).getMonth()).toBe(0)
    expect(new Date(bounds.before).getFullYear()).toBe(1991)
    expect(new Date(bounds.before).getMonth()).toBe(11)
  })

  it('reaches the last instant of the final day, so a work published that day is inside it', () => {
    const bounds = periodFor({ from: 1991, to: 1991 })
    expect(new Date(bounds.before).getDate()).toBe(31)
    expect(new Date(bounds.before).getHours()).toBe(23)
  })
})
