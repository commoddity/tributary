<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import ThemeToggle from '@/components/ThemeToggle.vue'
import { Button } from '@/components/ui/button'
import { accountRoleLabel } from '@/lib/account-role'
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
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
}>(), {
  subject: '',
  email: undefined,
  permissions: () => [],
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

const usage = ref<UsageMe | null>(null)
const loading = ref(false)
const error = ref('')
const role = computed(() => accountRoleLabel(props.permissions ?? []))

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
    <DialogContent class="flex max-h-[min(88vh,40rem)] flex-col overflow-hidden sm:max-w-md" data-testid="usage-modal">
      <DialogHeader>
        <DialogTitle>Account</DialogTitle>
        <DialogDescription>Your settings and usage today.</DialogDescription>
      </DialogHeader>

      <div class="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto">
        <div class="flex flex-col gap-3">
          <p class="text-muted-foreground text-xs">Signed in as</p>
          <div class="flex items-center justify-between gap-3">
            <p class="truncate text-sm" data-testid="usage-subject">{{ identity }}</p>
            <span
              class="inline-flex shrink-0 items-center rounded-full border px-2 py-0.5 text-[11px] font-medium"
              :class="role === 'Admin'
                ? 'border-blue-500/70 bg-blue-500/10 text-blue-600 dark:text-blue-300'
                : 'border-amber-500/70 bg-amber-500/10 text-amber-800 dark:text-amber-200'"
              data-testid="usage-role"
            >{{ role }}</span>
          </div>
          <div class="flex items-center justify-between gap-3">
            <p class="text-sm">Theme</p>
            <ThemeToggle />
          </div>
        </div>

        <section class="flex flex-col gap-3" data-testid="usage-limits">
          <h2 class="text-sm font-medium" data-testid="usage-limits-heading">Usage and limits</h2>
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
        </section>

        <Button v-if="onSignOut" type="button" variant="outline" size="sm" data-testid="usage-sign-out" @click="onSignOut">
          Sign out
        </Button>
      </div>
    </DialogContent>
  </Dialog>
</template>
