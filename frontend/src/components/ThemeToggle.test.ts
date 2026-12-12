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

  /**
   * The choice is stored, because a switch that forgets is worse than none: the reader
   * sets it once and finds the OS theme back on the next reload.
   */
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

  /**
   * The label names the theme a click switches TO.
   *
   * A label naming the current theme reads as a status, and its click as unexplained:
   * the reader sees "Dark" over a dark page and cannot tell what pressing it does.
   */
  it('names the theme it switches to, not the current one', async () => {
    const wrapper = mountToggle()
    expect(wrapper.get('[data-testid="theme-toggle"]').attributes('aria-label')).toBe('Switch to dark theme')

    await wrapper.get('[data-testid="theme-toggle"]').trigger('click')
    expect(wrapper.get('[data-testid="theme-toggle"]').attributes('aria-label')).toBe('Switch to light theme')
    wrapper.unmount()
  })

  // The switch starts from whatever the pre-paint script decided, or it shows the wrong
  // icon on a page that is already dark.
  it('reads the theme the page loaded with', () => {
    document.documentElement.classList.add('dark')
    const wrapper = mountToggle()
    expect(wrapper.get('[data-testid="theme-toggle"]').attributes('aria-label')).toBe('Switch to light theme')
    wrapper.unmount()
  })
})
