<script setup lang="ts">
const props = defineProps<{
  subject: string
  onSignOut: () => void | Promise<void>
}>()
</script>

<template>
  <div class="flex items-center justify-between gap-3 px-1 py-2">
    <span class="text-muted-foreground min-w-0 flex-1 truncate text-xs" :title="props.subject">
      {{ props.subject }}
    </span>
    <button
      type="button"
      class="border-input focus-visible:ring-ring/50 hover:bg-accent shrink-0 rounded-md border px-2 py-1 text-xs font-medium whitespace-nowrap focus-visible:ring-3"
      @click="props.onSignOut()"
    >
      Sign out
    </button>
  </div>
</template>
