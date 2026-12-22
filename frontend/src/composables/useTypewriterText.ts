import { getCurrentInstance, onBeforeUnmount, ref, watch, type Ref } from 'vue'

import { TYPE_CHAR_MS } from '@/composables/useResearchNarration'

export function useTypewriterText(
  active: Ref<boolean>,
  text: Ref<string>,
  charMs = TYPE_CHAR_MS,
  onDone?: () => void,
) {
  const shown = ref('')
  const typing = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined

  function stop() {
    if (timer !== undefined) clearTimeout(timer)
    timer = undefined
    typing.value = false
  }

  function flush() {
    const wasTyping = typing.value
    stop()
    shown.value = text.value
    if (wasTyping) onDone?.()
  }

  function tick(full: string, index: number) {
    shown.value = full.slice(0, index)
    if (index >= full.length) {
      stop()
      onDone?.()
      return
    }
    typing.value = true
    timer = setTimeout(() => tick(full, index + 1), charMs)
  }

  function start() {
    stop()
    const full = text.value
    if (full === '') {
      shown.value = ''
      onDone?.()
      return
    }
    tick(full, 1)
  }

  watch(
    active,
    (isActive) => {
      if (!isActive) {
        flush()
        return
      }
      start()
    },
    { immediate: true },
  )

  watch(text, () => {
    if (!active.value) {
      shown.value = text.value
      return
    }
    start()
  })

  if (getCurrentInstance()) {
    onBeforeUnmount(() => stop())
  }

  return { shown, typing, start, flush }
}
