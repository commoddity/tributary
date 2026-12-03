<script setup lang="ts">
import { computed } from 'vue'

import type { ChatRuntime } from '@/lib/api'

const props = defineProps<{
  runtime: ChatRuntime | null
  loadError: string
}>()

const show = computed(() => {
  const chat = props.runtime
  return chat != null && chat.mode !== 'live'
})

const title = computed(() => {
  const chat = props.runtime
  if (chat === null) {
    return ''
  }
  if (chat.mode === 'fake') {
    return 'Offline demo chat — answers are scripted, not from DeepSeek'
  }
  if (chat.mode === 'unconfigured') {
    return 'Live chat is not configured on the API'
  }
  return 'Chat is not ready'
})

const detail = computed(() => {
  const chat = props.runtime
  if (chat === null) {
    return ''
  }
  if (chat.mode === 'fake') {
    return 'Copy tributary.local.yaml.example to tributary.local.yaml and set TRIBUTARY_MODELS__DEEPSEEK_API_KEY in .env.local, then run make dev-up again.'
  }
  if (chat.mode === 'unconfigured' && chat.missing_api_keys?.length) {
    return `Set TRIBUTARY_MODELS__${chat.missing_api_keys[0].toUpperCase()}_API_KEY in .env.local and restart make dev-up.`
  }
  return 'Check the API model chain in your dev config.'
})
</script>

<template>
  <div v-if="loadError" role="alert"
    class="border-b border-destructive/40 bg-destructive/10 px-4 py-2 text-sm text-destructive">
    {{ loadError }}
  </div>
  <div v-else-if="show" role="alert"
    class="border-b border-amber-500/50 bg-amber-500/15 px-4 py-2 text-sm text-amber-950 dark:text-amber-100">
    <p class="font-semibold">
      {{ title }}
    </p>
    <p class="mt-1">
      {{ detail }}
    </p>
  </div>
</template>