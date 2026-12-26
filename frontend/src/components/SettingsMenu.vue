<script setup lang="ts">
import { MenuIcon, UserRoundIcon } from '@lucide/vue'

import SessionMenu from '@/components/SessionMenu.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

const props = defineProps<{
  subject?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
}>()

const admin = () => (props.permissions ?? []).includes('admin:manage')

const emit = defineEmits<{
  (e: 'open-admin'): void
  (e: 'open-account'): void
}>()
</script>

<template>
  <DropdownMenu :modal="false">
    <DropdownMenuTrigger as-child>
      <Button type="button" variant="ghost" size="icon" aria-label="Settings" title="Settings" data-testid="settings-menu-trigger">
        <MenuIcon />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-72" @keydown.stop>
      <DropdownMenuLabel>Settings</DropdownMenuLabel>
      <DropdownMenuSeparator />
      <DropdownMenuItem data-testid="settings-account" @select.prevent="emit('open-account')">
        <UserRoundIcon aria-hidden="true" />
        Account and usage
      </DropdownMenuItem>
      <DropdownMenuSeparator />
      <SessionMenu v-if="props.subject" :subject="props.subject" :on-sign-out="props.onSignOut ?? (() => {})" />
      <p v-else class="text-muted-foreground px-1.5 py-1 text-xs">Not signed in.</p>
      <template v-if="admin()">
        <DropdownMenuSeparator />
        <DropdownMenuItem data-testid="settings-admin" @select.prevent="emit('open-admin')">
          Admin view
        </DropdownMenuItem>
      </template>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
