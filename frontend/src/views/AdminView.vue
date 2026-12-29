<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'

import { ShieldCheckIcon } from '@lucide/vue'

import CorpusStatsPanel from '@/components/CorpusStatsPanel.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { accountRoleLabel } from '@/lib/account-role'
import type { UsageMe } from '@/lib/usage'
import type {
  AdminSettings,
  AdminSpend,
  AdminUser,
  BrandingPreview,
  BrandingUpload,
  InstanceBalance,
  InviteResult,
  PricingUser,
  ProviderKeyMeta,
  UserBalance,
  UserPricing,
} from '@/lib/admin'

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
  loadBranding?: () => Promise<BrandingPreview>
  saveBranding?: (upload: BrandingUpload) => Promise<void>
  clearBranding?: () => Promise<void>
  loadVersion?: () => Promise<string>
  refreshBalance?: (id: string) => Promise<UserBalance>
  loadInstanceBalance?: () => Promise<InstanceBalance>
  loadPricing?: () => Promise<PricingUser[]>
  loadUserPricing?: (id: string) => Promise<UserPricing>
  /** subject and email identify the signed-in reader for the SETTINGS mode. */
  subject?: string
  email?: string
  signedInAt?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
  /** loadUsage returns the reader's own usage for the SETTINGS mode. */
  loadUsage?: () => Promise<UsageMe>
}>()

const emit = defineEmits<{ (e: 'update:mode', value: Mode): void }>()

type SectionId =
  | 'user' | 'theme' | 'usage'
  | 'users' | 'invites' | 'spend' | 'corpus' | 'branding' | 'feedback'

type Mode = 'settings' | 'admin' | 'beta'

interface Section {
  id: SectionId
  label: string
  disabled?: boolean
}

const settingsSections: Section[] = [
  { id: 'user', label: 'User' },
  { id: 'theme', label: 'Theme' },
  { id: 'usage', label: 'Usage' },
]

const adminSections: Section[] = [
  { id: 'users', label: 'Users' },
  { id: 'invites', label: 'Invites' },
  { id: 'spend', label: 'Spend' },
  { id: 'corpus', label: 'Corpus stats' },
  { id: 'branding', label: 'Branding' },
  { id: 'feedback', label: 'Beta feedback', disabled: true },
]

const canAdmin = computed(() => (props.permissions ?? []).includes('admin:manage'))
const canBeta = computed(() => (props.permissions ?? []).includes('beta:feedback'))

const mode = ref<Mode>(canAdmin.value ? 'admin' : 'settings')
const activeSection = ref<SectionId>(mode.value === 'admin' ? 'users' : 'user')

const modes = computed<Mode[]>(() => {
  const out: Mode[] = ['settings']
  if (canAdmin.value) out.push('admin')
  if (canBeta.value) out.push('beta')
  return out
})

const sections = computed<Section[]>(() => {
  switch (mode.value) {
    case 'admin':
      return adminSections
    case 'beta':
      return []
    default:
      return settingsSections
  }
})

function selectMode(next: Mode) {
  if (next === mode.value) return
  mode.value = next
  activeSection.value = sections.value[0]?.id ?? 'user'
  emit('update:mode', next)
}

const modeLabel = (m: Mode): string => (m === 'admin' ? 'Admin' : m === 'beta' ? 'Beta test' : 'Settings')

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
const inviteStatus = ref('')
const inviteTicket = ref('')
const copyStatus = ref('')

const dailyQuickInput = ref('')
const chatModelInput = ref('')
const chatRoutingInput = ref('')
const chatKeyInput = ref('')
const dailyResearchInput = ref('')
const capInput = ref('')
const settingsError = ref('')
const settingsStatus = ref('')

const keyInputs = ref<Record<string, string>>({})
const keyLabels = ref<Record<string, string>>({})
const limitInputs = ref<Record<string, string>>({})
const researchLimitInputs = ref<Record<string, string>>({})
const roleBusy = ref<Record<string, boolean>>({})
const limitBusy = ref<Record<string, boolean>>({})
const userStatus = ref<Record<string, string>>({})

const versionLabel = ref('')
const liveBalances = ref<Record<string, UserBalance>>({})
const balanceBusy = ref<Record<string, boolean>>({})
const balanceError = ref<Record<string, string>>({})
const instanceBalance = ref<InstanceBalance | null>(null)
const instanceBalanceError = ref('')

const pricing = ref<PricingUser[]>([])
const pricingError = ref('')
const pricingLoading = ref(false)
const openPricing = ref('')
const userPricing = ref<UserPricing | null>(null)
const userPricingError = ref('')

function money(value: number): string {
  return `$${value.toFixed(2)}`
}

function costLines(costs: Record<string, number>): { name: string; cost: string }[] {
  return Object.entries(costs)
    .sort((a, b) => b[1] - a[1])
    .map(([name, cost]) => ({ name: name === '' ? 'no method' : name, cost: money(cost) }))
}

async function loadPricingData() {
  if (!props.loadPricing) {
    return
  }
  pricingLoading.value = true
  pricingError.value = ''
  try {
    pricing.value = await props.loadPricing()
  } catch {
    pricingError.value = 'Could not read the month\'s pricing.'
  } finally {
    pricingLoading.value = false
  }
}

async function openUserPricing(subject: string) {
  if (!props.loadUserPricing) {
    return
  }
  if (openPricing.value === subject) {
    openPricing.value = ''
    userPricing.value = null
    return
  }
  openPricing.value = subject
  userPricing.value = null
  userPricingError.value = ''
  try {
    userPricing.value = await props.loadUserPricing(subject)
  } catch {
    userPricingError.value = 'Could not read this user\'s jobs.'
  }
}

