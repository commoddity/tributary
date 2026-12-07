<script setup lang="ts">
import { onMounted, ref } from 'vue'

import type { AdminSettings, AdminSpend, AdminUser, InviteResult } from '@/lib/admin'

// Props carry every call, so the view tests without a network or a token.
const props = defineProps<{
  loadUsers: () => Promise<AdminUser[]>
  loadSpend: () => Promise<AdminSpend>
  loadSettings: () => Promise<AdminSettings>
  invite: (email: string, role: string) => Promise<InviteResult>
  setRole?: (id: string, role: string) => Promise<void>
  setLimits?: (id: string, limits: { daily_quick?: number }) => Promise<void>
  saveSettings: (settings: AdminSettings) => Promise<void>
}>()

const loading = ref(true)
const error = ref('')
const users = ref<AdminUser[]>([])
const spend = ref<AdminSpend | null>(null)
const settings = ref<AdminSettings | null>(null)

const inviteEmail = ref('')
const inviteRole = ref('reader')
const inviteError = ref('')
const inviteTicket = ref('')

const capInput = ref('')

const roles = ['reader', 'researcher', 'admin']

function validEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [u, s, st] = await Promise.all([props.loadUsers(), props.loadSpend(), props.loadSettings()])
    users.value = u
    spend.value = s
    settings.value = st
    capInput.value = String(st.monthly_cap_usd)
  } catch {
    // Never surface a raw error: it can carry a provider message.
    error.value = 'Could not load the admin data.'
  } finally {
    loading.value = false
  }
}

async function submitInvite() {
  inviteError.value = ''
  inviteTicket.value = ''
  if (!validEmail(inviteEmail.value)) {
    inviteError.value = 'Enter a valid email address.'
    return
  }
  try {
    const result = await props.invite(inviteEmail.value.trim(), inviteRole.value)
    inviteTicket.value = result.ticket
    inviteEmail.value = ''
    await load()
  } catch {
    inviteError.value = 'Could not invite that address.'
  }
}

async function submitCap() {
  if (!settings.value) {
    return
  }
  const cap = Number(capInput.value)
  if (!Number.isFinite(cap) || cap < 0) {
    return
  }
  await props.saveSettings({ ...settings.value, monthly_cap_usd: cap })
  await load()
}

onMounted(load)
</script>

<template>
  <main class="mx-auto flex max-w-4xl flex-col gap-6 px-4 py-8">
    <h1 class="font-display text-xl tracking-[0.12em]">Admin</h1>

    <p v-if="loading" data-testid="admin-loading" class="text-muted-foreground text-sm" role="status">
      Loading…
    </p>
    <p v-else-if="error" data-testid="admin-error" class="text-destructive text-sm" role="alert">
      {{ error }}
    </p>

    <template v-else>
      <!-- Invite -->
      <section class="flex flex-col gap-2">
        <h2 class="text-sm font-semibold">Invite a user</h2>
        <form class="flex flex-wrap items-end gap-2" @submit.prevent="submitInvite">
          <label class="flex flex-col gap-1 text-xs">
            Email
            <input
              v-model="inviteEmail"
              data-testid="invite-email"
              type="email"
              autocomplete="off"
              class="border-input h-8 rounded-md border bg-transparent px-2 text-sm"
            >
          </label>
          <label class="flex flex-col gap-1 text-xs">
            Role
            <select v-model="inviteRole" class="border-input h-8 rounded-md border bg-transparent px-2 text-sm">
              <option v-for="r in roles" :key="r" :value="r">{{ r }}</option>
            </select>
          </label>
          <button
            type="submit"
            data-testid="invite-submit"
            class="border-input hover:bg-accent h-8 rounded-md border px-3 text-sm font-medium"
          >
            Send invite
          </button>
        </form>
        <p v-if="inviteError" data-testid="invite-error" class="text-destructive text-xs" role="alert">
          {{ inviteError }}
        </p>
        <p v-if="inviteTicket" data-testid="invite-ticket" class="text-xs">
          Share this one-time link: <code class="break-all">{{ inviteTicket }}</code>
        </p>
      </section>

      <!-- Users -->
      <section class="flex flex-col gap-2">
        <h2 class="text-sm font-semibold">Users</h2>
        <table class="w-full text-left text-xs">
          <thead class="text-muted-foreground">
            <tr>
              <th class="py-1">Email</th>
              <th>Role</th>
              <th>Today</th>
              <th>Daily limit</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in users" :key="u.id" class="border-t">
              <td class="py-1">{{ u.email }}</td>
              <td>{{ u.role || '—' }}</td>
              <td>{{ u.daily_quick_used }}</td>
              <td>
                {{ u.daily_quick_limit }}
                <span v-if="u.limit_is_override" class="text-muted-foreground">(custom)</span>
              </td>
            </tr>
          </tbody>
        </table>
      </section>

      <!-- Spend -->
      <section v-if="spend" class="flex flex-col gap-2">
        <h2 class="text-sm font-semibold">Spend this month</h2>
        <p class="text-xs">
          ${{ spend.spend_usd.toFixed(2) }} of ${{ spend.cap_usd.toFixed(2) }}
          <span class="text-muted-foreground">({{ spend.outstanding_usd.toFixed(2) }} in flight)</span>
        </p>
        <form class="flex items-end gap-2" @submit.prevent="submitCap">
          <label class="flex flex-col gap-1 text-xs">
            Monthly cap (USD)
            <input
              v-model="capInput"
              data-testid="cap-input"
              type="number"
              min="0"
              step="0.01"
              class="border-input h-8 w-32 rounded-md border bg-transparent px-2 text-sm"
            >
          </label>
          <button
            type="submit"
            data-testid="cap-submit"
            class="border-input hover:bg-accent h-8 rounded-md border px-3 text-sm font-medium"
          >
            Save cap
          </button>
        </form>
      </section>
    </template>
  </main>
</template>
