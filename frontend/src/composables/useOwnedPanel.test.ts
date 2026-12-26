// @vitest-environment jsdom

import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { mount } from '@vue/test-utils'

import { useOwnedPanel } from './useOwnedPanel'

function harness() {
  const panelOpen = ref(false)
  const modalOpen = ref(true)
  const closePanel = vi.fn(() => {
    panelOpen.value = false
  })
  const owner = useOwnedPanel({ panelOpen, modalOpen, closePanel })
  const wrapper = mount(
    defineComponent({
      setup() {
        return () => h('div', 'x')
      },
    }),
  )
  return { panelOpen, modalOpen, closePanel, owner, wrapper }
}

describe('useOwnedPanel', () => {
  it('closes the panel it opened when the modal closes', async () => {
    const { panelOpen, modalOpen, closePanel, owner, wrapper } = harness()
    owner.claim()
    panelOpen.value = true
    await flushPromises()

    modalOpen.value = false
    await flushPromises()
    expect(closePanel).toHaveBeenCalledTimes(1)
    expect(panelOpen.value).toBe(false)
    wrapper.unmount()
  })

  it('leaves a panel the reader opened themselves alone', async () => {
    const { panelOpen, modalOpen, closePanel, wrapper } = harness()
    panelOpen.value = true
    await flushPromises()

    modalOpen.value = false
    await flushPromises()
    expect(closePanel).not.toHaveBeenCalled()
    expect(panelOpen.value).toBe(true)
    wrapper.unmount()
  })

  it('stops owning the panel once the modal releases it', async () => {
    const { panelOpen, modalOpen, closePanel, owner, wrapper } = harness()
    owner.claim()
    panelOpen.value = true
    owner.release()
    await new Promise((resolve) => setTimeout(resolve, 0))

    modalOpen.value = false
    await flushPromises()
    expect(closePanel).not.toHaveBeenCalled()
    expect(panelOpen.value).toBe(true)
    wrapper.unmount()
  })

  it('forgets ownership when the panel is closed by hand', async () => {
    const { panelOpen, modalOpen, closePanel, owner, wrapper } = harness()
    owner.claim()
    panelOpen.value = true
    await flushPromises()
    panelOpen.value = false
    await flushPromises()

    panelOpen.value = true
    await flushPromises()
    modalOpen.value = false
    await flushPromises()
    expect(closePanel).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
