<script setup lang="ts">
import { ref } from 'vue'

import { getToken, setToken } from '@/lib/api'

const token = ref(getToken())

function onInput(event: Event) {
  const value = (event.target as HTMLInputElement).value
  setToken(value)
  token.value = value
}
</script>

<template>
  <div class="flex flex-col gap-1 px-1.5 py-1">
    <label for="access-token" class="text-muted-foreground text-xs font-medium">Access token</label>
    <input
      id="access-token"
      aria-label="Access token"
      class="border-input focus-visible:border-ring focus-visible:ring-ring/50 h-8 w-full min-w-0 rounded-lg border bg-transparent px-2.5 py-1 text-sm outline-none focus-visible:ring-3"
      :value="token"
      autocomplete="off"
      spellcheck="false"
      @input="onInput"
    >
    <p class="text-muted-foreground text-[0.7rem] leading-snug">Paste an access token with chat:use. Empty clears it.</p>
  </div>
</template>
