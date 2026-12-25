import { nextTick, onBeforeUnmount, ref, watch, type Ref } from 'vue'

export const REVEAL_UNIT_SELECTOR = [
  '.stream-markdown > *',
  'details',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'p',
  'li',
  'summary',
  'tr',
].join(',')

export const REVEAL_STEP_MS = 118
export const REVEAL_WORD_DELAY_MS = 11
export const REVEAL_WORD_ANIM_MS = 119

export type RevealDriver = {
  revealing: Ref<boolean>
  progress: Ref<number>
  start: () => Promise<void>
  finish: () => void
  stop: () => void
}

function isRevealSkip(node: HTMLElement): boolean {
  return node.closest('[data-reveal-skip="true"]') !== null
}

function leafUnits(root: HTMLElement, selector: string): HTMLElement[] {
  const all = [...root.querySelectorAll<HTMLElement>(selector)]
  for (const child of root.children) {
    if (child instanceof HTMLElement && !all.includes(child)) all.push(child)
  }
  const leaves = all.filter(
    (node) => !isRevealSkip(node) && !all.some((other) => other !== node && node.contains(other)),
  )
  leaves.sort((a, b) => {
    if (a === b) return 0
    return a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1
  })
  return leaves
}

function registerAtomic(element: HTMLElement, counter: { index: number }): void {
  if (element.dataset.revealPlaced === 'true') return
  element.dataset.revealPlaced = 'true'
  element.classList.add('reveal-word')
  element.dataset.revealWord = 'false'
  element.style.setProperty('animation-delay', `${counter.index * REVEAL_WORD_DELAY_MS}ms`)
  counter.index += 1
}

function wrapTextNode(textNode: Text, counter: { index: number }): void {
  const text = textNode.textContent ?? ''
  if (text.trim() === '') return
  const parts = text.split(/(\s+)/)
  const fragment = document.createDocumentFragment()
  for (const part of parts) {
    if (part === '') continue
    if (/^\s+$/.test(part)) {
      fragment.appendChild(document.createTextNode(part))
      continue
    }
    const word = document.createElement('span')
    word.className = 'reveal-word'
    word.dataset.revealWord = 'false'
    word.style.setProperty('animation-delay', `${counter.index * REVEAL_WORD_DELAY_MS}ms`)
    word.textContent = part
    fragment.appendChild(word)
    counter.index += 1
  }
  textNode.parentNode?.replaceChild(fragment, textNode)
}

function wrapUnitWords(node: HTMLElement, counter: { index: number }): boolean {
  if (node.dataset.revealWrapped === 'true') return node.dataset.revealAnim === 'words'
  node.dataset.revealWrapped = 'true'
  const start = counter.index
  const atomics = [...node.querySelectorAll<HTMLElement>('.reveal-atomic')]
  const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT)
  const texts: Text[] = []
  let current = walker.nextNode()
  while (current !== null) {
    const textNode = current as Text
    const parent = textNode.parentElement
    if (
      parent &&
      !parent.closest('pre') &&
      !parent.closest('[data-reveal-skip="true"]') &&
      !atomics.some((element) => element.contains(textNode))
    ) {
      texts.push(textNode)
    }
    current = walker.nextNode()
  }
  let index = 0
  while (texts.length > 0 || index < atomics.length) {
    const textNode = texts[0]
    const atomic = atomics[index]
    if (textNode === undefined) {
      registerAtomic(atomic!, counter)
      index += 1
      continue
    }
    if (atomic === undefined) {
      wrapTextNode(textNode, counter)
      texts.shift()
      continue
    }
    const parent = textNode.parentElement
    if (parent && atomic.parentElement === parent) {
      const pos = textNode.compareDocumentPosition(atomic)
      if (pos & Node.DOCUMENT_POSITION_PRECEDING) {
        registerAtomic(atomic, counter)
        index += 1
        continue
      }
    }
    wrapTextNode(textNode, counter)
    texts.shift()
  }
  for (; index < atomics.length; index += 1) registerAtomic(atomics[index]!, counter)
  const wrapped = counter.index > start
  node.dataset.revealAnim = wrapped ? 'words' : 'unit'
  return wrapped
}

