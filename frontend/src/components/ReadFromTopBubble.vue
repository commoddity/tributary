<script setup lang="ts">
import { ArrowUpIcon } from '@lucide/vue'

defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  read: []
}>()
</script>

<template>
  <button
    v-if="visible"
    type="button"
    class="border-border bg-background/95 text-foreground hover:bg-muted shadow-sm fixed bottom-28 left-1/2 z-30 flex -translate-x-1/2 items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs backdrop-blur-sm transition-opacity motion-reduce:transition-none"
    data-testid="read-from-top-bubble"
    @click="emit('read')"
  >
    <ArrowUpIcon aria-hidden="true" class="size-3.5" />
    Read from top
  </button>
</template>