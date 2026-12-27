<script setup lang="ts">
import { MenuIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'

defineProps<{
  /** openAccount is what the button does: the account modal, never a menu. */
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'open-account'): void
}>()
</script>

<template>
  <Button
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
</template>
