// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { getToken, setToken } from '@/lib/api'
import TokenField from './TokenField.vue'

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

describe('TokenField', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('leaves an empty store empty on 127.0.0.1', () => {
    stubStorage('')
    stubHostname('127.0.0.1')
    mount(TokenField)
    expect(getToken()).toBe('')
  })

  it('leaves an empty store empty on localhost', () => {
    stubStorage('')
    stubHostname('localhost')
    mount(TokenField)
    expect(getToken()).toBe('')
  })

  it('keeps a stored token', () => {
    stubStorage('a-stored-token')
    stubHostname('127.0.0.1')
    const wrapper = mount(TokenField)
    expect(getToken()).toBe('a-stored-token')
    expect((wrapper.find('[aria-label="Access token"]').element as HTMLInputElement).value).toBe(
      'a-stored-token',
    )
  })

  it('typing sets the token', async () => {
    stubStorage('')
    stubHostname('127.0.0.1')
    const wrapper = mount(TokenField)
    const input = wrapper.find('[aria-label="Access token"]')
    await input.setValue('pasted-token')
    expect(getToken()).toBe('pasted-token')
  })

  it('names the permission the token needs', () => {
    stubStorage('')
    stubHostname('127.0.0.1')
    const wrapper = mount(TokenField)
    expect(wrapper.text()).toContain('chat:use')
  })
})
