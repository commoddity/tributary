import { describe, expect, it } from 'vitest'

import { useSourcePane } from './useSourcePane'

describe('useSourcePane', () => {
  it('shares one href between callers', () => {
    const first = useSourcePane()
    const second = useSourcePane()
    first.close()
    first.open('/read/42?char_start=6&char_end=10')
    expect(second.href.value).toBe('/read/42?char_start=6&char_end=10')
    expect(second.location.value?.documentId).toBe(42)
    second.close()
    expect(first.href.value).toBeNull()
  })
})
