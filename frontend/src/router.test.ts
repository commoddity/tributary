// @vitest-environment jsdom

import { describe, expect, it } from 'vitest'

import { router } from './router'

describe('router', () => {
  it('has no /search view', () => {
    const r = router.resolve('/search')
    expect(r.matched).toHaveLength(0)
  })

  it('has no /research view', () => {
    const r = router.resolve('/research')
    expect(r.matched).toHaveLength(0)
  })
})
