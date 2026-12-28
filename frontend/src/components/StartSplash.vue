<script setup lang="ts">
import { ref } from 'vue'

import bundledFull from '@/assets/brand-full.svg'
import { site } from '@/lib/branding'

const instanceLogo = '/v1/branding/logo?variant=full'

withDefaults(defineProps<{ stage?: string }>(), {
  stage: 'Loading',
})

const logoSrc = ref(instanceLogo)

function onLogoError() {
  if (logoSrc.value !== bundledFull) {
    logoSrc.value = bundledFull
  }
}
</script>

<template>
  <main class="flex min-h-dvh flex-col items-center justify-center gap-7" role="status" aria-live="polite">
    <img
      :src="logoSrc"
      :alt="site.name"
      class="h-11 w-auto opacity-90 brightness-0 dark:invert"
      @error="onLogoError"
    />
    <span class="bg-foreground/20 relative h-1 w-44 overflow-hidden rounded-full">
      <span class="start-splash-bar bg-foreground/80 absolute inset-y-0 w-1/3 rounded-full" />
    </span>
    <p class="start-splash-stage text-sm tracking-wide">{{ stage }}</p>
  </main>
</template>
