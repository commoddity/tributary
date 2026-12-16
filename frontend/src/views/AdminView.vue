<script setup lang="ts">
import { onMounted, ref } from 'vue'

import type { AdminSettings, AdminSpend, AdminUser, InviteResult, ProviderKeyMeta } from '@/lib/admin'

// Props carry every call, so the view tests without a network or a token.
const props = defineProps<{
  loadUsers: () => Promise<AdminUser[]>
  loadSpend: () => Promise<AdminSpend>
  loadSettings: () => Promise<AdminSettings>
  invite: (email: string, role: string, key?: string, label?: string) => Promise<InviteResult>
  setRole?: (id: string, role: string) => Promise<void>
  setLimits?: (id: string, limits: { daily_quick?: number; daily_research?: number }) => Promise<void>
  setKey?: (id: string, key: string, label: string) => Promise<ProviderKeyMeta>
  saveSettings: (settings: AdminSettings) => Promise<void>
}>()

const loading = ref(true)
const error = ref('')
const users = ref<AdminUser[]>([])
const spend = ref<AdminSpend | null>(null)
const settings = ref<AdminSettings | null>(null)

const inviteEmail = ref('')
const inviteRole = ref('reader')
const inviteKey = ref('')
const inviteLabel = ref('')
const inviteError = ref('')
const inviteTicket = ref('')

const capInput = ref('')
const keyInputs = ref<Record<string, string>>({})
const keyLabels = ref<Record<string, string>>({})
const limitInputs = ref<Record<string, string>>({})
const roleBusy = ref<Record<string, boolean>>({})
const limitBusy = ref<Record<string, boolean>>({})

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
    for (const row of u) {
      limitInputs.value[row.id] = String(row.daily_quick_limit)
    }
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
  const key = inviteKey.value.trim()
  const label = inviteLabel.value.trim()
  try {
    const result = key
      ? await props.invite(inviteEmail.value.trim(), inviteRole.value, key, label || undefined)
      : await props.invite(inviteEmail.value.trim(), inviteRole.value)
    inviteTicket.value = result.ticket
    inviteEmail.value = ''
    inviteKey.value = ''
    inviteLabel.value = ''
    await load()
  } catch {
    inviteError.value = 'Could not invite that address.'
  }
}

async function submitKey(id: string) {
  if (!props.setKey) {
    return
  }
  const key = (keyInputs.value[id] ?? '').trim()
  if (!key) {
    return
  }
  try {
    await props.setKey(id, key, (keyLabels.value[id] ?? '').trim())
    keyInputs.value[id] = ''
    keyLabels.value[id] = ''
    await load()
  } catch {
    error.value = 'Could not save that key.'
  }
}


async function changeRole(id: string, role: string) {
  if (!props.setRole) {
    return
  }
  roleBusy.value[id] = true
  try {
    await props.setRole(id, role)
    await load()
  } catch {
    error.value = 'Could not change that role.'
  } finally {
    roleBusy.value[id] = false
  }
}

async function submitLimits(id: string) {
  if (!props.setLimits) {
    return
  }
  const raw = String(limitInputs.value[id] ?? '').trim()
  const value = raw === '' ? 0 : Number(raw)
  if (!Number.isFinite(value) || value < 0) {
    return
  }
  limitBusy.value[id] = true
  try {
    await props.setLimits(id, { daily_quick: value })
    await load()
  } catch {
    error.value = 'Could not save that limit.'
  } finally {
    limitBusy.value[id] = false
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
          <label class="flex flex-col gap-1 text-xs">
            DeepSeek key <span class="text-muted-foreground">(optional)</span>
            <input
              v-model="inviteKey"
              data-testid="invite-key"
              type="password"
              autocomplete="off"
              class="border-input h-8 rounded-md border bg-transparent px-2 text-sm"
            >
          </label>
          <label class="flex flex-col gap-1 text-xs">
            Key label
            <input
              v-model="inviteLabel"
              data-testid="invite-label"
              type="text"
              autocomplete="off"
              class="border-input h-8 rounded-md border bg-transparent px-2 text-sm"
            >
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
              <th>Month spend</th>
              <th>Daily limit</th>
              <th>Key</th>
              <th>Replace key</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in users" :key="u.id" class="border-t">
              <td class="py-1">{{ u.email }}</td>
              <td>
                <select
                  v-if="setRole"
                  :data-testid="`user-role-${u.id}`"
                  :value="u.role"
                  :disabled="roleBusy[u.id]"
                  class="border-input h-7 rounded-md border bg-transparent px-2 text-xs"
                  @change="changeRole(u.id, ($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="r in roles" :key="r" :value="r">{{ r }}</option>
                </select>
                <template v-else>{{ u.role || '—' }}</template>
              </td>
              <td>{{ u.daily_quick_used }}</td>
              <td>${{ u.spend_usd.toFixed(2) }}</td>
              <td>
                <form
                  v-if="setLimits"
                  class="flex flex-wrap items-center gap-1"
                  @submit.prevent="submitLimits(u.id)"
                >
                  <input
                    v-model="limitInputs[u.id]"
                    :data-testid="`user-limit-${u.id}`"
                    type="number"
                    min="0"
                    step="1"
                    class="border-input h-7 w-16 rounded-md border bg-transparent px-2 text-xs"
                  >
                  <button
                    type="submit"
                    :data-testid="`user-limit-submit-${u.id}`"
                    :disabled="limitBusy[u.id]"
                    class="border-input hover:bg-accent h-7 rounded-md border px-2 text-xs"
                  >
                    Save
                  </button>
                  <span v-if="u.limit_is_override" class="text-muted-foreground">(custom)</span>
                </form>
                <template v-else>
                  {{ u.daily_quick_limit }}
                  <span v-if="u.limit_is_override" class="text-muted-foreground">(custom)</span>
                </template>
              </td>
              <td>
                <template v-if="u.key">
                  {{ u.key.label ? `${u.key.label} ` : '' }}••••{{ u.key.last4 }}
                </template>
                <template v-else>—</template>
              </td>
              <td>
                <form
                  v-if="setKey"
                  class="flex flex-wrap items-center gap-1"
                  @submit.prevent="submitKey(u.id)"
                >
                  <input
                    v-model="keyInputs[u.id]"
                    :data-testid="`user-key-input-${u.id}`"
                    type="password"
                    autocomplete="off"
                    placeholder="sk-..."
                    class="border-input h-7 w-28 rounded-md border bg-transparent px-2 text-xs"
                  >
                  <input
                    v-model="keyLabels[u.id]"
                    :data-testid="`user-key-label-${u.id}`"
                    type="text"
                    placeholder="label"
                    class="border-input h-7 w-20 rounded-md border bg-transparent px-2 text-xs"
                  >
                  <button
                    type="submit"
                    :data-testid="`user-key-submit-${u.id}`"
                    class="border-input hover:bg-accent h-7 rounded-md border px-2 text-xs"
                  >
                    Save
                  </button>
                </form>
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
