<script setup lang="ts">
import { branding, site } from '@/lib/branding'
</script>

<template>
  <main class="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-5 px-6 py-16" role="status">
    <img :src="branding.full" :alt="site.name" class="h-10 w-auto self-start brightness-0 dark:invert" />
    <h1 class="font-display text-lg tracking-[0.08em]">Desktop only, for now</h1>
    <p class="text-muted-foreground text-sm leading-relaxed">
      This app is not yet designed for mobile devices, though mobile-supported layouts are coming soon. Open it on a
      desktop browser to search the corpus and read cited answers.
    </p>
  </main>
</template>
