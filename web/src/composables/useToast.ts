import { ref } from 'vue'

/**
 * One notification at a time, shared by every view.
 *
 * The state is module-level rather than provided, because a toast outlives the
 * view that raised it: the point of moving to a toast was that a failure on a page
 * the reader is about to leave should still be visible after they arrive at the
 * next one.
 */

/**
 * ToastNotice is what a caller hands to show.
 *
 * The split is deliberate. A reader needs to know what to do next — "the model
 * stopped responding, try again" — and does not need the engine's wording. An
 * operator diagnosing a repeated failure does. So `message` is always shown and
 * `detail` is behind a disclosure, rather than choosing between hiding the cause
 * from the operator and putting it in front of everyone.
 */
export type ToastNotice = {
  /** The sentence a reader acts on. Capitalised, ends with a full stop. */
  message: string
  /** The raw cause, already redacted. Shown only if the reader opens it. */
  detail?: string
}

const notice = ref<ToastNotice | null>(null)
const expanded = ref(false)
let timer: number | undefined

/**
 * show replaces whatever is showing.
 *
 * One at a time on purpose: two stacked toasts in a research thread would cover the
 * transcript, and the second is almost always a consequence of the first.
 */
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
