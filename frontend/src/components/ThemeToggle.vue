<script setup lang="ts">
import { computed, ref } from 'vue'
import { MoonIcon, SunIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'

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
    size="sm"
    class="gap-1.5"
    :aria-label="label"
    :title="label"
    data-testid="theme-toggle"
    @click="toggle"
  >
    <SunIcon v-if="dark" aria-hidden="true" class="size-4" />
    <MoonIcon v-else aria-hidden="true" class="size-4" />
    {{ dark ? 'Dark mode' : 'Light mode' }}
  </Button>
</template>
