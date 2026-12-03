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

// The chain is configurable, so name the provider the API actually reports.
// Any provider may be configured (or a scripted local one), so no name is
// assumed here.
const providerLabel = computed(() => {
  const chat = props.runtime
  if (chat?.provider) {
    return chat.model ? `${chat.provider} ${chat.model}` : chat.provider
  }
  return 'the configured model provider'
})

const title = computed(() => {
  const chat = props.runtime
  if (chat === null) {
    return ''
  }
  if (chat.mode === 'fake') {
    return 'Offline demo chat — answers are scripted, not generated'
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
  // State the fact and point at the page that explains the operator's options,
  // rather than hardcoding one config file, one provider, or one command.
  if (chat.mode === 'fake') {
    return `This deployment runs a scripted model (${providerLabel.value}). Retrieval and citations are real; only generation is simulated. See the local auth and configuration pages for wiring a live provider.`
  }
  if (chat.mode === 'unconfigured' && chat.missing_api_keys?.length) {
    const vars = chat.missing_api_keys.map((p) => `TRIBUTARY_MODELS__${p.toUpperCase()}_API_KEY`)
    return `Set ${vars.join(' and ')} for the API, then restart it.`
  }
  return 'Check the model chain in the API configuration.'
})
</script>

<template>
  <div v-if="loadError" role="alert"
    class="border-destructive/40 bg-destructive/10 text-destructive border-b px-4 py-2 text-sm">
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
