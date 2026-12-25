// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'

import { useTopDownReveal } from './useTopDownReveal'

const Host = defineComponent({
  props: { active: { type: Boolean, default: true } },
  emits: ['tick', 'done'],
  setup(props, { emit }) {
    const root = ref<HTMLElement | null>(null)
    const active = ref(props.active)
    useTopDownReveal(
      active,
      root,
      () => emit('tick'),
      () => emit('done'),
      'p, li',
      10,
    )
    return () =>
      h('div', { ref: root }, [
        h('p', 'one'),
        h('ul', [h('li', 'a'), h('li', 'b')]),
        h('p', 'two'),
      ])
  },
})

describe('useTopDownReveal', () => {
  it('sweeps every leaf unit in one pass and signals done', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mount(Host)
      await vi.waitFor(() => expect(wrapper.findAll('p, li').length).toBe(4))
      await nextTick()
      expect(wrapper.emitted('tick')).toBeTruthy()
      const units = wrapper.findAll('p, li')
      expect(units.length).toBe(4)
      for (const node of units) expect(node.attributes('data-reveal-item')).toBe('true')
      await vi.advanceTimersByTimeAsync(400)
      await flushPromises()
      expect(wrapper.emitted('done')).toBeTruthy()
      expect((wrapper.emitted('tick') ?? []).length).toBeGreaterThan(1)
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('shows everything at once when inactive', async () => {
    const wrapper = mount(Host, { props: { active: false } })
    await nextTick()
    const units = wrapper.findAll('p, li')
    expect(units.every((node) => node.attributes('data-reveal-item') !== 'false')).toBe(true)
    expect(wrapper.emitted('done')).toBeUndefined()
    wrapper.unmount()
  })

  it('emits no progress while inactive and none on unmount of an unstarted card', async () => {
    const progress: number[] = []
    const done = vi.fn()
    const IdleHost = defineComponent({
      setup() {
        const root = ref<HTMLElement | null>(null)
        const active = ref(false)
        useTopDownReveal(
          active,
          root,
          undefined,
          done,
          'p',
          10,
          (value) => progress.push(value),
        )
        return () => h('div', { ref: root }, [h('p', 'one')])
      },
    })
    const wrapper = mount(IdleHost)
    await nextTick()
    expect(progress).toEqual([])
    expect(done).not.toHaveBeenCalled()
    wrapper.unmount()
    expect(progress).toEqual([])
    expect(done).not.toHaveBeenCalled()
  })

  it('reports progress 1 and done when an active card stops mid-sweep', async () => {
    vi.useFakeTimers()
    try {
      const progress: number[] = []
      const done = vi.fn()
      const active = ref(true)
      const HostWithActive = defineComponent({
        setup() {
          const root = ref<HTMLElement | null>(null)
          useTopDownReveal(
            active,
            root,
            undefined,
            done,
            'p',
            10,
            (value) => progress.push(value),
          )
          return () => h('div', { ref: root }, [h('p', 'one two three four')])
        },
      })
      const wrapper = mount(HostWithActive)
      await nextTick()
      await nextTick()
      active.value = false
      await nextTick()
      expect(progress.at(-1)).toBe(1)
      expect(done).toHaveBeenCalledTimes(1)
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('reports 0-to-1 progress over the sweep', async () => {
    vi.useFakeTimers()
    try {
      const progress: number[] = []
      const ProgressHost = defineComponent({
        setup() {
          const root = ref<HTMLElement | null>(null)
          const active = ref(true)
          useTopDownReveal(
            active,
            root,
            undefined,
            undefined,
            'p',
            10,
            (value) => progress.push(value),
          )
          return () => h('div', { ref: root }, [h('p', 'one two three')])
        },
      })
      const wrapper = mount(ProgressHost)
      await vi.waitFor(() => expect(wrapper.find('p').exists()).toBe(true))
      await nextTick()
      expect(progress[0]).toBe(0)
      await vi.advanceTimersByTimeAsync(2000)
      await flushPromises()
      expect(progress.at(-1)).toBe(1)
      expect(progress.some((value) => value > 0 && value < 1)).toBe(true)
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('keeps atomic citation marks in the same word sweep instead of hiding their text', async () => {
    vi.useFakeTimers()
    try {
      const AtomicHost = defineComponent({
        setup() {
          const root = ref<HTMLElement | null>(null)
          const active = ref(true)
          useTopDownReveal(active, root, undefined, undefined, 'p', 10)
          return () =>
            h('div', { ref: root }, [
              h('p', [
                'The claim ',
                h('button', { class: 'reveal-atomic', type: 'button' }, '[5]'),
                ' continues here.',
              ]),
            ])
        },
      })
      const wrapper = mount(AtomicHost)
      await vi.waitFor(() => expect(wrapper.find('p').exists()).toBe(true))
      await nextTick()
      const words = wrapper.findAll('.reveal-word')
      expect(words.map((word) => word.text())).toEqual(['The', 'claim', '[5]', 'continues', 'here.'])
      const delays = words.map((word) =>
        Number.parseInt((word.element as HTMLElement).style.animationDelay, 10),
      )
      for (let i = 1; i < delays.length; i++) {
        expect(delays[i]!).toBeGreaterThan(delays[i - 1]!)
      }
      const chip = wrapper.get('button')
      expect(chip.classes()).toContain('reveal-word')
      expect(chip.attributes('data-reveal-word')).toBe('true')
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('leaves disclosure content inside data-reveal-skip unwrapped and visible', async () => {
    vi.useFakeTimers()
    try {
      const SkipHost = defineComponent({
        props: { open: { type: Boolean, default: false } },
        setup(props) {
          const root = ref<HTMLElement | null>(null)
          const active = ref(true)
          useTopDownReveal(active, root, undefined, undefined, 'p, li', 10)
          return () =>
            h('div', { ref: root }, [
              h('p', 'before'),
              props.open
                ? h('div', { 'data-reveal-skip': 'true' }, [
                    h('ul', [h('li', 'first item'), h('li', 'second item')]),
                  ])
                : null,
            ])
        },
      })
      const wrapper = mount(SkipHost)
      await vi.waitFor(() => expect(wrapper.find('p').exists()).toBe(true))
      await nextTick()
      expect(wrapper.findAll('li')).toHaveLength(0)
      await wrapper.setProps({ open: true })
      await nextTick()
      await nextTick()
      const items = wrapper.findAll('li')
      expect(items).toHaveLength(2)
      for (const item of items) {
        expect(item.attributes('data-reveal-item')).toBe('true')
        expect(item.findAll('.reveal-word')).toHaveLength(0)
      }
      expect(items[0]!.text()).toBe('first item')
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('advances word delays across the whole card instead of restarting per unit', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mount(Host)
      await vi.waitFor(() => expect(wrapper.findAll('p, li').length).toBe(4))
      await nextTick()
      const words = wrapper.findAll('.reveal-word')
      expect(words.map((word) => word.text())).toEqual(['one', 'a', 'b', 'two'])
      for (const word of words) expect(word.attributes('data-reveal-word')).toBe('true')
      const delays = words.map((word) =>
        Number.parseInt((word.element as HTMLElement).style.animationDelay, 10),
      )
      for (let i = 1; i < delays.length; i++) {
        expect(delays[i]!).toBeGreaterThan(delays[i - 1]!)
      }
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })
})
