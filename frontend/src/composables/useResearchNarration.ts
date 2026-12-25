import { getCurrentInstance, onBeforeUnmount, ref, watch, type Ref } from 'vue'

export const TYPE_CHAR_MS = 28
export const READ_HOLD_FLOOR_MS = 4000
export const READ_HOLD_PER_CHAR_MS = 45
export const READ_HOLD_MAX_MS = 10000
export const REVEAL_MS = 250
export const DWELL_BASE_MS = 2500
export const DWELL_PER_CHAR_MS = 15
export const DWELL_MAX_MS = 6000
export const DWELL_FLOOR_MS = 2500

export type NarrationMessage = {
  detail: string
  flavour: string
  /** Each entry is one flavour line; several entries cycle while detail is stable. */
  flavours?: string[]
  stage: string
  /** Lines already shown are remembered per scope, so a new phase can reuse wording. */
  scope?: string
  raw?: string
}

export function dwellFor(chars: number, _typedDuration = 0): number {
  const target = Math.min(DWELL_MAX_MS, Math.max(DWELL_BASE_MS, DWELL_BASE_MS + DWELL_PER_CHAR_MS * chars))
  return Math.max(DWELL_FLOOR_MS, target)
}

/** readHoldFor is the time a typed line stays readable before it advances. */
export function readHoldFor(chars: number, typedDuration: number): number {
  const hold = Math.min(READ_HOLD_MAX_MS, Math.max(READ_HOLD_FLOOR_MS, chars * READ_HOLD_PER_CHAR_MS))
  return Math.max(hold, typedDuration)
}

