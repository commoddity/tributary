<script setup lang="ts">
import { useRouter } from 'vue-router'

import CallbackPage from '@/components/CallbackView.vue'
import { session } from '@/lib/session'

const router = useRouter()
const href = window.location.href

async function complete(target: string) {
  const auth = await session()
  if (!auth) {
    throw new Error('sign-in is not configured')
  }
  await auth.completeSignIn(target)
}

function done() {
  void router.replace('/')
}
</script>

<template>
  <CallbackPage :href="href" :complete-sign-in="complete" :on-done="done" />
</template>
