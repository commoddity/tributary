// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import Switch from './Switch.vue'

/**
 * A switch is a switch, not a styled checkbox: assistive technology reads the role and
 * the checked state, and the track's colour is driven by the attribute reka-ui sets.
 *
 * The queries go through the rendered button because the component's root is a fragment
 * (the control plus, when a form name is set, a hidden input), and a fragment has no
 * attributes of its own to read.
 */
function control(wrapper: ReturnType<typeof mount>) {
  return wrapper.get('[role="switch"]')
}

describe('Switch', () => {
  it('exposes the switch role and its state', () => {
    expect(control(mount(Switch, { props: { modelValue: false } })).attributes('aria-checked')).toBe('false')
    expect(control(mount(Switch, { props: { modelValue: true } })).attributes('aria-checked')).toBe('true')
  })

  /**
   * The styling must key on an attribute the component actually sets.
   *
   * The generator writes `data-checked:` and `data-unchecked:`, but reka-ui's SwitchRoot
   * emits `data-state` in this version, so every one of those classes was a selector for
   * an attribute that never existed: the track rendered in its off colour whether the
   * switch was on or off.
   */
  it('keys its styling on the attribute it actually sets', async () => {
    const wrapper = mount(Switch, { props: { modelValue: false } })
    expect(control(wrapper).attributes('data-state')).toBe('unchecked')
    const dead = control(wrapper).classes().filter((name) => name.startsWith('data-checked:'))
    expect(dead).toEqual([])

    await wrapper.setProps({ modelValue: true })
    expect(control(wrapper).attributes('data-state')).toBe('checked')
  })

  it('emits the new value when clicked', async () => {
    const wrapper = mount(Switch, { props: { modelValue: false } })
    await control(wrapper).trigger('click')
    expect(wrapper.emitted('update:modelValue')).toEqual([[true]])
  })

  it('does not toggle while disabled', async () => {
    const wrapper = mount(Switch, { props: { modelValue: false, disabled: true } })
    await control(wrapper).trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })
})
