<script setup lang="ts">
import { computed, ref } from 'vue'
import { MoonIcon, SunIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'

/**
 * The theme switch in the header.
 *
 * Dark mode is a class on <html> rather than the OS query, because the reader decides
 * here. The icon names the theme it switches TO: one showing the current theme reads as
 * a status, and its click as unexplained.
 */
/**
 * Read at setup, not in `onMounted`.
 *
 * `public/theme.js` has already put the class on <html> before the app mounts, so the
 * answer is available on the first render. Assigning it in `onMounted` would queue a
 * second render, and the first paint of the switch would then show the wrong icon.
 */
const dark = ref(typeof document !== 'undefined' && document.documentElement.classList.contains('dark'))

const label = computed(() => (dark.value ? 'Switch to light theme' : 'Switch to dark theme'))

function toggle() {
  dark.value = !dark.value
  document.documentElement.classList.toggle('dark', dark.value)
  document.documentElement.style.colorScheme = dark.value ? 'dark' : 'light'
  try {
    localStorage.setItem('tributary.theme', dark.value ? 'dark' : 'light')
  } catch {
    // Storage can be disabled; the switch still works for this page.
  }
}
</script>

<template>
  <Button
    type="button"
    variant="ghost"
    size="icon"
    :aria-label="label"
    :title="label"
    data-testid="theme-toggle"
    @click="toggle"
  >
    <SunIcon v-if="dark" aria-hidden="true" />
    <MoonIcon v-else aria-hidden="true" />
  </Button>
</template>
