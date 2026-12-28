<script setup lang="ts">
import { branding, brandingSettled, site } from '@/lib/branding'
</script>

<template>
  <main class="flex min-h-dvh flex-col items-center justify-center gap-7" role="status" aria-live="polite">
    <img
      v-if="brandingSettled"
      :src="branding.full"
      :alt="site.name"
      class="h-11 w-auto opacity-90 brightness-0 dark:invert"
    />
    <span class="bg-foreground/20 relative h-1 w-44 overflow-hidden rounded-full">
      <span class="start-splash-bar bg-foreground/80 absolute inset-y-0 w-1/3 rounded-full" />
    </span>
    <span class="sr-only">Loading {{ site.name }}</span>
  </main>
</template>
