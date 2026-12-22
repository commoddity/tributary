<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'

const props = defineProps<{
  detail: string
  flavour: string
  raw?: string
  typing?: boolean
  height: number
}>()

const scroller = ref<HTMLElement | null>(null)

function scrollToBottom() {
  const el = scroller.value
  if (!el) return
  el.scrollTop = el.scrollHeight
}

watch(
  () => [props.detail, props.flavour] as const,
  () => {
    void nextTick(scrollToBottom)
  },
)
</script>

<template>
  <div
    ref="scroller"
    role="status"
    aria-live="polite"
    data-testid="research-terminal"
    class="min-w-0 w-full flex-none overflow-y-auto px-3 py-2 font-mono text-xs leading-relaxed"
    :style="{ height: `${height}px` }"
  >
    <div class="flex items-start gap-2">
      <span aria-hidden="true" class="text-muted-foreground shrink-0 select-none">&gt;</span>
      <span
        data-testid="research-status-current"
        class="text-foreground min-w-0 whitespace-pre-wrap break-words"
        :title="raw !== '' && raw !== undefined ? raw : detail"
      >{{ detail }}<span
        v-if="typing"
        aria-hidden="true"
        class="bg-foreground ml-0.5 inline-block h-3.5 w-2 animate-pulse align-middle"
      /></span>
    </div>
    <div
      data-testid="research-status-flavour"
      class="text-muted-foreground/80 min-h-4 pl-4 italic whitespace-pre-wrap break-words"
    >{{ flavour }}</div>
  </div>
</template>
