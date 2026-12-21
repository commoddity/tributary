// @vitest-environment jsdom

import { beforeEach, describe, expect, it } from 'vitest'
import { READER_DOCUMENT_STORAGE_KEY } from '@/composables/useReaderTab'

import { useSourcePane } from './useSourcePane'

describe('useSourcePane', () => {
  beforeEach(() => localStorage.clear())

  it('persists the open document href and restores it on the next visit', () => {
    const first = useSourcePane()
    first.open('/read/42?char_start=6&char_end=10')
    expect(localStorage.getItem(READER_DOCUMENT_STORAGE_KEY)).toBe('/read/42?char_start=6&char_end=10')
    expect(useSourcePane().location.value?.documentId).toBe(42)
  })

  it('clears the saved href when the source pane closes', () => {
    const first = useSourcePane()
    first.open('/read/42')
    first.close()
    expect(localStorage.getItem(READER_DOCUMENT_STORAGE_KEY)).toBeNull()
  })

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
