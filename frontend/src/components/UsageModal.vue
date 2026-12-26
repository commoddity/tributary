<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import ThemeToggle from '@/components/ThemeToggle.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { getUsageMe, type UsageMe } from '@/lib/usage'

const props = withDefaults(defineProps<{
  open: boolean
  subject?: string
  /** email is the address the identity provider gave, preferred over the raw id. */
  email?: string
  onSignOut?: () => void | Promise<void>
}>(), {
  subject: '',
  email: undefined,
  onSignOut: undefined,
})

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void
}>()

const identity = computed(() => {
  const mail = (props.email ?? '').trim()
  if (mail !== '') return mail
  return 'Signed in.'
})

const tab = ref<'settings' | 'usage'>('settings')
const usage = ref<UsageMe | null>(null)
const loading = ref(false)
const error = ref('')

const tabs = computed(() => [
  { id: 'settings' as const, label: 'Settings' },
  { id: 'usage' as const, label: 'Usage and limits' },
])

async function loadUsage() {
  loading.value = true
  error.value = ''
  try {
    usage.value = await getUsageMe()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Usage could not be loaded.'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  (open) => {
    if (open) {
      void loadUsage()
    }
  },
  { immediate: true },
)
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="flex h-[28rem] flex-col sm:max-w-md" data-testid="usage-modal">
      <DialogHeader>
        <DialogTitle>Account</DialogTitle>
        <DialogDescription>Your settings and usage today.</DialogDescription>
      </DialogHeader>

      <div class="flex gap-1 border-b" role="tablist" aria-label="Account">
        <button
          v-for="item in tabs"
          :key="item.id"
          type="button"
          role="tab"
          :aria-selected="tab === item.id"
          :data-testid="`usage-tab-${item.id}`"
          class="rounded-t-md px-3 py-2 text-sm"
          :class="tab === item.id ? 'border-b-2 border-foreground font-medium' : 'text-muted-foreground'"
          @click="tab = item.id"
        >
          {{ item.label }}
        </button>
      </div>

      <div v-if="tab === 'settings'" data-testid="usage-settings-panel" class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto">
        <p class="text-muted-foreground text-xs">Signed in as</p>
        <p class="truncate text-sm" data-testid="usage-subject">{{ identity }}</p>
        <div class="flex items-center justify-between gap-3">
          <p class="text-sm">Theme</p>
          <ThemeToggle />
        </div>
        <Button v-if="onSignOut" type="button" variant="outline" size="sm" data-testid="usage-sign-out" @click="onSignOut">
          Sign out
        </Button>
      </div>

      <div v-else data-testid="usage-usage-panel" class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto">
        <p v-if="loading" class="text-muted-foreground text-sm" role="status">Loading usage…</p>
        <p v-else-if="error" class="text-destructive text-sm" role="alert">{{ error }}</p>
        <dl v-else-if="usage" class="grid grid-cols-2 gap-3 text-sm">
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
      </div>
    </DialogContent>
  </Dialog>
</template>
