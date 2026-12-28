<script setup lang="ts">
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import DebugExportButton from '@/components/DebugExportButton.vue'
import AdminView from '@/views/AdminView.vue'
import {
  clearBrandingLogo,
  inviteUser,
  loadBrandingPreviews,
  loadSettings,
  loadSpend,
  loadUsers,
  saveBrandingLogo,
  saveSettings,
  setUserKey,
  setUserLimits,
  setUserRole,
} from '@/lib/admin'
import { getRuntime } from '@/lib/api'

defineProps<{ open: boolean; conversationId?: string }>()
const emit = defineEmits<{ (e: 'update:open', value: boolean): void }>()

async function loadVersion(): Promise<string> {
  const body = await getRuntime()
  return body.version ?? ''
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      class="flex h-[min(88vh,46rem)] w-[min(94vw,68rem)] max-w-none flex-col gap-0 overflow-hidden p-0 sm:max-w-none"
      data-testid="admin-modal"
    >
      <DialogHeader class="sr-only">
        <DialogTitle>Admin settings</DialogTitle>
        <DialogDescription>Manage users, invites, limits, spend and branding.</DialogDescription>
      </DialogHeader>
      <AdminView
        :load-users="loadUsers"
        :load-spend="loadSpend"
        :load-settings="loadSettings"
        :invite="inviteUser"
        :set-role="setUserRole"
        :set-limits="setUserLimits"
        :set-key="setUserKey"
        :save-settings="saveSettings"
        :load-branding="loadBrandingPreviews"
        :save-branding="saveBrandingLogo"
        :clear-branding="clearBrandingLogo"
        :load-version="loadVersion"
      />
      <div class="flex justify-end border-t px-4 py-3" data-testid="admin-debug">
        <DebugExportButton :conversation-id="conversationId ?? ''" />
      </div>
    </DialogContent>
  </Dialog>
</template>