export function useTopDownReveal(
  active: Ref<boolean>,
  root: Ref<HTMLElement | null>,
  onTick?: () => void,
  onDone?: () => void,
  selector = REVEAL_UNIT_SELECTOR,
  stepMs = REVEAL_STEP_MS,
  onProgress?: (value: number) => void,
): RevealDriver {
  const revealing = ref(false)
  const progress = ref(0)
  let timer: ReturnType<typeof setTimeout> | undefined
  let finishTimer: ReturnType<typeof setTimeout> | undefined
  let sweepStart = 0
  let sweepDuration = 0
  let frame: number | undefined
  let observer: MutationObserver | undefined
  let finished = false
  let started = false
  let generation = 0
  let cursor = 0

  function emitProgress(value: number): void {
    const clamped = Math.max(0, Math.min(1, value))
    progress.value = clamped
    onProgress?.(clamped)
  }

  function units(): HTMLElement[] {
    return root.value ? leafUnits(root.value, selector) : []
  }

  function clear() {
    if (timer !== undefined) clearTimeout(timer)
    if (finishTimer !== undefined) clearTimeout(finishTimer)
    if (frame !== undefined && typeof cancelAnimationFrame === 'function') cancelAnimationFrame(frame)
    timer = undefined
    finishTimer = undefined
    frame = undefined
    observer?.disconnect()
    observer = undefined
  }

  function revealUnit(node: HTMLElement, counter: { index: number }): void {
    wrapUnitWords(node, counter)
    node.dataset.revealItem = 'true'
    for (const word of node.querySelectorAll<HTMLElement>('.reveal-word')) {
      word.dataset.revealWord = 'true'
    }
  }

  function revealAtomic(node: HTMLElement): void {
    if (node.dataset.revealWrapped === 'true') return
    const parent = node.parentElement
    const unit = parent?.closest<HTMLElement>(selector)
    if (unit && unit !== node) wrapUnitWords(unit, { index: cursor })
    node.classList.add('reveal-word')
    node.dataset.revealPlaced = 'true'
    node.dataset.revealWord = 'true'
  }

  function revealAll() {
    const counter = { index: 0 }
    for (const node of units()) {
      wrapUnitWords(node, counter)
      node.dataset.revealItem = 'true'
      for (const word of node.querySelectorAll<HTMLElement>('.reveal-word')) {
        word.dataset.revealWord = 'true'
      }
    }
  }

  /** revealSkipped uncovers disclosure content immediately instead of assigning
   * it the sweep's stalled cursor, so opening a guide mid-reveal shows its text. */
  function revealSkipped(): void {
    const skipped = [
      ...(root.value?.querySelectorAll<HTMLElement>('[data-reveal-skip="true"] *') ?? []),
    ]
    for (const element of skipped) {
      element.dataset.revealItem = 'true'
      element.dataset.revealWord = 'true'
    }
  }

  function settle() {
    if (finished) return
    finished = true
    clear()
    emitProgress(1)
    revealing.value = false
    revealAll()
    onTick?.()
    onDone?.()
  }

  function release() {
    if (finished) return
    finished = true
    clear()
    if (started) {
      emitProgress(1)
    }
    revealing.value = false
    revealAll()
    if (started) {
      started = false
      onDone?.()
    }
  }

  function stopWithoutDone() {
    if (finished) return
    finished = true
    clear()
    revealing.value = false
    revealAll()
    started = false
  }

  function beginSweep() {
    const list = units()
    const counter = { index: 0 }
    // Every unit shares one word counter, so the delay keeps advancing across
    // sections and the whole card enters in a single top-to-bottom sweep.
    for (const node of list) revealUnit(node, counter)
    cursor = counter.index
    sweepDuration = cursor * REVEAL_WORD_DELAY_MS + REVEAL_WORD_ANIM_MS
    sweepStart = typeof performance !== 'undefined' ? performance.now() : Date.now()
    const advance = () => {
      if (!revealing.value || finished) return
      const now = typeof performance !== 'undefined' ? performance.now() : Date.now()
      const raw = sweepDuration > 0 ? (now - sweepStart) / sweepDuration : 1
      emitProgress(raw)
      if (typeof requestAnimationFrame === 'function') {
        frame = requestAnimationFrame(advance)
      }
    }
    const ticker = () => {
      if (!revealing.value || finished) return
      onTick?.()
      timer = setTimeout(ticker, stepMs)
    }
    advance()
    ticker()
    finishTimer = setTimeout(settle, Math.max(stepMs, sweepDuration))
  }

  function watchMutations() {
    const el = root.value
    if (!el || typeof MutationObserver === 'undefined') return
    observer = new MutationObserver(() => {
      if (finished || !revealing.value) return
      revealSkipped()
      const fresh = units().filter((node) => node.dataset.revealItem === undefined)
      const atomics = [
        ...(root.value?.querySelectorAll<HTMLElement>('.reveal-atomic:not([data-reveal-placed="true"])') ?? []),
      ]
      for (const atomic of atomics) revealAtomic(atomic)
      if (fresh.length === 0) return
      const counter = { index: cursor }
      for (const node of fresh) revealUnit(node, counter)
      cursor = counter.index
      sweepDuration = cursor * REVEAL_WORD_DELAY_MS + REVEAL_WORD_ANIM_MS
    })
    observer.observe(el, { childList: true, subtree: true })
  }

  async function start() {
    const token = ++generation
    clear()
    finished = false
    started = false
    cursor = 0
    await nextTick()
    if (token !== generation || !active.value) return
    started = true
    emitProgress(0)
    revealing.value = true
    beginSweep()
    watchMutations()
  }

  watch(
    active,
    (on) => {
      if (on) {
        void start()
      } else {
        generation += 1
        release()
      }
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    generation += 1
    const wasStarted = started
    stopWithoutDone()
    if (wasStarted) onDone?.()
  })

  return { revealing, progress, start, finish: settle, stop: release }
}
