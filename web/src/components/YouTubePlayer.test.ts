// @vitest-environment jsdom

import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import YouTubePlayer from './YouTubePlayer.vue'

const TARGET = 'https://www.youtube-nocookie.com'

let mounted: VueWrapper | undefined

afterEach(() => {
  mounted?.unmount()
  mounted = undefined
  vi.useRealTimers()
})

function seekCalls(postMessage: ReturnType<typeof vi.fn>) {
  return postMessage.mock.calls.filter((call) => {
    const payload = JSON.parse(call[0] as string) as { func?: string }
    return payload.func === 'seekTo'
  })
}

describe('YouTubePlayer', () => {
  it('seeks with postMessage after the player answers', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'setInterval'] })
    mounted = mount(YouTubePlayer, {
      props: { videoId: 'abc123', startSec: 45 },
    })
    const wrapper = mounted
    const iframe = wrapper.get('iframe')
    expect(iframe.attributes('src')).toBe(
      'https://www.youtube-nocookie.com/embed/abc123?enablejsapi=1&start=45',
    )
    expect(iframe.attributes('allow')).toBe(
      'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share',
    )
    expect(iframe.attributes('referrerpolicy')).toBe('strict-origin-when-cross-origin')
    expect(iframe.attributes('title')).toBe('Video')
    expect(wrapper.html().toLowerCase()).not.toContain(`${'iframe'}_${'api'}`)

    const postMessage = vi.fn()
    Object.defineProperty(iframe.element, 'contentWindow', {
      configurable: true,
      value: { postMessage },
    })
    iframe.element.dispatchEvent(new Event('load'))

    const first = postMessage.mock.calls[0]
    expect(JSON.parse(first?.[0] as string)).toEqual({
      event: 'listening',
      id: 1,
      channel: 'widget',
    })
    expect(first?.[1]).toBe(TARGET)
    expect(seekCalls(postMessage)).toHaveLength(0)

    window.dispatchEvent(new MessageEvent('message', {
      origin: TARGET,
      data: JSON.stringify({ event: 'initialDelivery', id: 1, channel: 'widget' }),
    }))
    const seek = seekCalls(postMessage).at(-1)
    expect(JSON.parse(seek?.[0] as string)).toEqual({
      event: 'command',
      func: 'seekTo',
      args: [45, true],
      id: 1,
      channel: 'widget',
    })
    expect(seek?.[1]).toBe(TARGET)

    await (wrapper.vm as { seek: (seconds: number) => void }).seek(7)
    const next = seekCalls(postMessage).at(-1)
    expect(JSON.parse(next?.[0] as string).args).toEqual([7, true])

    const beforeEvil = seekCalls(postMessage).length
    window.dispatchEvent(new MessageEvent('message', {
      origin: 'https://evil.example',
      data: JSON.stringify({ event: 'initialDelivery', id: 1, channel: 'widget' }),
    }))
    expect(seekCalls(postMessage)).toHaveLength(beforeEvil)
  })

  it('reloads the iframe once when the player stays silent', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'setInterval'] })
    mounted = mount(YouTubePlayer, {
      props: { videoId: 'abc123', startSec: 45 },
    })
    const wrapper = mounted
    const postMessage = vi.fn()
    const first = wrapper.get('iframe')
    Object.defineProperty(first.element, 'contentWindow', {
      configurable: true,
      value: { postMessage },
    })
    first.element.dispatchEvent(new Event('load'))

    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()
    const reloaded = wrapper.get('iframe')
    expect(reloaded.attributes('data-reload')).toBe('1')
    expect(reloaded.attributes('src')).toContain('start=45')

    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()
    expect(wrapper.get('iframe').attributes('data-reload')).toBe('1')

    Object.defineProperty(wrapper.get('iframe').element, 'contentWindow', {
      configurable: true,
      value: { postMessage },
    })
    window.dispatchEvent(new MessageEvent('message', {
      origin: TARGET,
      data: JSON.stringify({ event: 'onReady', id: 1, channel: 'widget' }),
    }))
    await wrapper.setProps({ startSec: 7 })
    const seek = seekCalls(postMessage).at(-1)
    expect(JSON.parse(seek?.[0] as string).args).toEqual([7, true])
    expect(wrapper.get('iframe').attributes('data-reload')).toBe('1')
  })

  it('seeks after an alreadyInitialized reply', async () => {
    mounted = mount(YouTubePlayer, {
      props: { videoId: 'abc123', startSec: 8 },
    })
    const iframe = mounted.get('iframe')
    const postMessage = vi.fn()
    Object.defineProperty(iframe.element, 'contentWindow', {
      configurable: true,
      value: { postMessage },
    })
    iframe.element.dispatchEvent(new Event('load'))
    expect(seekCalls(postMessage)).toHaveLength(0)
    window.dispatchEvent(new MessageEvent('message', {
      origin: TARGET,
      data: JSON.stringify({ event: 'alreadyInitialized', id: 1, channel: 'widget' }),
    }))
    const seek = seekCalls(postMessage).at(-1)
    expect(JSON.parse(seek?.[0] as string).args).toEqual([8, true])
    expect(seek?.[1]).toBe(TARGET)
  })
})
