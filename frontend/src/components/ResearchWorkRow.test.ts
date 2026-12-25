// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchWorkRow from './ResearchWorkRow.vue'

const work = {
  title: 'Dark Days in Ghana',
  author: 'Kwame Nkrumah',
  year: 1968,
  kind: 'book',
  url: 'https://example.org/book.pdf',
  in_corpus: true,
}

function mountRow(props: Partial<InstanceType<typeof ResearchWorkRow>['$props']> = {}) {
  return mount(ResearchWorkRow, {
    props: {
      work,
      excluded: false,
      pending: false,
      disabled: false,
      allowExclude: false,
      ...props,
    },
  })
}

describe('ResearchWorkRow', () => {
  it('adds a work when the card body is clicked', async () => {
    const wrapper = mountRow()
    await wrapper.get('[data-testid="research-plan-expected-meta"]').trigger('click')
    expect(wrapper.emitted('add')).toEqual([['Dark Days in Ghana']])
    wrapper.unmount()
  })

  it('removes a pending work when the card body is clicked', async () => {
    const wrapper = mountRow({ pending: true })
    await wrapper.trigger('click')
    expect(wrapper.emitted('remove')).toEqual([['Dark Days in Ghana']])
    wrapper.unmount()
  })

  it('still toggles only once when the focus button is clicked', async () => {
    const wrapper = mountRow()
    await wrapper.get('[data-testid="research-plan-expected-add"]').trigger('click')
    expect(wrapper.emitted('add')).toEqual([['Dark Days in Ghana']])
    wrapper.unmount()
  })

  it('does not toggle when the title button opens the book dialog', async () => {
    const wrapper = mountRow({ work: { ...work, url: 'https://example.org/book.pdf' } })
    await wrapper.get('[data-testid="research-plan-work-title-download"]').trigger('click')
    expect(wrapper.emitted('add')).toBeUndefined()
    wrapper.unmount()
  })
})