function balanceLine(u: AdminUser): string {
  const live = liveBalances.value[u.id]
  if (live && live.balance_usd !== undefined) {
    return live.weekly_drop_usd !== undefined
      ? `$${live.balance_usd.toFixed(2)} · $${live.weekly_drop_usd.toFixed(2)} in 7 days`
      : `$${live.balance_usd.toFixed(2)}`
  }
  if (u.balance_usd !== undefined) {
    return `$${u.balance_usd.toFixed(2)}`
  }
  if (u.balance_note) {
    return u.balance_note
  }
  return ''
}

async function readBalance(id: string) {
  if (!props.refreshBalance) {
    return
  }
  balanceBusy.value[id] = true
  balanceError.value[id] = ''
  try {
    liveBalances.value[id] = await props.refreshBalance(id)
  } catch {
    balanceError.value[id] = 'Could not read the balance.'
  } finally {
    balanceBusy.value[id] = false
  }
}

async function loadInstance() {
  if (!props.loadInstanceBalance) {
    return
  }
  try {
    instanceBalance.value = await props.loadInstanceBalance()
    instanceBalanceError.value = ''
  } catch {
    instanceBalanceError.value = 'Could not read the instance balance.'
  }
}
const usage = ref<UsageMe | null>(null)
const usageLoading = ref(false)
const usageError = ref('')
const identity = computed(() => {
  const mail = (props.email ?? '').trim()
  return mail !== '' ? mail : 'Signed in.'
})
const signedInLabel = computed(() => {
  const raw = (props.signedInAt ?? '').trim()
  if (raw === '') return ''
  const at = new Date(raw)
  if (Number.isNaN(at.getTime())) return ''
  return at.toLocaleString(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
})
const roleLabel = computed(() => accountRoleLabel(props.permissions ?? []))

async function loadOwnUsage() {
  if (!props.loadUsage) return
  usageLoading.value = true
  usageError.value = ''
  try {
    usage.value = await props.loadUsage()
  } catch (err) {
    usageError.value = err instanceof Error ? err.message : 'Usage could not be loaded.'
  } finally {
    usageLoading.value = false
  }
}

watch(
  () => [mode.value, activeSection.value],
  ([m, section]) => {
    if (m === 'settings' && section === 'usage' && usage.value === null) {
      void loadOwnUsage()
    }
  },
  { immediate: true },
)
const branding = ref<BrandingPreview | null>(null)
const brandingError = ref('')
const brandingStatus = ref('')
const brandingBusy = ref(false)
const fullFile = ref<File | null>(null)
const iconFile = ref<File | null>(null)
const faviconFile = ref<File | null>(null)
const ogFile = ref<File | null>(null)
const fullPreview = ref('')
const iconPreview = ref('')
const faviconPreview = ref('')
const ogPreview = ref('')
const siteNameInput = ref('')
const siteDescriptionInput = ref('')
const indexableInput = ref(false)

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
    dailyQuickInput.value = String(st.daily_quick)
    dailyResearchInput.value = String(st.daily_research)
    capInput.value = String(st.monthly_cap_usd)
    chatModelInput.value = st.chat_model ?? ''
    chatRoutingInput.value = st.chat_routing ?? ''
    chatKeyInput.value = ''
    for (const row of u) {
      limitInputs.value[row.id] = String(row.daily_quick_limit)
      researchLimitInputs.value[row.id] = String(row.daily_research_limit)
    }
    void loadInstance()
    void loadPricingData()
  } catch {
    error.value = 'Could not load the admin data.'
  } finally {
    loading.value = false
  }
}

async function loadBrandingData() {
  if (!props.loadBranding) {
    return
  }
  try {
    branding.value = await props.loadBranding()
    siteNameInput.value = branding.value.siteName
    siteDescriptionInput.value = branding.value.siteDescription
    indexableInput.value = branding.value.indexable
    brandingError.value = ''
  } catch {
    brandingError.value = 'Could not load the current branding.'
  }
}

async function submitInvite() {
  inviteError.value = ''
  inviteStatus.value = ''
  inviteTicket.value = ''
  copyStatus.value = ''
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
    inviteStatus.value = 'Invite created.'
    inviteEmail.value = ''
    inviteKey.value = ''
    inviteLabel.value = ''
    await load()
  } catch {
    inviteError.value = 'Could not invite that address.'
  }
}

