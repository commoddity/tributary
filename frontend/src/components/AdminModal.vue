<script setup lang="ts">
import { computed, ref } from 'vue'

import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import DebugExportButton from '@/components/DebugExportButton.vue'
import AdminView from '@/views/AdminView.vue'
import type { UsageMe } from '@/lib/usage'
import {
  clearBrandingLogo,
  inviteUser,
  loadBrandingPreviews,
  loadInstanceBalance,
  loadPricing,
  loadSettings,
  loadUserPricing,
  loadSpend,
  loadUsers,
  refreshUserBalance,
  saveBrandingLogo,
  saveSettings,
  setUserKey,
  setUserLimits,
  setUserRole,
} from '@/lib/admin'
import { getRuntime } from '@/lib/api'

const props = withDefaults(defineProps<{
  open: boolean
  conversationId?: string
  subject?: string
  email?: string
  signedInAt?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
  loadUsage?: () => Promise<UsageMe>
}>(), {
  conversationId: '',
  subject: '',
  email: undefined,
  signedInAt: undefined,
  permissions: () => [],
  onSignOut: undefined,
  loadUsage: undefined,
})

const emit = defineEmits<{ (e: 'update:open', value: boolean): void }>()

// The DEBUG export is an operator tool, so it shows only in the admin mode.
const adminMode = ref(false)
const canAdmin = computed(() => (props.permissions ?? []).includes('admin:manage'))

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
        <DialogTitle>Settings and admin</DialogTitle>
        <DialogDescription>Your account and usage, and the instance's users, limits, spend and branding.</DialogDescription>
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
        :refresh-balance="refreshUserBalance"
        :load-instance-balance="loadInstanceBalance"
        :load-pricing="loadPricing"
        :load-user-pricing="loadUserPricing"
        :subject="subject"
        :email="email"
        :signed-in-at="signedInAt"
        :permissions="permissions"
        :on-sign-out="onSignOut"
        :load-usage="loadUsage"
        @update:mode="adminMode = $event === 'admin'"
      />
      <div v-if="adminMode && canAdmin" class="flex justify-end border-t px-4 py-3" data-testid="admin-debug">
        <DebugExportButton :conversation-id="conversationId" />
      </div>
    </DialogContent>
  </Dialog>
</template>
