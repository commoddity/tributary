import { getCurrentInstance, onBeforeUnmount, ref, watch, type Ref } from 'vue'

export const TYPE_CHAR_MS = 28
export const DWELL_BASE_MS = 2000
export const DWELL_PER_CHAR_MS = 18
export const DWELL_MAX_MS = 4000
export const DWELL_FLOOR_MS = 600

export type NarrationMessage = {
  detail: string
  flavour: string
  stage: string
  raw?: string
}

export function dwellFor(chars: number, typedDuration: number): number {
  const target = Math.min(DWELL_MAX_MS, Math.max(DWELL_BASE_MS, DWELL_BASE_MS + DWELL_PER_CHAR_MS * chars))
  return Math.max(DWELL_FLOOR_MS, target - typedDuration)
}

export function useResearchNarration(running: Ref<boolean>) {
  const detail = ref('')
  const flavour = ref('')
  const raw = ref('')
  const typing = ref(false)

  let current: NarrationMessage | null = null
  let pending: NarrationMessage | null = null
  let typingTimer: ReturnType<typeof setTimeout> | undefined
  let dwellTimer: ReturnType<typeof setTimeout> | undefined
  let detailProgress = 0
  let flavourProgress = 0
  let typingActive = false

  function clearTimers() {
    if (typingTimer !== undefined) clearTimeout(typingTimer)
    if (dwellTimer !== undefined) clearTimeout(dwellTimer)
    typingTimer = undefined
    dwellTimer = undefined
    typingActive = false
    typing.value = false
  }

  function swapNow() {
    const next = pending
    pending = null
    if (next === null) return
    current = next
    startTyping()
  }

  function scheduleDwell(message: NarrationMessage, typedDuration: number) {
    if (dwellTimer !== undefined) clearTimeout(dwellTimer)
    if (pending !== null) {
      swapNow()
      return
    }
    const chars = message.detail.length + message.flavour.length
    const hold = dwellFor(chars, typedDuration)
    dwellTimer = setTimeout(() => {
      dwellTimer = undefined
      swapNow()
    }, hold)
  }

  function startTyping() {
    if (current === null) return
    const message = current
    detailProgress = 0
    flavourProgress = 0
    detail.value = ''
    flavour.value = ''
    raw.value = message.raw ?? message.detail
    typingActive = true
    typing.value = message.detail.length > 0 || message.flavour.length > 0
    const detailLen = message.detail.length
    const flavourLen = message.flavour.length
    const total = Math.max(detailLen, flavourLen)
    if (total === 0) {
      typingActive = false
      typing.value = false
      scheduleDwell(message, 0)
      return
    }
    const tick = () => {
      detailProgress = Math.min(detailLen, detailProgress + 1)
      flavourProgress = Math.min(flavourLen, flavourProgress + 1)
      detail.value = message.detail.slice(0, detailProgress)
      flavour.value = message.flavour.slice(0, flavourProgress)
      if (detailProgress < detailLen || flavourProgress < flavourLen) {
        typingTimer = setTimeout(tick, TYPE_CHAR_MS)
        return
      }
      typingTimer = undefined
      typingActive = false
      typing.value = false
      scheduleDwell(message, total * TYPE_CHAR_MS)
    }
    typingTimer = setTimeout(tick, TYPE_CHAR_MS)
  }

  function feed(message: NarrationMessage) {
    if (!running.value) return
    if (current === null) {
      current = message
      startTyping()
      return
    }
    if (current.detail === message.detail && current.flavour === message.flavour) return
    if (pending !== null) {
      if (pending.detail === message.detail && pending.flavour === message.flavour) return
      if (message.stage !== pending.stage) {
        clearTimers()
        current = message
        pending = null
        startTyping()
        return
      }
      pending = message
      return
    }
    if (message.stage !== current.stage) {
      clearTimers()
      current = message
      startTyping()
      return
    }
    if (typingActive || dwellTimer !== undefined) {
      pending = message
      return
    }
    current = message
    startTyping()
  }

  function reset() {
    clearTimers()
    current = null
    pending = null
    detailProgress = 0
    flavourProgress = 0
    detail.value = ''
    flavour.value = ''
    raw.value = ''
  }

  watch(running, (isRunning) => {
    if (!isRunning) reset()
  })

  if (getCurrentInstance()) {
    onBeforeUnmount(() => {
      clearTimers()
    })
  }

  return { detail, flavour, raw, typing, feed, reset }
}