async function copyTicket() {
  if (!inviteTicket.value) {
    return
  }
  try {
    await navigator.clipboard.writeText(inviteTicket.value)
    copyStatus.value = 'Copied.'
  } catch {
    copyStatus.value = 'Could not copy — select the link manually.'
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
  userStatus.value[id] = ''
  try {
    await props.setKey(id, key, (keyLabels.value[id] ?? '').trim())
    keyInputs.value[id] = ''
    keyLabels.value[id] = ''
    userStatus.value[id] = 'Key saved.'
    await load()
  } catch {
    userStatus.value[id] = 'Could not save that key.'
  }
}

async function changeRole(id: string, role: string) {
  if (!props.setRole) {
    return
  }
  roleBusy.value[id] = true
  userStatus.value[id] = ''
  try {
    await props.setRole(id, role)
    userStatus.value[id] = 'Role saved.'
    await load()
  } catch {
    userStatus.value[id] = 'Could not change that role.'
  } finally {
    roleBusy.value[id] = false
  }
}

async function submitLimits(id: string) {
  if (!props.setLimits) {
    return
  }
  const rawQuick = String(limitInputs.value[id] ?? '').trim()
  const rawResearch = String(researchLimitInputs.value[id] ?? '').trim()
  const dailyQuick = rawQuick === '' ? 0 : Number(rawQuick)
  const dailyResearch = rawResearch === '' ? 0 : Number(rawResearch)
  if (!Number.isFinite(dailyQuick) || dailyQuick < 0 || !Number.isFinite(dailyResearch) || dailyResearch < 0) {
    userStatus.value[id] = 'Enter non-negative numbers.'
    return
  }
  limitBusy.value[id] = true
  userStatus.value[id] = ''
  try {
    await props.setLimits(id, { daily_quick: dailyQuick, daily_research: dailyResearch })
    userStatus.value[id] = 'Limits saved.'
    await load()
  } catch {
    userStatus.value[id] = 'Could not save those limits.'
  } finally {
    limitBusy.value[id] = false
  }
}

async function submitSettings() {
  if (!settings.value) {
    return
  }
  const dailyQuick = Number(dailyQuickInput.value)
  const dailyResearch = Number(dailyResearchInput.value)
  const cap = Number(capInput.value)
  if (![dailyQuick, dailyResearch, cap].every((n) => Number.isFinite(n) && n >= 0)) {
    settingsError.value = 'Enter non-negative numbers for every setting.'
    settingsStatus.value = ''
    return
  }
  settingsError.value = ''
  settingsStatus.value = ''
  try {
    const payload: AdminSettings = {
      daily_quick: dailyQuick,
      daily_research: dailyResearch,
      monthly_cap_usd: cap,
    }
    if (chatModelInput.value) {
      payload.chat_model = chatModelInput.value
    }
    if (chatRoutingInput.value) {
      payload.chat_routing = chatRoutingInput.value
    }
    const newKey = chatKeyInput.value.trim()
    if (newKey) {
      payload.chat_key = newKey
    }
    await props.saveSettings(payload)
    chatKeyInput.value = ''
    settingsStatus.value = 'Settings saved.'
    await load()
  } catch {
    settingsError.value = 'Could not save the settings.'
  }
}

async function submitCap() {
  if (!settings.value) {
    return
  }
  const cap = Number(capInput.value)
  if (!Number.isFinite(cap) || cap < 0) {
    settingsError.value = 'Enter a non-negative cap.'
    return
  }
  try {
    await props.saveSettings({
      daily_quick: settings.value.daily_quick,
      daily_research: settings.value.daily_research,
      monthly_cap_usd: cap,
    })
    settingsStatus.value = 'Cap saved.'
    await load()
  } catch {
    settingsError.value = 'Could not save the cap.'
  }
}

function selectFile(variant: 'full' | 'icon' | 'favicon' | 'og', event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  if (variant === 'full') {
    fullFile.value = file
  } else if (variant === 'icon') {
    iconFile.value = file
  } else if (variant === 'favicon') {
    faviconFile.value = file
  } else {
    ogFile.value = file
  }
}

async function readFileAsDataURL(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(file)
  })
}

async function submitBranding() {
  brandingError.value = ''
  brandingStatus.value = ''
  const upload: BrandingUpload = {}
  if (fullFile.value && iconFile.value) {
    upload.full = await readFileAsDataURL(fullFile.value)
    upload.icon = await readFileAsDataURL(iconFile.value)
  } else if (fullFile.value || iconFile.value) {
    brandingError.value = 'Choose both a full logo and an icon logo.'
    return
  }
  if (faviconFile.value) {
    upload.favicon = await readFileAsDataURL(faviconFile.value)
  }
  if (ogFile.value) {
    upload.ogImage = await readFileAsDataURL(ogFile.value)
  }
  const name = siteNameInput.value.trim()
  const description = siteDescriptionInput.value.trim()
  if (name !== (branding.value?.siteName ?? '')) {
    upload.siteName = name
  }
  if (description !== (branding.value?.siteDescription ?? '')) {
    upload.siteDescription = description
  }
  if (indexableInput.value !== (branding.value?.indexable ?? false)) {
    upload.indexable = indexableInput.value
  }
  if (Object.keys(upload).length === 0) {
    brandingError.value = 'Choose an image, or change the site name or description.'
    return
  }
  if (name.length > 80) {
    brandingError.value = 'The site name must be 80 characters or fewer.'
    return
  }
  if (description.length > 300) {
    brandingError.value = 'The description must be 300 characters or fewer.'
    return
  }
  const allowed = [
    'image/png',
    'image/webp',
    'image/jpeg',
    'image/svg+xml',
    'image/x-icon',
    'image/vnd.microsoft.icon',
  ]
  for (const file of [fullFile.value, iconFile.value, faviconFile.value, ogFile.value]) {
    if (!file) {
      continue
    }
    if (!allowed.includes(file.type)) {
      brandingError.value = 'Images must be PNG, WebP, JPEG, ICO or SVG.'
      return
    }
    if (file.size > 256 * 1024) {
      brandingError.value = 'Each image must be 256 KiB or smaller.'
      return
    }
  }
  if (!props.saveBranding) {
    brandingError.value = 'Branding is not available.'
    return
  }
  brandingBusy.value = true
  try {
    await props.saveBranding(upload)
    brandingStatus.value = 'Branding saved.'
    fullFile.value = null
    iconFile.value = null
    faviconFile.value = null
    ogFile.value = null
    fullPreview.value = ''
    iconPreview.value = ''
    faviconPreview.value = ''
    ogPreview.value = ''
    await loadBrandingData()
  } catch {
    brandingError.value = 'Could not save the branding.'
  } finally {
    brandingBusy.value = false
  }
}

async function clearBrandingForm() {
  brandingError.value = ''
  brandingStatus.value = ''
  if (!props.clearBranding) {
    return
  }
  brandingBusy.value = true
  try {
    await props.clearBranding()
    fullPreview.value = ''
    iconPreview.value = ''
    faviconPreview.value = ''
    ogPreview.value = ''
    siteNameInput.value = ''
    siteDescriptionInput.value = ''
    indexableInput.value = false
    brandingStatus.value = 'Custom logo cleared.'
    await loadBrandingData()
  } catch {
    brandingError.value = 'Could not clear the logo.'
  } finally {
    brandingBusy.value = false
  }
}

function selectSection(id: SectionId, disabled?: boolean) {
  if (disabled) {
    return
  }
  activeSection.value = id
}

function versionTag(raw: string): string {
  if (raw === '' || raw === 'dev' || raw.startsWith('v') || raw.startsWith('local-')) {
    return raw
  }
  return `v${raw}`
}

