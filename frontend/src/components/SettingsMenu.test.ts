// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import SettingsMenu from './SettingsMenu.vue'

describe('SettingsMenu', () => {
  it('opens the account modal directly, with no dropdown', async () => {
    const wrapper = mount(SettingsMenu, { attachTo: document.body })
    await wrapper.get('button[aria-label="Settings"]').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('open-account')).toHaveLength(1)
    expect(document.body.querySelector('[data-slot="dropdown-menu-content"]')).toBeNull()
    wrapper.unmount()
    document.body.innerHTML = ''
  })

  it('offers no route to the admin view', async () => {
    const wrapper = mount(SettingsMenu, { attachTo: document.body })
    await wrapper.get('button[aria-label="Settings"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('Admin')
    expect(document.body.querySelector('[data-testid="settings-admin"]')).toBeNull()
    wrapper.unmount()
    document.body.innerHTML = ''
  })
})
