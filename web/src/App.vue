<script setup lang="ts">
import { onMounted, ref } from 'vue'

import ChatRuntimeBanner from '@/components/ChatRuntimeBanner.vue'
import SettingsMenu from '@/components/SettingsMenu.vue'
import { getRuntime, type ChatRuntime } from '@/lib/api'

const chatRuntime = ref<ChatRuntime | null>(null)
const runtimeError = ref('')

onMounted(() => {
  void (async () => {
    try {
      const body = await getRuntime()
      chatRuntime.value = body.chat ?? null
      runtimeError.value = ''
    } catch {
      runtimeError.value = 'Could not load API chat mode.'
    }
  })()
})
</script>

<template>
  <div class="flex h-dvh flex-col">
    <header class="flex items-center justify-between gap-3 border-b px-3 py-2">
      <router-link to="/" class="font-display text-lg leading-none tracking-[0.18em]">Tributary</router-link>
      <SettingsMenu />
    </header>
    <ChatRuntimeBanner :runtime="chatRuntime" :load-error="runtimeError" />
    <router-view class="min-h-0 flex-1" />
  </div>
</template>
