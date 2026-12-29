<script setup lang="ts">
import { FlaskConicalIcon, MenuIcon, ShieldCheckIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'

withDefaults(defineProps<{
  /** openAccount is what the button does: the account modal, never a menu. */
  disabled?: boolean
  /** variant colours the button for the strongest mode the reader can open. */
  variant?: 'plain' | 'admin' | 'beta'
}>(), {
  variant: 'plain',
})

const emit = defineEmits<{
  (e: 'open-account'): void
}>()
</script>

<template>
  <Button
    v-if="variant === 'plain'"
    type="button"
    variant="ghost"
    size="icon"
    aria-label="Settings"
    title="Settings"
    :disabled="disabled"
    data-testid="settings-menu-trigger"
    @click="emit('open-account')"
  >
    <MenuIcon />
  </Button>
  <button
    v-else
    type="button"
    :disabled="disabled"
    :aria-label="variant === 'admin' ? 'Admin settings' : 'Beta tester settings'"
    :title="variant === 'admin' ? 'Admin settings' : 'Beta tester settings'"
    data-testid="settings-menu-trigger"
    class="inline-flex size-8 items-center justify-center rounded-full border disabled:opacity-50"
    :class="variant === 'admin'
      ? 'border-blue-500/70 bg-blue-500/10 text-blue-600 hover:bg-blue-500/15 dark:text-blue-300'
      : 'border-amber-500/70 bg-amber-500/10 text-amber-700 hover:bg-amber-500/15 dark:text-amber-300'"
    @click="emit('open-account')"
  >
    <ShieldCheckIcon v-if="variant === 'admin'" aria-hidden="true" class="size-4" />
    <FlaskConicalIcon v-else aria-hidden="true" class="size-4" />
  </button>
</template>
