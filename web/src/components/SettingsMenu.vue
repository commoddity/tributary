<script setup lang="ts">
import { MenuIcon } from '@lucide/vue'

import SessionMenu from '@/components/SessionMenu.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

const props = defineProps<{
  subject?: string
  onSignOut?: () => void | Promise<void>
}>()
</script>

<template>
  <DropdownMenu :modal="false">
    <DropdownMenuTrigger as-child>
      <Button type="button" variant="ghost" size="icon" aria-label="Settings" title="Settings">
        <MenuIcon />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-72" @keydown.stop>
      <DropdownMenuLabel>Settings</DropdownMenuLabel>
      <DropdownMenuSeparator />
      <SessionMenu v-if="props.subject" :subject="props.subject" :on-sign-out="props.onSignOut ?? (() => {})" />
      <p v-else class="text-muted-foreground px-1.5 py-1 text-xs">Not signed in.</p>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
