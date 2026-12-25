<script setup lang="ts">
defineProps<{
  title: string
  /** A direction to the reader, shown in italics under the heading. */
  note?: string
}>()
</script>

<template>
  <div class="border-t-2 border-foreground/25 pt-4">
    <h3 class="font-display text-xs tracking-[0.14em] uppercase">{{ title }}</h3>
    <p v-if="note" class="text-muted-foreground mt-1 text-xs italic">{{ note }}</p>
    <slot />
  </div>
</template>
