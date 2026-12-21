<script setup lang="ts">
import { ref } from 'vue'
import { BarChart3Icon, MenuIcon } from '@lucide/vue'

import CorpusStatsModal from '@/components/CorpusStatsModal.vue'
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

const emit = defineEmits<{ (e: 'open-admin'): void }>()

const statsOpen = ref(false)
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
      <DropdownMenuSeparator />
      <DropdownMenuItem v-if="admin()" data-testid="settings-admin" @select.prevent="emit('open-admin')">
        Admin
      </DropdownMenuItem>
      <DropdownMenuItem data-testid="settings-corpus-stats" @select.prevent="statsOpen = true">
        <BarChart3Icon aria-hidden="true" />
        Corpus stats
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
  <CorpusStatsModal :open="statsOpen" @update:open="statsOpen = $event" />
</template>
