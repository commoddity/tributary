// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'
import { describe, expect, it } from 'vitest'

import ChatFilters from './ChatFilters.vue'

const Parent = defineComponent({
  components: { ChatFilters },
  setup() {
    const selectedKinds = ref<string[]>([])
    const selectedSources = ref<string[]>([])
    function toggle(list: string[], value: string) {
      return list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
    }
    function toggleKind(kind: string) {
      selectedKinds.value = toggle(selectedKinds.value, kind)
    }
    function toggleSource(id: string) {
      selectedSources.value = toggle(selectedSources.value, id)
    }
    return { selectedKinds, selectedSources, toggleKind, toggleSource }
  },
  template: `
    <ChatFilters
      :kinds="[{ kind: 'book', count: 1 }]"
      :sources="[{ id: 'pg-1', name: 'Public Domain Shelf', count: 1 }, { id: 'pg-2', name: '', count: 1 }]"
      :selected-kinds="selectedKinds"
      :selected-sources="selectedSources"
      @toggle-kind="toggleKind"
      @toggle-source="toggleSource"
    />
  `,
})

describe('ChatFilters', () => {
  it('toggles a kind from the parent selection', async () => {
    const wrapper = mount(Parent)
    // Kind labels are capitalised for display; the value sent stays lowercase.
    const book = wrapper.findAll('button').find((button) => button.text().startsWith('Book'))
    expect(book?.attributes('aria-pressed')).toBe('false')
    await book?.trigger('click')
    expect(book?.attributes('aria-pressed')).toBe('true')
    expect(wrapper.vm.selectedKinds).toEqual(['book'])
    await book?.trigger('click')
    expect(book?.attributes('aria-pressed')).toBe('false')
    expect(wrapper.vm.selectedKinds).toEqual([])
  })

  it('keeps sources behind a multiselect instead of a wall of chips', () => {
    const wrapper = mount(Parent)
    // No source is a button until the picker is opened.
    expect(wrapper.findAll('button').some((button) => button.text() === 'Public Domain Shelf')).toBe(false)
    expect(wrapper.get('[aria-label="Choose sources"]').exists()).toBe(true)
  })
})
