<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import AdminView from '@/views/AdminView.vue'
import { session } from '@/lib/session'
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

const router = useRouter()
withDefaults(
  defineProps<{
    subject?: string
    permissions?: string[]
    onSignOut?: () => void | Promise<void>
    debugExportOn?: boolean
  }>(),
  {
    subject: undefined,
    permissions: () => [],
    onSignOut: undefined,
    debugExportOn: false,
  },
)
// Rendering only: the API answers 403 for a non-admin regardless.
const allowed = ref<boolean | null>(null)

onMounted(async () => {
  const auth = await session()
  allowed.value = auth?.hasPermission('admin:manage') ?? false
})

function done() {
  void router.push('/')
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
  <p v-if="allowed === null" class="text-muted-foreground mx-auto max-w-4xl px-4 py-8 text-sm" role="status">
    Loading…
  </p>
  <p v-else-if="!allowed" class="mx-auto max-w-4xl px-4 py-8 text-sm" role="alert">
    You do not have permission to manage this instance.
  </p>
  <!-- The wiring lives here so AdminView stays prop-driven and testable. -->
  <AdminView
    v-else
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
  />
  <button type="button" class="text-muted-foreground mx-auto block px-4 pb-8 text-xs underline" @click="done">
    Back to chat
  </button>
  </div>
</template>
