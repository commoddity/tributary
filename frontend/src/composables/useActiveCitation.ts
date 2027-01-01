import { ref } from 'vue'

const activeId = ref<symbol | null>(null)

export function useActiveCitation() {
  const id = Symbol('citation')
  function take() {
    activeId.value = id
  }
  function release() {
    if (activeId.value === id) {
      activeId.value = null
    }
  }
  function isActive() {
    return activeId.value === id
  }
  function isSuperseded() {
    return activeId.value !== null && activeId.value !== id
  }
  return { activeId, id, take, release, isActive, isSuperseded }
}
