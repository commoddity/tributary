import { computed, ref, watch, type Ref } from 'vue'

export function useSequentialReveal(enabled: Ref<boolean>, sectionCount: Ref<number>) {
  const step = ref(0)
  const done = ref(false)

  function reset() {
    step.value = 0
    done.value = !enabled.value
    if (enabled.value && sectionCount.value <= 0) done.value = true
  }

  watch([enabled, sectionCount], reset, { immediate: true })

  const openThrough = computed(() => (enabled.value ? step.value : sectionCount.value))

  function visible(index: number): boolean {
    return !enabled.value || index <= openThrough.value
  }

  function sectionActive(index: number): boolean {
    return enabled.value && index === step.value && !done.value
  }

  function completeSection(index: number) {
    if (!enabled.value || done.value) return
    if (index !== step.value) return
    if (step.value + 1 >= sectionCount.value) {
      step.value = sectionCount.value
      done.value = true
      return
    }
    step.value += 1
  }

  function skip() {
    step.value = sectionCount.value
    done.value = true
  }

  return { step, done, visible, sectionActive, completeSection, skip }
}