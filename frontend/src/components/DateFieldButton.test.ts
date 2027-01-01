// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { CalendarDate } from '@internationalized/date'
import { describe, expect, it } from 'vitest'

import DateFieldButton from './DateFieldButton.vue'

async function openCalendar() {
  const wrapper = mount(DateFieldButton, {
    attachTo: document.body,
    props: { label: 'From', value: null, testid: 'from' },
  })
  await wrapper.get('[data-testid="from"]').trigger('click')
  await flushPromises()
  return wrapper
}

function el(testid: string): HTMLElement | null {
  return document.querySelector(`[data-testid="${testid}"]`)
}

describe('DateFieldButton', () => {
  it('names the chosen day in words, and the empty state in a sentence', () => {
    const empty = mount(DateFieldButton, { props: { label: 'From', value: null, testid: 'from' } })
    expect(empty.get('[data-testid="from"]').text()).toBe('Choose a date')
    empty.unmount()

    const chosen = mount(DateFieldButton, {
      props: { label: 'From', value: new CalendarDate(1945, 5, 8), testid: 'from' },
    })
    expect(chosen.get('[data-testid="from"]').text()).toBe('8 May 1945')
    chosen.unmount()
  })

  it('offers a year and a month beside the grid, so a date decades back takes two choices', async () => {
    const wrapper = await openCalendar()
    const year = el('from-year') as HTMLSelectElement | null
    const month = el('from-month') as HTMLSelectElement | null
    expect(year, 'the year select is what makes 1945 reachable').not.toBeNull()
    expect(month).not.toBeNull()

    const years = Array.from(year!.options).map((option) => Number(option.value))
    expect(years).toContain(1945)
    expect(Math.min(...years)).toBeLessThanOrEqual(1800)
    wrapper.unmount()
  })

  it('moves the grid to the chosen year without choosing a date', async () => {
    const wrapper = await openCalendar()
    const year = el('from-year') as HTMLSelectElement
    year.value = '1945'
    year.dispatchEvent(new Event('change'))
    await flushPromises()

    expect(wrapper.emitted('update:value')).toBeUndefined()
    const heading = document.querySelector('[data-slot="calendar"]')?.textContent ?? ''
    expect(heading).toContain('1945')
    wrapper.unmount()
  })

  it('reports the day a reader picks in the moved grid', async () => {
    const wrapper = await openCalendar()
    const year = el('from-year') as HTMLSelectElement
    year.value = '1945'
    year.dispatchEvent(new Event('change'))
    await flushPromises()

    const cell = Array.from(
      document.querySelectorAll('[data-slot="calendar"] [data-reka-calendar-cell-trigger]'),
    ).find((node) => (node as HTMLElement).dataset.value?.startsWith('1945-')) as
      | HTMLElement
      | undefined
    expect(cell).not.toBeNull()
    cell!.click()
    await flushPromises()

    const emitted = wrapper.emitted('update:value')?.[0]?.[0] as CalendarDate
    expect(emitted?.year).toBe(1945)
    wrapper.unmount()
  })

  it('clears the answer on request', async () => {
    const wrapper = mount(DateFieldButton, {
      attachTo: document.body,
      props: { label: 'From', value: new CalendarDate(1945, 5, 8), testid: 'from' },
    })
    await wrapper.get('[data-testid="from"]').trigger('click')
    await flushPromises()
    ;(el('from-clear') as HTMLElement).click()
    await flushPromises()
    expect(wrapper.emitted('update:value')?.[0]).toEqual([null])
    wrapper.unmount()
  })
})
