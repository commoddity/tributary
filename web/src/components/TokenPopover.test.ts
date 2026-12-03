// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { getToken, setToken } from '@/lib/api'
import TokenPopover from './TokenPopover.vue'

function stubStorage(initial = '') {
  const storage = new Map<string, string>()
  vi.stubGlobal('sessionStorage', {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => {
      storage.set(key, value)
    },
    removeItem: (key: string) => {
      storage.delete(key)
    },
  })
  setToken(initial)
}

function stubHostname(hostname: string) {
  vi.stubGlobal('location', { hostname })
}

describe('TokenPopover', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('autofills dev on 127.0.0.1 when the store is empty', () => {
    stubStorage('')
    stubHostname('127.0.0.1')
    const wrapper = mount(TokenPopover)
    expect(getToken()).toBe('dev')
    expect(wrapper.find('[aria-label="Access token"]').exists()).toBe(true)
  })

  it('leaves an empty token empty off localhost', () => {
    stubStorage('')
    stubHostname('example.com')
    mount(TokenPopover)
    expect(getToken()).toBe('')
  })

  it('does not overwrite a stored token', () => {
    stubStorage('other')
    stubHostname('127.0.0.1')
    mount(TokenPopover)
    expect(getToken()).toBe('other')
  })
})
