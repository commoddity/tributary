import { ref } from 'vue'

export type ToastNotice = {
  /** The sentence a reader acts on. Capitalised, ends with a full stop. */
  message: string
  /** The raw cause, already redacted. Shown only if the reader opens it. */
  detail?: string
}

const notice = ref<ToastNotice | null>(null)
const expanded = ref(false)
let timer: number | undefined

function show(next: ToastNotice) {
  notice.value = next
  expanded.value = false
  if (timer !== undefined) {
    window.clearTimeout(timer)
  }
  // Long enough to read a sentence, and it stays until dismissed when it carries a
  // detail, because a reader about to open the detail should not have it vanish.
  if (next.detail === undefined) {
    timer = window.setTimeout(dismiss, 8_000)
  }
}

function dismiss() {
  notice.value = null
  expanded.value = false
  if (timer !== undefined) {
    window.clearTimeout(timer)
  }
  timer = undefined
}

/** useToast is the handle any view calls to raise a failure. */
export function useToast() {
  return { notice, expanded, show, dismiss }
}
