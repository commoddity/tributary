<script setup lang="ts">
import { ExternalLinkIcon } from '@lucide/vue'

const props = withDefaults(
  defineProps<{
    href: string
    label?: string
    testid?: string
  }>(),
  {
    label: 'Open Original',
    testid: undefined,
  },
)
</script>

<template>
  <a
    :href="props.href"
    target="_blank"
    rel="noopener noreferrer"
    :data-testid="props.testid"
    class="inline-flex items-center gap-1 rounded-md border border-blue-300/70 bg-blue-50 px-2 py-0.5 text-xs font-medium text-blue-700 transition-colors hover:bg-blue-100 focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:outline-none dark:border-blue-400/40 dark:bg-blue-500/15 dark:text-blue-300 dark:hover:bg-blue-500/25"
  >
    <ExternalLinkIcon aria-hidden="true" class="size-3" />
    <span>{{ props.label }}</span>
  </a>
</template>
