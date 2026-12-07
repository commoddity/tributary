<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'
import { useStickToBottomContext } from 'vue-stick-to-bottom'

/**
 * Reports whether the transcript is parked at either end.
 *
 * A fade is only a cue that more text is off-screen. At the top or the bottom
 * that cue would hide the text the reader just arrived at.
 */
const emit = defineEmits<{
  edge: [edge: { atTop: boolean; atBottom: boolean }]
}>()

const { scrollRef, contentRef } = useStickToBottomContext()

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
