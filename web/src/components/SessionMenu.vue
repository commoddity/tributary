<script setup lang="ts">
const props = defineProps<{
  subject: string
  onSignOut: () => void | Promise<void>
}>()
</script>

<template>
  <div class="flex items-center gap-2 px-1.5 py-1">
    <span class="truncate text-xs" :title="props.subject">{{ props.subject }}</span>
    <button
      type="button"
      class="border-input focus-visible:ring-ring/50 hover:bg-accent h-7 rounded-md border px-2 text-xs font-medium focus-visible:ring-3"
      @click="props.onSignOut()"
    >
      Sign out
    </button>
  </div>
</template>