async function loadVersionLabel() {
  if (!props.loadVersion) {
    return
  }
  try {
    versionLabel.value = versionTag(await props.loadVersion())
  } catch {
    versionLabel.value = ''
  }
}

onMounted(() => {
  emit('update:mode', mode.value)
  void load()
  void loadBrandingData()
  void loadVersionLabel()
})
</script>

<template>
  <div class="flex h-full min-h-0 w-full flex-1" data-testid="admin-panel">
    <aside
      class="bg-sidebar text-sidebar-foreground flex h-full w-48 shrink-0 flex-col gap-4 border-r p-3"
    >
      <div class="flex h-10 shrink-0 items-center px-2" data-testid="admin-mode-switch">
        <div
          v-if="modes.length > 1"
          class="border-border flex items-center gap-0.5 rounded-full border p-0.5"
          role="tablist"
          aria-label="Panel mode"
        >
          <button
            v-for="m in modes"
            :key="m"
            type="button"
            role="tab"
            :aria-selected="mode === m"
            :data-testid="`mode-${m}`"
            class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-medium uppercase tracking-[0.08em] transition-colors"
            :class="m === 'admin'
              ? (mode === m
                ? 'bg-blue-500/20 text-blue-600 ring-1 ring-blue-500/60 dark:text-blue-300'
                : 'text-blue-600/70 hover:bg-blue-500/10 hover:text-blue-600 dark:text-blue-300/70 dark:hover:text-blue-300')
              : (mode === m
                ? 'bg-foreground text-background'
                : 'text-muted-foreground hover:text-foreground')"
            @click="selectMode(m)"
          >
            <ShieldCheckIcon v-if="m === 'admin'" aria-hidden="true" class="size-3" />
            {{ modeLabel(m) }}
          </button>
        </div>
        <h1 v-else class="font-display text-base tracking-[0.12em]">{{ modeLabel(mode) }}</h1>
      </div>
      <nav
        data-testid="admin-nav"
        :aria-label="`${modeLabel(mode)} sections`"
        class="flex flex-col gap-1"
      >
        <Button
          v-for="section in sections"
          :key="section.id"
          type="button"
          variant="ghost"
          size="sm"
          class="justify-start rounded-md"
          :class="{ 'bg-muted text-foreground': activeSection === section.id }"
          :disabled="section.disabled"
          :data-testid="`admin-nav-${section.id}`"
          @click="selectSection(section.id, section.disabled)"
        >
          {{ section.label }}
        </Button>
      </nav>
      <div class="mt-auto flex flex-col gap-2">
        <Button
          v-if="onSignOut"
          type="button"
          variant="outline"
          size="sm"
          class="w-full"
          data-testid="settings-sign-out"
          @click="onSignOut"
        >
          Sign out
        </Button>
        <p
          v-if="versionLabel"
          class="text-muted-foreground px-2 text-[11px] leading-snug"
          data-testid="admin-version"
        >
          {{ versionLabel }}
        </p>
      </div>
    </aside>

    <section class="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto p-6 pr-12">
      <p v-if="loading" data-testid="admin-loading" class="text-muted-foreground text-sm" role="status">
        Loading…
      </p>
      <p v-else-if="error" data-testid="admin-error" class="text-destructive text-sm" role="alert">
        {{ error }}
      </p>

      <template v-else>
        <div v-if="activeSection === 'invites'" class="flex flex-col gap-4">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Invite a user</h2>
            <form class="flex flex-wrap items-end gap-3" @submit.prevent="submitInvite">
              <label class="flex min-w-48 flex-1 flex-col gap-1 text-xs">
                Email
                <Input
                  v-model="inviteEmail"
                  data-testid="invite-email"
                  type="email"
                  autocomplete="off"
                />
              </label>
              <label class="flex w-32 flex-col gap-1 text-xs">
                Role
                <select v-model="inviteRole" class="border-input h-8 rounded-lg border bg-transparent px-2.5 text-sm">
                  <option v-for="r in roles" :key="r" :value="r">{{ r }}</option>
                </select>
              </label>
              <label class="flex w-48 flex-col gap-1 text-xs">
                DeepSeek key <span class="text-muted-foreground">(optional)</span>
                <Input
                  v-model="inviteKey"
                  data-testid="invite-key"
                  type="password"
                  autocomplete="off"
                />
              </label>
              <label class="flex w-36 flex-col gap-1 text-xs">
                Key label
                <Input
                  v-model="inviteLabel"
                  data-testid="invite-label"
                  type="text"
                  autocomplete="off"
                />
              </label>
              <Button type="submit" size="sm" data-testid="invite-submit">Send invite</Button>
            </form>
            <p v-if="inviteError" data-testid="invite-error" class="text-destructive text-xs" role="alert">
              {{ inviteError }}
            </p>
            <p v-if="inviteStatus" data-testid="invite-status" class="text-muted-foreground text-xs" role="status">
              {{ inviteStatus }}
            </p>
            <div v-if="inviteTicket" data-testid="invite-ticket" class="flex flex-wrap items-center gap-2 text-xs">
              <span>Share this one-time link:</span>
              <code class="break-all">{{ inviteTicket }}</code>
              <Button type="button" variant="outline" size="sm" data-testid="invite-copy" @click="copyTicket">
                Copy
              </Button>
              <span v-if="copyStatus" class="text-muted-foreground">{{ copyStatus }}</span>
            </div>
          </section>
        </div>

        <div v-else-if="activeSection === 'corpus'" class="flex flex-col gap-4">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Corpus stats</h2>
            <p class="text-muted-foreground text-xs">
              Live counts from the connected database and active embedding set.
            </p>
            <CorpusStatsPanel />
          </section>
        </div>

        <div v-else-if="activeSection === 'users'" class="flex flex-col gap-4">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Users</h2>
            <div class="flex flex-col gap-3">
              <article
                v-for="u in users"
                :key="u.id"
                class="border-border flex flex-col gap-3 rounded-lg border p-3"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium">{{ u.email }}</p>
                    <p class="text-muted-foreground text-xs">
                      Today: {{ u.daily_quick_used }} · Month spend: ${{ u.spend_usd.toFixed(2) }}
                      <template v-if="u.blocked"> · Blocked</template>
                    </p>
                    <p
                      :data-testid="`user-balance-${u.id}`"
                      class="text-muted-foreground text-xs"
                    >
                      <template v-if="balanceError[u.id]">{{ balanceError[u.id] }}</template>
                      <template v-else-if="balanceLine(u)">Balance {{ balanceLine(u) }}</template>
                    </p>
                  </div>
                  <div class="flex items-center gap-2">
                    <p v-if="userStatus[u.id]" class="text-muted-foreground text-xs" role="status">
                      {{ userStatus[u.id] }}
                    </p>
                    <Button
                      v-if="refreshBalance"
                      type="button"
                      variant="outline"
                      size="sm"
                      :data-testid="`user-balance-refresh-${u.id}`"
                      :disabled="balanceBusy[u.id]"
                      @click="readBalance(u.id)"
                    >
                      Refresh balance
                    </Button>
                  </div>
                </div>

                <div class="flex flex-wrap items-center gap-x-6 gap-y-3">
                  <div class="flex items-center gap-2">
                    <span class="text-muted-foreground text-xs">Role</span>
                    <select
                      v-if="setRole"
                      :data-testid="`user-role-${u.id}`"
                      :value="u.role"
                      :disabled="roleBusy[u.id]"
                      class="border-input h-8 w-32 rounded-lg border bg-transparent px-2.5 text-sm"
                      @change="changeRole(u.id, ($event.target as HTMLSelectElement).value)"
                    >
                      <option v-for="r in roles" :key="r" :value="r">{{ r }}</option>
                    </select>
                    <span v-else class="text-sm">{{ u.role || '—' }}</span>
                  </div>

                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-muted-foreground text-xs">Daily limits</span>
                    <form
                      v-if="setLimits"
                      class="flex flex-nowrap items-center gap-2"
                      @submit.prevent="submitLimits(u.id)"
                    >
                      <label class="text-muted-foreground flex items-center gap-1 text-xs">
                        Quick
                        <Input
                          v-model="limitInputs[u.id]"
                          :data-testid="`user-limit-${u.id}`"
                          type="number"
                          min="0"
                          max="1000"
                          step="1"
                          class="h-8 w-20"
                        />
                      </label>
                      <label class="text-muted-foreground flex items-center gap-1 text-xs">
                        Research
                        <Input
                          v-model="researchLimitInputs[u.id]"
                          :data-testid="`user-research-limit-${u.id}`"
                          type="number"
                          min="0"
                          max="1000"
                          step="1"
                          class="h-8 w-20"
                        />
                      </label>
                      <Button
                        type="submit"
                        variant="outline"
                        size="sm"
                        :data-testid="`user-limit-submit-${u.id}`"
                        :disabled="limitBusy[u.id]"
                      >
                        Save
                      </Button>
                    </form>
                    <span v-else class="text-sm">{{ u.daily_quick_limit }} / {{ u.daily_research_limit }}</span>
                    <span v-if="u.limit_is_override || u.daily_research_override" class="text-muted-foreground text-xs">(custom)</span>
                  </div>

                  <div class="flex min-w-0 flex-wrap items-center gap-2">
                    <span class="text-muted-foreground text-xs">Key</span>
                    <template v-if="u.key">
                      <span class="text-sm">
                        {{ u.key.label ? `${u.key.label} ` : '' }}••••{{ u.key.last4 }}
                      </span>
                    </template>
                    <span v-else class="text-muted-foreground text-sm">—</span>
                    <form
                      v-if="setKey"
                      class="flex flex-nowrap items-center gap-2"
                      @submit.prevent="submitKey(u.id)"
                    >
                      <Input
                        v-model="keyInputs[u.id]"
                        :data-testid="`user-key-input-${u.id}`"
                        type="password"
                        autocomplete="off"
                        placeholder="sk-..."
                        class="h-8 w-40"
                      />
                      <Input
                        v-model="keyLabels[u.id]"
                        :data-testid="`user-key-label-${u.id}`"
                        type="text"
                        placeholder="label"
                        class="h-8 w-24"
                      />
                      <Button type="submit" variant="outline" size="sm" :data-testid="`user-key-submit-${u.id}`">
                        Save
                      </Button>
                    </form>
                  </div>
                </div>
              </article>
            </div>
          </section>
        </div>

        <div v-else-if="activeSection === 'user'" class="flex flex-col gap-4" data-testid="settings-user">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Account</h2>
            <div class="flex items-center justify-between gap-3">
              <p class="truncate text-sm font-medium" data-testid="settings-identity">{{ identity }}</p>
              <span
                class="inline-flex shrink-0 items-center rounded-full border px-2 py-0.5 text-[11px] font-medium"
                :class="roleLabel === 'Admin'
                  ? 'border-blue-500/70 bg-blue-500/10 text-blue-600 dark:text-blue-300'
                  : 'border-amber-500/70 bg-amber-500/10 text-amber-800 dark:text-amber-200'"
                data-testid="settings-role"
              >{{ roleLabel }}</span>
            </div>
            <dl class="grid grid-cols-1 gap-2 text-xs sm:grid-cols-2" data-testid="settings-stats">
              <div class="bg-muted/50 rounded-lg p-3">
                <dt class="text-muted-foreground">Signed in</dt>
                <dd class="mt-1" data-testid="settings-signed-in-at">
                  {{ signedInLabel || 'Not recorded' }}
                </dd>
              </div>
              <div class="bg-muted-foreground/5 rounded-lg p-3">
                <dt class="text-muted-foreground">Role</dt>
                <dd class="mt-1" data-testid="settings-role-name">{{ roleLabel }}</dd>
              </div>
            </dl>
          </section>
        </div>

        <div v-else-if="activeSection === 'theme'" class="flex flex-col gap-4" data-testid="settings-theme">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Theme</h2>
            <div class="flex items-center justify-between gap-3">
              <p class="text-sm">Light or dark</p>
              <ThemeToggle />
            </div>
          </section>
        </div>

        <div v-else-if="activeSection === 'usage'" class="flex flex-col gap-4" data-testid="settings-usage">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Your usage today</h2>
            <p v-if="usageLoading" class="text-muted-foreground text-sm" role="status">Loading usage…</p>
            <p v-else-if="usageError" class="text-destructive text-sm" role="alert">{{ usageError }}</p>
            <dl v-else-if="usage" class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
              <div class="bg-muted/50 rounded-lg p-3">
                <dt class="text-muted-foreground text-xs">Quick answers today</dt>
                <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="usage-quick">
                  {{ usage.daily_quick_used }}/{{ usage.daily_quick_limit }}
                </dd>
              </div>
              <div class="bg-muted/50 rounded-lg p-3">
                <dt class="text-muted-foreground text-xs">Research turns today</dt>
                <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="usage-research">
                  {{ usage.daily_research_used }}/{{ usage.daily_research_limit }}
                </dd>
              </div>
              <div class="bg-muted/50 rounded-lg p-3">
                <dt class="text-muted-foreground text-xs">Research plans today</dt>
                <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="usage-plans-today">
                  {{ usage.research_plans_today }}
                </dd>
              </div>
              <div class="bg-muted/50 rounded-lg p-3">
                <dt class="text-muted-foreground text-xs">Research plans all time</dt>
                <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="usage-plans-all-time">
                  {{ usage.research_plans_all_time }}
                </dd>
              </div>
            </dl>
          </section>
        </div>

        <div v-else-if="activeSection === 'spend'" class="flex flex-col gap-4">
          <section
            v-if="loadInstanceBalance"
            class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4"
            data-testid="instance-balance"
          >
            <h2 class="text-sm font-semibold">Instance provider balance</h2>
            <p v-if="instanceBalanceError" class="text-destructive text-xs" role="alert">
              {{ instanceBalanceError }}
            </p>
            <template v-else-if="instanceBalance">
              <p class="text-sm">
                <span v-if="instanceBalance.total_usd !== undefined">
                  ${{ instanceBalance.total_usd.toFixed(2) }} on {{ instanceBalance.provider }}
                </span>
                <span v-if="instanceBalance.weekly_drop_usd !== undefined" class="text-muted-foreground">
                  · ${{ instanceBalance.weekly_drop_usd.toFixed(2) }} in 7 days
                </span>
              </p>
              <p v-if="instanceBalance.granted_usd" class="text-muted-foreground text-xs">
                Includes ${{ instanceBalance.granted_usd.toFixed(2) }} expiring credit
              </p>
              <p v-if="instanceBalance.topped_up_usd !== undefined" class="text-muted-foreground text-xs">
                ${{ instanceBalance.topped_up_usd.toFixed(2) }} topped up
              </p>
              <p v-if="!instanceBalance.available" class="text-destructive text-xs" role="alert">
                The provider reports this account unavailable.
              </p>
            </template>
          </section>
          <section
            v-if="settings && (settings.chat_choices?.length || settings.routing_choices?.length)"
            class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4"
          >
            <h2 class="text-sm font-semibold">Chat model</h2>
            <p class="text-muted-foreground text-xs">
              Primary model on {{ settings.chat_provider }}
              <span v-if="settings.chat_fallback">
                · refusal fallback {{ settings.chat_fallback }}
              </span>
            </p>
            <form class="flex flex-wrap items-end gap-3" @submit.prevent="submitSettings">
              <label class="flex flex-col gap-1 text-xs">
                Primary model
                <select
                  v-model="chatModelInput"
                  data-testid="chat-model-select"
                  class="border-input bg-background h-9 min-w-[16rem] rounded-md border px-2 text-sm"
                >
                  <option v-for="name in settings.chat_choices" :key="name" :value="name">{{ name }}</option>
                </select>
              </label>
              <Button type="submit" size="sm" data-testid="chat-model-submit">Save model</Button>
            </form>
            <form
              v-if="settings.routing_choices?.length"
              class="flex flex-wrap items-end gap-3"
              @submit.prevent="submitSettings"
            >
              <label class="flex flex-col gap-1 text-xs">
                Router strategy
                <select
                  v-model="chatRoutingInput"
                  data-testid="chat-routing-select"
                  class="border-input bg-background h-9 min-w-[10rem] rounded-md border px-2 text-sm"
                >
                  <option v-for="name in settings.routing_choices" :key="name" :value="name">{{ name }}</option>
                </select>
              </label>
              <label class="flex flex-col gap-1 text-xs">
                New router key
                <Input
                  v-model="chatKeyInput"
                  data-testid="chat-key-input"
                  type="password"
                  autocomplete="off"
                  :placeholder="settings.chat_key_last4 ? `••••${settings.chat_key_last4}` : 'not set'"
                  class="w-56"
                />
              </label>
              <Button type="submit" size="sm" data-testid="chat-routing-submit">Save routing</Button>
            </form>
            <p v-if="settingsError" class="text-destructive text-xs" role="alert">{{ settingsError }}</p>
            <p v-if="settingsStatus" class="text-muted-foreground text-xs" role="status">{{ settingsStatus }}</p>
          </section>
          <section v-if="settings" class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Limits and cap</h2>
            <form class="flex flex-wrap items-end gap-3" @submit.prevent="submitSettings">
              <label class="flex flex-col gap-1 text-xs">
                Daily quick chats
                <Input v-model="dailyQuickInput" data-testid="daily-quick-input" type="number" min="0" step="1" class="w-28" />
              </label>
              <label class="flex flex-col gap-1 text-xs">
                Daily research
                <Input v-model="dailyResearchInput" data-testid="daily-research-input" type="number" min="0" step="1" class="w-28" />
              </label>
              <label class="flex flex-col gap-1 text-xs">
                Monthly cap (USD)
                <Input v-model="capInput" data-testid="settings-cap-input" type="number" min="0" step="0.01" class="w-32" />
              </label>
              <Button type="submit" size="sm" data-testid="settings-submit">Save settings</Button>
            </form>
            <p v-if="settingsError" data-testid="settings-error" class="text-destructive text-xs" role="alert">
              {{ settingsError }}
            </p>
            <p v-if="settingsStatus" data-testid="settings-status" class="text-muted-foreground text-xs" role="status">
              {{ settingsStatus }}
            </p>
          </section>
          <section v-if="spend" class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Spend this month</h2>
            <p class="text-sm">
              ${{ spend.spend_usd.toFixed(2) }} of ${{ spend.cap_usd.toFixed(2) }}
              <span class="text-muted-foreground">({{ spend.outstanding_usd.toFixed(2) }} in flight)</span>
            </p>
            <form class="flex items-end gap-2" @submit.prevent="submitCap">
              <label class="flex flex-col gap-1 text-xs">
                Monthly cap (USD)
                <Input v-model="capInput" data-testid="cap-input" type="number" min="0" step="0.01" class="w-32" />
              </label>
              <Button type="submit" size="sm" data-testid="cap-submit">Save cap</Button>
            </form>
            <p v-if="settingsError" data-testid="cap-error" class="text-destructive text-xs" role="alert">
              {{ settingsError }}
            </p>
            <p v-if="settingsStatus" data-testid="cap-status" class="text-muted-foreground text-xs" role="status">
              {{ settingsStatus }}
            </p>
          </section>
          <section v-if="loadPricing" class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Who spent what</h2>
            <p class="text-muted-foreground text-xs">
              Each user's month-to-date bill by usage kind, research method, provider and why a call left the
              primary provider. Select a user to read their jobs. Questions and passages are never shown.
            </p>
            <p v-if="pricingLoading" class="text-muted-foreground text-xs" role="status">Loading the month's bill…</p>
            <p v-else-if="pricingError" class="text-destructive text-xs" role="alert">{{ pricingError }}</p>
            <div v-else-if="pricing.length" class="overflow-x-auto">
              <table data-testid="pricing-table" class="w-full text-left text-xs">
                <thead class="text-muted-foreground">
                  <tr>
                    <th class="py-1">User</th>
                    <th>Spend</th>
                    <th>In flight</th>
                    <th>Tokens</th>
                    <th>By kind</th>
                    <th>By method</th>
                    <th>By provider</th>
                    <th>Routes</th>
                    <th />
                  </tr>
                </thead>
                <tbody>
                  <template v-for="row in pricing" :key="row.subject">
                    <tr class="border-t align-top">
                      <td class="py-1">{{ row.email || row.subject }}</td>
                      <td>{{ money(row.spend_usd) }}</td>
                      <td>{{ money(row.outstanding_usd) }}</td>
                      <td class="text-muted-foreground">
                        {{ row.input_tokens }} in / {{ row.cached_input_tokens }} cached /
                        {{ row.output_tokens }} out / {{ row.reasoning_tokens }} reasoning
                      </td>
                      <td>
                        <span v-for="line in costLines(row.by_kind)" :key="`kind-${line.name}`" class="block">
                          {{ line.name }} {{ line.cost }}
                        </span>
                      </td>
                      <td :data-testid="`pricing-method-${row.subject}`">
                        <span v-for="line in costLines(row.by_method)" :key="`method-${line.name}`" class="block">
                          {{ line.name }} {{ line.cost }}
                        </span>
                      </td>
                      <td>
                        <span v-for="line in costLines(row.by_provider)" :key="`provider-${line.name}`" class="block">
                          {{ line.name }} {{ line.cost }}
                        </span>
                      </td>
                      <td :data-testid="`pricing-routes-${row.subject}`">
                        <span v-if="!Object.keys(row.route_reasons).length" class="text-muted-foreground">none</span>
                        <span v-for="(count, reason) in row.route_reasons" :key="`route-${reason}`" class="block">
                          {{ reason }} {{ count }}
                        </span>
                      </td>
                      <td>
                        <Button
                          v-if="loadUserPricing"
                          type="button"
                          variant="outline"
                          size="sm"
                          :data-testid="`pricing-open-${row.subject}`"
                          @click="openUserPricing(row.subject)"
                        >
                          {{ openPricing === row.subject ? 'Hide jobs' : 'Jobs' }}
                        </Button>
                      </td>
                    </tr>
                    <tr v-if="openPricing === row.subject" :key="`jobs-${row.subject}`" class="border-t">
                      <td colspan="9" class="py-2">
                        <p v-if="userPricingError" class="text-destructive text-xs" role="alert">
                          {{ userPricingError }}
                        </p>
                        <p v-else-if="!userPricing" class="text-muted-foreground text-xs" role="status">
                          Loading jobs…
                        </p>
                        <div v-else data-testid="pricing-jobs" class="flex flex-col gap-1">
                          <p v-if="!userPricing.jobs.length" class="text-muted-foreground text-xs">
                            No research jobs this month.
                          </p>
                          <p v-for="job in userPricing.jobs" :key="job.id" class="text-xs">
                            {{ job.method || 'no method' }} · {{ money(job.spend_usd) }} · {{ job.state }}
                            <span v-if="job.fallback_pinned" class="text-muted-foreground">
                              · pinned{{ job.fallback_reason ? ` (${job.fallback_reason})` : '' }}
                            </span>
                          </p>
                        </div>
                      </td>
                    </tr>
                  </template>
                </tbody>
              </table>
            </div>
            <p v-else data-testid="pricing-empty" class="text-muted-foreground text-xs">
              No spend recorded this month.
            </p>
          </section>
        </div>

        <div v-else-if="activeSection === 'branding'" class="flex flex-col gap-4">
          <section class="border-border bg-card flex flex-col gap-3 rounded-xl border p-4">
            <h2 class="text-sm font-semibold">Instance branding</h2>
            <p class="text-muted-foreground text-xs">
              Upload a full-width logo, an icon-only logo, a favicon and a link-preview image (PNG, WebP, JPEG, ICO
              or SVG, up to 256 KiB each). Without an upload the bundled images show. A one-colour SVG follows the
              reader's light or dark colour scheme; a raster image is shown unchanged.
            </p>
            <div class="flex flex-wrap gap-4">
              <label class="flex min-w-64 flex-1 flex-col gap-1 text-xs">
                Site name
                <input
                  v-model="siteNameInput"
                  data-testid="branding-site-name"
                  type="text"
                  maxlength="80"
                  placeholder="Leave empty for the product name"
                  class="border-input rounded-lg border bg-transparent p-2 text-xs"
                >
                <span class="text-muted-foreground">The browser tab and every link preview. Empty restores the default.</span>
              </label>
              <label class="flex min-w-64 flex-[2] flex-col gap-1 text-xs">
                Description
                <textarea
                  v-model="siteDescriptionInput"
                  data-testid="branding-site-description"
                  maxlength="300"
                  rows="2"
                  class="border-input rounded-lg border bg-transparent p-2 text-xs"
                />
                <span class="text-muted-foreground">What a search result or a link preview says about the site.</span>
              </label>
            </div>
            <label class="border-border flex items-start gap-3 rounded-lg border p-3 text-xs">
              <input
                v-model="indexableInput"
                data-testid="branding-indexable"
                type="checkbox"
                class="mt-0.5"
              >
              <span class="flex flex-col gap-1">
                <span class="font-medium">Let search engines index this site</span>
                <span class="text-muted-foreground">
                  Off keeps the site out of search results: it serves a refusing
                  <code>robots.txt</code>, a <code>noindex</code> robots meta tag, and an
                  <code>X-Robots-Tag</code> header on every response. Turn it on only when the
                  site should be discoverable.
                </span>
              </span>
            </label>
            <div class="flex flex-wrap gap-4">
              <div class="flex flex-col gap-2 text-xs">
                <label class="flex flex-col gap-1">
                  Full logo
                  <input
                    data-testid="branding-full-file"
                    type="file"
                    accept="image/png,image/webp,image/svg+xml"
                    class="border-input rounded-lg border bg-transparent p-1 text-xs"
                    @change="selectFile('full', $event)"
                  >
                </label>
                <img
                  v-if="fullPreview || branding?.full"
                  data-testid="branding-full-preview"
                  :src="fullPreview || branding?.full || ''"
                  alt="Full logo preview"
                  class="h-12 w-auto max-w-48 object-contain brightness-0 dark:invert"
                >
                <span v-else class="text-muted-foreground">Bundled logo in use.</span>
              </div>
              <div class="flex flex-col gap-2 text-xs">
                <label class="flex flex-col gap-1">
                  Icon logo
                  <input
                    data-testid="branding-icon-file"
                    type="file"
                    accept="image/png,image/webp,image/svg+xml"
                    class="border-input rounded-lg border bg-transparent p-1 text-xs"
                    @change="selectFile('icon', $event)"
                  >
                </label>
                <img
                  v-if="iconPreview || branding?.icon"
                  data-testid="branding-icon-preview"
                  :src="iconPreview || branding?.icon || ''"
                  alt="Icon logo preview"
                  class="h-12 w-12 object-contain brightness-0 dark:invert"
                >
                <span v-else class="text-muted-foreground">Bundled icon in use.</span>
              </div>
              <div class="flex flex-col gap-2 text-xs">
                <label class="flex flex-col gap-1">
                  Link preview image
                  <input
                    data-testid="branding-og-file"
                    type="file"
                    accept="image/png,image/webp,image/jpeg,image/svg+xml"
                    class="border-input rounded-lg border bg-transparent p-1 text-xs"
                    @change="selectFile('og', $event)"
                  >
                </label>
                <img
                  v-if="ogPreview || branding?.ogImage"
                  data-testid="branding-og-preview"
                  :src="ogPreview || branding?.ogImage || ''"
                  alt="Link preview image"
                  class="h-12 w-24 rounded border object-cover"
                >
                <span v-else class="text-muted-foreground">Falls back to the full logo.</span>
              </div>
              <div class="flex flex-col gap-2 text-xs">
                <label class="flex flex-col gap-1">
                  Favicon
                  <input
                    data-testid="branding-favicon-file"
                    type="file"
                    accept="image/png,image/webp,image/svg+xml,image/x-icon,image/vnd.microsoft.icon"
                    class="border-input rounded-lg border bg-transparent p-1 text-xs"
                    @change="selectFile('favicon', $event)"
                  >
                </label>
                <img
                  v-if="faviconPreview || branding?.favicon"
                  data-testid="branding-favicon-preview"
                  :src="faviconPreview || branding?.favicon || ''"
                  alt="Favicon preview"
                  class="bg-background h-12 w-12 rounded border object-contain p-1"
                >
                <span v-else class="text-muted-foreground">Bundled favicon in use.</span>
              </div>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <Button type="button" size="sm" data-testid="branding-save" :disabled="brandingBusy" @click="submitBranding">
                Save branding
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                data-testid="branding-clear"
                :disabled="brandingBusy"
                @click="clearBrandingForm"
              >
                Clear logo
              </Button>
            </div>
            <p v-if="brandingError" data-testid="branding-error" class="text-destructive text-xs" role="alert">
              {{ brandingError }}
            </p>
            <p v-if="brandingStatus" data-testid="branding-status" class="text-muted-foreground text-xs" role="status">
              {{ brandingStatus }}
            </p>
          </section>
        </div>
      </template>
    </section>
  </div>
</template>
