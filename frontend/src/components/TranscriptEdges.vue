<script setup lang="ts">
import { nextTick, onBeforeUnmount, watch } from 'vue'
import { useStickToBottomContext } from 'vue-stick-to-bottom'

const emit = defineEmits<{
  edge: [edge: { atTop: boolean; atBottom: boolean }]
}>()

const { scrollRef, contentRef, stopScroll } = useStickToBottomContext()

/** theHeadScrollTop is where the scroller must sit for the element marked
 * `data-turn-head` to meet its top edge, clamped by the scroller's own range. */
function theHeadScrollTop(head: HTMLElement): number {
  const scroller = scrollRef.value
  if (!scroller) return 0
  const offset = head.getBoundingClientRect().top - scroller.getBoundingClientRect().top
  return Math.max(0, offset + scroller.scrollTop)
}

/** revealTurn puts the marked turn's first line at the top. `stopScroll` first, because the
 * engine keeps chasing the bottom on every resize and would undo this on the next tick. */
async function revealTurn() {
  stopScroll()
  await nextTick()
  const scroller = scrollRef.value
  if (!scroller) return
  const head = scroller.querySelector('[data-turn-head]') as HTMLElement | null
  scroller.scrollTop = head === null ? 0 : theHeadScrollTop(head)
}

defineExpose({ revealTurn })

let removeScroll: (() => void) | undefined
let resize: ResizeObserver | undefined

function read() {
  const el = scrollRef.value
  if (!el) return
  const atTop = el.scrollTop <= 2
  const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight <= 2
  emit('edge', { atTop, atBottom })
}

function attach() {
  removeScroll?.()
  resize?.disconnect()
  const el = scrollRef.value
  const content = contentRef.value
  if (!el) return
  const onScroll = () => read()
  el.addEventListener('scroll', onScroll, { passive: true })
  removeScroll = () => el.removeEventListener('scroll', onScroll)
  if (content) {
    resize = new ResizeObserver(() => read())
    resize.observe(content)
  }
  read()
}

watch([scrollRef, contentRef], attach, { immediate: true })

onBeforeUnmount(() => {
  removeScroll?.()
  resize?.disconnect()
})
</script>

<template>
  <span class="hidden" />
</template>
