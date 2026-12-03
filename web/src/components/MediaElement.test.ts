// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MediaElement from './MediaElement.vue'

describe('MediaElement', () => {
  it('seeks audio only after metadata has loaded', async () => {
    const wrapper = mount(MediaElement, {
      props: {
        kind: 'audio',
        src: 'https://cdn.example.com/ep.mp3',
        startSec: 12,
      },
    })
    const audio = wrapper.get('audio').element as HTMLAudioElement
    expect(audio.hasAttribute('controls')).toBe(true)
    expect(audio.src).toBe('https://cdn.example.com/ep.mp3')
    expect(audio.currentTime).toBe(0)
    audio.dispatchEvent(new Event('loadedmetadata'))
    expect(audio.currentTime).toBe(12)
    await (wrapper.vm as { seek: (seconds: number) => void }).seek(4)
    expect(audio.currentTime).toBe(4)
  })

  it('queues a seek until metadata loads, then follows a new start', async () => {
    const wrapper = mount(MediaElement, {
      props: {
        kind: 'audio',
        src: 'https://cdn.example.com/ep.mp3',
        startSec: 12,
      },
    })
    const audio = wrapper.get('audio').element as HTMLAudioElement
    await (wrapper.vm as { seek: (seconds: number) => void }).seek(4)
    expect(audio.currentTime).toBe(0)
    audio.dispatchEvent(new Event('loadedmetadata'))
    expect(audio.currentTime).toBe(4)
    await wrapper.setProps({ startSec: 9 })
    expect(audio.currentTime).toBe(9)
  })

  it('renders a video element for a video file', () => {
    const wrapper = mount(MediaElement, {
      props: {
        kind: 'video',
        src: 'https://cdn.example.com/clip.mp4',
        startSec: 0,
      },
    })
    const video = wrapper.get('video').element as HTMLVideoElement
    expect(video.hasAttribute('controls')).toBe(true)
    expect(video.hasAttribute('playsinline')).toBe(true)
    expect(wrapper.find('audio').exists()).toBe(false)
  })
})