export function useResearchNarration(running: Ref<boolean>) {
  const detail = ref('')
  const flavour = ref('')
  const raw = ref('')
  const typing = ref(false)
  const revealing = ref(false)

  let current: NarrationMessage | null = null
  let lines: string[] = []
  let lineIndex = 0
  let pending: NarrationMessage | null = null
  let detailTimer: ReturnType<typeof setTimeout> | undefined
  let typingTimer: ReturnType<typeof setTimeout> | undefined
  let dwellTimer: ReturnType<typeof setTimeout> | undefined
  let flavourProgress = 0
  let typingActive = false
  let revealingNow = false
  const seenLines = new Set<string>()

  function clearTimers() {
    if (detailTimer !== undefined) clearTimeout(detailTimer)
    if (typingTimer !== undefined) clearTimeout(typingTimer)
    if (dwellTimer !== undefined) clearTimeout(dwellTimer)
    detailTimer = undefined
    typingTimer = undefined
    dwellTimer = undefined
    typingActive = false
    revealingNow = false
    typing.value = false
    revealing.value = false
  }

  function busy(): boolean {
    return typingActive || dwellTimer !== undefined
  }

  function startLine() {
    if (current === null || lineIndex < 0) return
    const line = lines[lineIndex] ?? ''
    if (line !== '') seenLines.add(line)
    flavourProgress = 0
    flavour.value = ''
    typingActive = line.length > 0
    typing.value = line.length > 0
    if (line.length === 0) {
      scheduleHold(0)
      return
    }
    const tick = () => {
      flavourProgress = Math.min(line.length, flavourProgress + 1)
      flavour.value = line.slice(0, flavourProgress)
      if (flavourProgress < line.length) {
        typingTimer = setTimeout(tick, TYPE_CHAR_MS)
        return
      }
      typingTimer = undefined
      typingActive = false
      typing.value = false
      scheduleHold(line.length * TYPE_CHAR_MS)
    }
    typingTimer = setTimeout(tick, TYPE_CHAR_MS)
  }

  function nextUnseen(from: number): number {
    for (let step = 1; step <= lines.length; step++) {
      const index = (from + step) % lines.length
      if (!seenLines.has(lines[index] ?? '')) return index
    }
    return -1
  }

  function scheduleHold(typedDuration: number) {
    if (dwellTimer !== undefined) clearTimeout(dwellTimer)
    if (pending !== null) {
      swapNow()
      return
    }
    const line = lineIndex >= 0 ? (lines[lineIndex] ?? '') : ''
    const hold = readHoldFor(line.length, typedDuration)
    dwellTimer = setTimeout(() => {
      dwellTimer = undefined
      const next = nextUnseen(lineIndex)
      if (next !== -1) {
        lineIndex = next
        startLine()
        return
      }
      swapNow()
    }, hold)
  }

  function swapNow() {
    const next = pending
    pending = null
    if (next === null) return
    apply(next)
  }

  function apply(message: NarrationMessage) {
    if (detailTimer !== undefined) clearTimeout(detailTimer)
    detailTimer = undefined
    revealingNow = false
    const stageKept = current !== null && current.stage === message.stage
    const scoped = current === null || current.scope === message.scope
    if (!scoped) seenLines.clear()
    const previousLines = lines
    current = message
    const provided = message.flavours && message.flavours.length > 0
      ? message.flavours
      : message.flavour.split('\n')
    const split = Array.from(new Set(provided.filter((line) => line !== '')))
    lines = split.length > 0 ? split : ['']
    const linesKept =
      stageKept &&
      previousLines.length === lines.length &&
      previousLines.every((line, index) => line === lines[index])
    if (linesKept) {
      lineIndex = lineIndex % lines.length
      if (seenLines.has(lines[lineIndex] ?? '')) {
        const next = nextUnseen(lineIndex)
        if (next !== -1) lineIndex = next
      }
    } else {
      const unseen = lines.findIndex((line) => !seenLines.has(line))
      lineIndex = unseen !== -1 ? unseen : 0
    }
    detail.value = message.detail
    raw.value = message.raw ?? message.detail
    revealingNow = message.detail.length > 0
    revealing.value = revealingNow
    if (!revealingNow) {
      startLine()
      return
    }
    detailTimer = setTimeout(() => {
      detailTimer = undefined
      revealingNow = false
      revealing.value = false
      startLine()
    }, REVEAL_MS)
  }

  function sameLines(a: string[] | undefined, b: string[] | undefined): boolean {
    const left = Array.from(new Set((a ?? []).filter((line) => line !== '')))
    const right = Array.from(new Set((b ?? []).filter((line) => line !== '')))
    return left.length === right.length && left.every((line, index) => line === right[index])
  }

  function feed(message: NarrationMessage) {
    if (!running.value) return
    if (current === null) {
      apply(message)
      return
    }
    const sameFlavour =
      current.flavour === message.flavour && sameLines(current.flavours, message.flavours)
    if (current.detail === message.detail && sameFlavour) return
    const placeholder = current.detail === ''
    if (placeholder) {
      if (dwellTimer !== undefined) clearTimeout(dwellTimer)
      dwellTimer = undefined
      apply(message)
      return
    }
    if (message.stage !== current.stage && revealingNow) {
      pending = null
      apply(message)
      return
    }
    if (current.detail !== message.detail) {
      if (busy()) {
        pending = message
        return
      }
      apply(message)
      return
    }
    if (!sameLines(current.flavours, message.flavours)) {
      current = { ...current, flavours: message.flavours }
      lines = Array.from(
        new Set((message.flavours ?? message.flavour.split('\n')).filter((line) => line !== '')),
      )
      if (lines.length === 0) lines = ['']
      const unseen = lines.findIndex((line) => !seenLines.has(line))
      if (unseen !== -1) {
        if (dwellTimer !== undefined) clearTimeout(dwellTimer)
        dwellTimer = undefined
        lineIndex = unseen
        startLine()
      }
      return
    }
    current = { ...current, flavour: message.flavour, flavours: message.flavours }
  }

  function reset() {
    clearTimers()
    current = null
    pending = null
    lines = []
    lineIndex = 0
    flavourProgress = 0
    seenLines.clear()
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

  return { detail, flavour, raw, typing, revealing, feed, reset }
}
