// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import ThemeToggle from './ThemeToggle.vue'

function mountToggle() {
  return mount(ThemeToggle, { attachTo: document.body })
}

describe('ThemeToggle', () => {
  beforeEach(() => {
    document.documentElement.classList.remove('dark')
    document.documentElement.style.colorScheme = ''
    localStorage.clear()
  })

  afterEach(() => {
    document.body.innerHTML = ''
    document.documentElement.classList.remove('dark')
  })

  it('records the choice in local storage', async () => {
    const wrapper = mountToggle()
    expect(document.documentElement.classList.contains('dark')).toBe(false)

    await wrapper.get('[data-testid="theme-toggle"]').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(localStorage.getItem('tributary.theme')).toBe('dark')
    expect(document.documentElement.style.colorScheme).toBe('dark')

    await wrapper.get('[data-testid="theme-toggle"]').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(localStorage.getItem('tributary.theme')).toBe('light')
    wrapper.unmount()
  })

  it('names the theme it switches to, not the current one', async () => {
    const wrapper = mountToggle()
    expect(wrapper.get('[data-testid="theme-toggle"]').attributes('aria-label')).toBe('Switch to dark theme')

    await wrapper.get('[data-testid="theme-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="theme-toggle"]').attributes('aria-label')).toBe('Switch to light theme')
    wrapper.unmount()
  })

  it('shows Dark mode or Light mode as visible text', async () => {
    const wrapper = mountToggle()
    expect(wrapper.get('[data-testid="theme-toggle"]').text()).toContain('Light mode')

    await wrapper.get('[data-testid="theme-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="theme-toggle"]').text()).toContain('Dark mode')
    wrapper.unmount()
  })

  it('reads the theme the page loaded with', () => {
    document.documentElement.classList.add('dark')
    const wrapper = mountToggle()
    expect(wrapper.get('[data-testid="theme-toggle"]').attributes('aria-label')).toBe('Switch to light theme')
    wrapper.unmount()
  })
})
