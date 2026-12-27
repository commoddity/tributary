// @vitest-environment jsdom

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import ExportRail from './ExportRail.vue'

const downloadExport = vi.fn()
vi.mock('@/lib/export', async () => {
  const actual = await vi.importActual<typeof import('@/lib/export')>('@/lib/export')
  return {
    ...actual,
    downloadExport: (...args: unknown[]) => downloadExport(...args),
  }
})

afterEach(() => {
  downloadExport.mockReset()
  document.body.innerHTML = ''
})

describe('ExportRail', () => {
  it('is desktop only and appears once a report has completed', () => {
    const wrapper = mount(ExportRail, { props: { jobId: 'job-a' } })
    const rail = wrapper.get('[data-testid="export-rail"]')
    expect(rail.classes()).toContain('hidden')
    expect(rail.classes()).toContain('lg:flex')
    expect(rail.classes()).toContain('fixed')
    expect(rail.attributes('style')).toContain('right:')
  })

  it('renders nothing while the thread has no finished report', () => {
    const wrapper = mount(ExportRail, { props: { jobId: '' } })
    expect(wrapper.find('[data-testid="export-rail"]').exists()).toBe(false)
  })

  it('offers Print/PDF, EPUB and Markdown as icon buttons with tooltips', () => {
    const wrapper = mount(ExportRail, { props: { jobId: 'job-a' } })
    const buttons = wrapper.findAll('[data-testid="export-rail"] button')
    expect(buttons.map((button) => button.attributes('aria-label'))).toEqual([
      'Print or save as PDF',
      'Download as EPUB',
      'Download as Markdown',
    ])
    for (const button of buttons) {
      expect(button.attributes('aria-label')).toBeTruthy()
    }
  })

  it('exports the combined all-turns document for the newest report', async () => {
    const wrapper = mount(ExportRail, { props: { jobId: 'job-a' } })
    const buttons = wrapper.findAll('[data-testid="export-rail"] button')
    await buttons[0]!.trigger('click')
    await flushPromises()
    expect(downloadExport).toHaveBeenCalledWith('/v1/research/job-a/compile.html', 'html')

    await buttons[1]!.trigger('click')
    await flushPromises()
    expect(downloadExport).toHaveBeenCalledWith('/v1/research/job-a/compile.epub', 'epub')

    await buttons[2]!.trigger('click')
    await flushPromises()
    expect(downloadExport).toHaveBeenCalledWith('/v1/research/job-a/compile.md', 'markdown')
  })
})
