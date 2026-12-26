<script setup lang="ts">
defineProps<{
  title: string
  /** A direction to the reader, shown in italics under the heading. */
  note?: string
  /** Large marks the heading that opens a whole answer, rather than one section of it. */
  large?: boolean
}>()
</script>

<template>
  <div class="border-t-2 border-foreground/25 pt-4">
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0 flex-1">
        <h3
          class="font-display tracking-[0.14em] uppercase"
          :class="large ? 'text-2xl' : 'text-xs'"
        >{{ title }}</h3>
        <p v-if="note" class="text-muted-foreground mt-1 text-xs italic">{{ note }}</p>
      </div>
      <slot name="action" />
    </div>
    <slot />
  </div>
</template>
