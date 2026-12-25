<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    panelClass?: string
  }>(),
  {
    panelClass: '',
  },
)
</script>

<template>
  <article
    class="research-terminal-panel border-border bg-card/60 relative flex flex-col overflow-hidden rounded-lg border font-mono text-xs text-foreground"
    :class="props.panelClass"
  >
    <slot />
  </article>
</template>

<style scoped>
.research-terminal-panel {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', monospace;
}
</style>
