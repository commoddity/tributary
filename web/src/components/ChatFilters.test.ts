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
    const book = wrapper.findAll('button').find((button) => button.text() === 'book')
    const named = wrapper.findAll('button').find((button) => button.text() === 'Public Domain Shelf')
    const fallback = wrapper.findAll('button').find((button) => button.text() === 'pg-2')
    expect(book?.attributes('aria-pressed')).toBe('false')
    expect(named?.attributes('aria-pressed')).toBe('false')
    expect(fallback?.attributes('aria-pressed')).toBe('false')
    await book?.trigger('click')
    expect(book?.attributes('aria-pressed')).toBe('true')
    expect(wrapper.vm.selectedKinds).toEqual(['book'])
    await book?.trigger('click')
    expect(book?.attributes('aria-pressed')).toBe('false')
    expect(wrapper.vm.selectedKinds).toEqual([])
  })
})
