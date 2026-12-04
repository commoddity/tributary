// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'

import DownloadDialog from './DownloadDialog.vue'

type Props = InstanceType<typeof DownloadDialog>['$props']

/**
 * The dialog portals into document.body, so the rendered markup is read from
 * there rather than from the component's own tree.
 */
function mountDialog(overrides: Partial<Props> = {}) {
  const wrapper = mount(DownloadDialog, {
    props: {
      open: true,
      title: 'River Notes',
      authors: 'A. Example',
      url: 'https://example.test/river.epub',
      ...overrides,
    },
    attachTo: document.body,
  })
  return {
    wrapper,
    text: () => document.body.textContent ?? '',
    button: (label: string) =>
      Array.from(document.body.querySelectorAll('button')).find((b) => b.textContent?.trim() === label),
  }
}

afterEach(() => {
  // Reka keeps portals in body between tests when a wrapper is not cleanly
  // unmounted; clearing it keeps each case honest.
  document.body.innerHTML = ''
})

describe('DownloadDialog', () => {
  it('states the format and host before anything is written to disk', async () => {
    const d = mountDialog()
    await d.wrapper.vm.$nextTick()
    const text = d.text()
    expect(text).toContain('Download this book?')
    expect(text).toContain('River Notes')
    expect(text).toContain('A. Example')
    expect(text).toContain('EPUB')
    expect(text).toContain('example.test')
    d.wrapper.unmount()
  })

  it('renders a reported size', async () => {
    const d = mountDialog({ bytes: 2 * 1024 * 1024 })
    await d.wrapper.vm.$nextTick()
    expect(d.text()).toContain('2.0 MB')
    d.wrapper.unmount()
  })

  it('says the size is unknown rather than inventing one', async () => {
    const d = mountDialog()
    await d.wrapper.vm.$nextTick()
    expect(d.text()).toContain('not reported')
    d.wrapper.unmount()
  })

  it('emits confirm only when the reader asks', async () => {
    const d = mountDialog()
    await d.wrapper.vm.$nextTick()
    const button = d.button('Download')
    expect(button).toBeTruthy()
    expect(d.wrapper.emitted('confirm')).toBeUndefined()
    button!.click()
    await d.wrapper.vm.$nextTick()
    expect(d.wrapper.emitted('confirm')).toHaveLength(1)
    d.wrapper.unmount()
  })

  it('cancels without emitting confirm', async () => {
    const d = mountDialog()
    await d.wrapper.vm.$nextTick()
    d.button('Cancel')!.click()
    await d.wrapper.vm.$nextTick()
    expect(d.wrapper.emitted('confirm')).toBeUndefined()
    expect(d.wrapper.emitted('update:open')).toEqual([[false]])
    d.wrapper.unmount()
  })
})
