<script setup lang="ts">
import { branding } from '@/lib/branding'

const props = defineProps<{
  onSignIn: () => void | Promise<void>
  busy?: boolean
}>()
</script>

<template>
  <main class="mx-auto flex max-w-md flex-col gap-4 px-4 py-16">
    <h1>
      <img :src="branding.full" alt="Tributary" class="h-12 w-auto" :class="{ 'dark:invert': branding.bundled }" />
    </h1>
    <p class="text-muted-foreground text-sm leading-relaxed">
      Sign in to search the corpus and ask questions with cited answers.
    </p>
    <button
      type="button"
      class="border-input focus-visible:ring-ring/50 hover:bg-accent h-9 rounded-lg border px-4 text-sm font-medium focus-visible:ring-3 disabled:opacity-50"
      :disabled="props.busy"
      @click="props.onSignIn()"
    >
      {{ props.busy ? 'Signing in…' : 'Sign in' }}
    </button>
  </main>
</template>
