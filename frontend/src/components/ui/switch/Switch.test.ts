// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import Switch from './Switch.vue'

function control(wrapper: ReturnType<typeof mount>) {
  return wrapper.get('[role="switch"]')
}

describe('Switch', () => {
  it('exposes the switch role and its state', () => {
    expect(control(mount(Switch, { props: { modelValue: false } })).attributes('aria-checked')).toBe('false')
    expect(control(mount(Switch, { props: { modelValue: true } })).attributes('aria-checked')).toBe('true')
  })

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
