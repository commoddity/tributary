<script setup lang="ts">
import { onMounted, ref } from 'vue'

const props = defineProps<{
  href: string
  completeSignIn: (href: string) => Promise<void>
  onDone?: () => void
}>()

const failed = ref(false)

onMounted(async () => {
  try {
    await props.completeSignIn(props.href)
    props.onDone?.()
  } catch {
    // Never surface the raw error: it can carry a state or code value.
    failed.value = true
  }
})
</script>

<template>
  <main class="mx-auto flex max-w-md flex-col gap-3 px-4 py-16" role="status" aria-live="polite">
    <p v-if="failed" class="text-sm">
      Could not sign you in.
      <router-link to="/" class="underline">Try again</router-link>
    </p>
    <p v-else class="text-muted-foreground text-sm">Signing you in…</p>
  </main>
</template>
