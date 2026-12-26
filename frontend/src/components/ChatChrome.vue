<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
  ChartNoAxesColumnIcon,
  ChevronRightIcon,
  CirclePlusIcon,
  PanelLeftCloseIcon,
  PanelLeftOpenIcon,
  PanelRightCloseIcon,
  PanelRightOpenIcon,
  ShieldCheckIcon,
  Trash2Icon,
} from '@lucide/vue'

import ConfirmDialog from '@/components/ConfirmDialog.vue'
import DebugExportButton from '@/components/DebugExportButton.vue'
import SettingsMenu from '@/components/SettingsMenu.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import UsageModal from '@/components/UsageModal.vue'
import AdminModal from '@/components/AdminModal.vue'
import { branding } from '@/lib/branding'
import PanelResizer from '@/components/PanelResizer.vue'
import ReaderPanel from '@/components/ReaderPanelTabs.vue'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Loader } from '@/components/ai-elements/loader'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import type { ConversationSummary } from '@/lib/api'

type ReaderLocation = {
  documentId?: number | null
  chunkId?: number | null
  sectionPath?: string[]
  charStart?: number
  charEnd?: number
  startMs?: number
  endMs?: number
  claim?: string
} | null

const props = withDefaults(defineProps<{
  subject?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
  debugExportOn?: boolean
  leftCollapsed: boolean
  leftWidth: number
  rightWidth: number
  sourceOpen: boolean
  conversations: ConversationSummary[]
  listLoading: boolean
  listError: string
  conversationId?: string
  routeConversationId?: string
  usageOpen: boolean
  adminOpen: boolean
  readerLocation: ReaderLocation
  addTarget: 'setup' | 'plan' | 'continue' | ''
  addedTitles: string[]
  excludedTitles: string[]
  sidebarRelevanceQuery: string
}>(), {
  subject: undefined,
  permissions: () => [],
  onSignOut: undefined,
  debugExportOn: false,
  conversationId: '',
  routeConversationId: '',
})

const emit = defineEmits<{
  'update:leftCollapsed': [value: boolean]
  'update:usageOpen': [value: boolean]
  'update:adminOpen': [value: boolean]
  startNew: []
  toggleSource: []
  choose: [id: string]
  archive: [id: string, archived: boolean]
  remove: [id: string]
  resizeRight: [width: number]
  openDocument: [doc: { id: number }]
  addWork: [title: string, kind?: string]
  excludeWork: [title: string]
  removeWork: [title: string]
}>()

const isAdmin = computed(() => (props.permissions ?? []).includes('admin:manage'))
const rightCapsule = ref<HTMLElement | null>(null)
const rightCapsuleWidth = ref(0)
let rightCapsuleObserver: ResizeObserver | null = null
const leftCapsule = ref<HTMLElement | null>(null)
const leftCapsuleWidth = ref(0)
let leftCapsuleObserver: ResizeObserver | null = null

function measureRightCapsule() {
  const rect = rightCapsule.value?.getBoundingClientRect()
  if (rect && rect.width > 0) {
    rightCapsuleWidth.value = rect.width
  }
}

function measureLeftCapsule() {
  const rect = leftCapsule.value?.getBoundingClientRect()
  if (rect && rect.width > 0) {
    leftCapsuleWidth.value = rect.width
  }
}

const debugLeft = computed(() => {
  const base = props.leftCollapsed
    ? 'calc(2.75rem + 1rem)'
    : `calc(min(${props.leftWidth}px, 100vw) + 0.5rem)`
  const width = leftCapsuleWidth.value > 0 ? leftCapsuleWidth.value : 84
  return `calc(${base} + ${width}px + 0.25rem)`
})

function conversationBucket(updatedAt: string, startToday: number) {
  const date = new Date(updatedAt)
  if (Number.isNaN(date.getTime())) {
    return 4
  }
  const start = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
  const days = Math.round((startToday - start) / 86400000)
  if (days <= 0) {
    return 0
  }
  if (days === 1) {
    return 1
  }
  if (days <= 7) {
    return 2
  }
  if (days <= 30) {
    return 3
  }
  return 4
}

function conversationLabel(item: ConversationSummary) {
  const title = item.title?.trim()
  if (title) {
    return title
  }
  const date = new Date(item.updated_at)
  if (Number.isNaN(date.getTime())) {
    return item.id
  }
  return date.toLocaleString()
}

const conversationGroups = computed(() => {
  const now = new Date()
  const startToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
  const buckets = [
    { label: 'Today', items: [] as ConversationSummary[] },
    { label: 'Yesterday', items: [] as ConversationSummary[] },
    { label: '7 days', items: [] as ConversationSummary[] },
    { label: '30 days', items: [] as ConversationSummary[] },
    { label: 'Older', items: [] as ConversationSummary[] },
  ]
  for (const item of props.conversations) {
    if (item.archived) {
      continue
    }
    buckets[conversationBucket(item.updated_at, startToday)]?.items.push(item)
  }
  return buckets.filter((bucket) => bucket.items.length > 0)
})

const archivedConversations = computed(() => props.conversations.filter((item) => item.archived))
const archivedOpen = ref(false)
const pendingDelete = ref<ConversationSummary | null>(null)

onMounted(() => {
  measureRightCapsule()
  measureLeftCapsule()
  if (typeof ResizeObserver !== 'undefined') {
    rightCapsuleObserver = new ResizeObserver(() => measureRightCapsule())
    if (rightCapsule.value) rightCapsuleObserver.observe(rightCapsule.value)
    leftCapsuleObserver = new ResizeObserver(() => measureLeftCapsule())
    if (leftCapsule.value) leftCapsuleObserver.observe(leftCapsule.value)
  }
})

onBeforeUnmount(() => {
  rightCapsuleObserver?.disconnect()
  leftCapsuleObserver?.disconnect()
})
</script>

<template>
  <div class="relative flex min-h-0 flex-1">
    <router-link
      v-if="!leftCollapsed"
      to="/"
      class="fixed top-2 left-0 z-40 inline-flex h-10 items-center justify-center transition-[width] duration-300 ease-out motion-reduce:transition-none"
      :style="{ width: `min(${leftWidth}px, 100vw)` }"
      aria-label="Tributary"
      data-testid="brand-wide"
    >
      <img :src="branding.full" alt="" class="h-[1.875rem] w-auto max-w-full px-3 brightness-0 dark:invert" />
    </router-link>
    <button
      v-else
      type="button"
      class="fixed top-2 left-2 z-40 inline-flex size-11 shrink-0 items-center justify-center rounded-full pl-1"
      aria-label="Show conversations"
      :aria-expanded="false"
      data-testid="brand-icon"
      @click="emit('update:leftCollapsed', false)"
    >
      <img
        :src="branding.icon"
        alt=""
        class="size-[1.875rem] shrink-0 object-contain brightness-0 dark:invert"
      />
    </button>
    <div
      ref="leftCapsule"
      class="bg-background fixed top-2 z-40 flex items-center gap-1 rounded-full border px-1.5 py-1 shadow-sm transition-[left] duration-300 ease-out motion-reduce:transition-none"
      :style="{ left: leftCollapsed ? 'calc(2.75rem + 1rem)' : `calc(min(${leftWidth}px, 100vw) + 0.5rem)` }"
      data-testid="app-chrome-left"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-muted inline-flex size-8 items-center justify-center rounded-full"
              aria-label="New chat"
              data-testid="new-chat-capsule"
              @click="emit('startNew')"
            >
              <CirclePlusIcon aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">New chat</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-muted inline-flex size-8 items-center justify-center rounded-full"
              :aria-label="leftCollapsed ? 'Show conversations' : 'Hide conversations'"
              :aria-expanded="!leftCollapsed"
              data-testid="sidebar-toggle"
              @click="emit('update:leftCollapsed', !leftCollapsed)"
            >
              <PanelLeftOpenIcon v-if="leftCollapsed" aria-hidden="true" class="size-4" />
              <PanelLeftCloseIcon v-else aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">
            {{ leftCollapsed ? 'Show conversations' : 'Hide conversations' }}
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      ref="rightCapsule"
      class="bg-background fixed top-2 z-40 flex items-center gap-1 rounded-full border px-1.5 py-1 shadow-sm transition-[right] duration-300 ease-out motion-reduce:transition-none"
      :style="{ right: `calc(0.5rem + ${sourceOpen ? `min(${rightWidth}px, 100vw)` : '0px'})` }"
      data-testid="app-chrome-right"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-muted inline-flex size-8 items-center justify-center rounded-full"
              :aria-label="sourceOpen ? 'Hide source panel' : 'Show source panel'"
              :aria-expanded="sourceOpen"
              data-testid="source-toggle"
              @click="emit('toggleSource')"
            >
              <PanelRightCloseIcon v-if="sourceOpen" aria-hidden="true" class="size-4" />
              <PanelRightOpenIcon v-else aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">
            {{ sourceOpen ? 'Hide source panel' : 'Show source panel' }}
          </TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex">
              <ThemeToggle />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Toggle light and dark theme</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex">
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label="Usage"
                data-testid="usage-open"
                @click="emit('update:usageOpen', true)"
              >
                <ChartNoAxesColumnIcon aria-hidden="true" />
              </Button>
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Usage and limits</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex">
              <SettingsMenu
                v-if="subject"
                :subject="subject"
                :permissions="permissions"
                :on-sign-out="onSignOut"
                @open-admin="emit('update:adminOpen', true)"
              />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Settings</TooltipContent>
        </Tooltip>
        <Tooltip v-if="isAdmin">
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-blue-500/25 inline-flex size-8 items-center justify-center rounded-full bg-blue-500/15 text-blue-600 dark:bg-blue-400/20 dark:text-blue-300"
              aria-label="Admin"
              data-testid="admin-open"
              @click="emit('update:adminOpen', true)"
            >
              <ShieldCheckIcon aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">Admin</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      v-if="debugExportOn"
      class="bg-stop/80 fixed top-2 z-40 flex h-[2.625rem] items-center rounded-full shadow-sm backdrop-blur-sm transition-[left] duration-300 ease-out motion-reduce:transition-none"
      :style="{ left: debugLeft }"
      data-testid="app-chrome-debug"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex h-full">
              <DebugExportButton :conversation-id="routeConversationId" />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Export debug bundle</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      class="relative min-h-0 shrink-0 overflow-hidden transition-[width] duration-300 ease-out motion-reduce:transition-none"
      :class="leftCollapsed ? '' : 'border-r'"
      :style="{ width: leftCollapsed ? '0px' : `${leftWidth}px` }"
      data-testid="sidebar-slot"
    >
      <aside
        v-if="!leftCollapsed"
        aria-label="Conversations"
        class="bg-sidebar text-sidebar-foreground flex h-full min-h-0 flex-col gap-3 overflow-y-auto p-3"
        :style="{ width: `${leftWidth}px` }"
        data-testid="sidebar-panel"
      >
        <div class="h-8 shrink-0" aria-hidden="true" />
        <div class="mx-3 h-px shrink-0 bg-gradient-to-r from-transparent via-border to-transparent" aria-hidden="true" />
        <Button type="button" variant="secondary" class="w-full justify-center rounded-full" @click="emit('startNew')">
          <CirclePlusIcon aria-hidden="true" class="size-4" />
          New chat
        </Button>
        <Loader v-if="listLoading" />
      <p v-if="listError" role="alert" class="text-destructive text-sm">
        {{ listError }}
      </p>
      <p v-if="!listLoading && conversations.length === 0" class="text-muted-foreground text-sm">
        No conversations yet.
      </p>
      <div v-for="group in conversationGroups" :key="group.label" class="flex flex-col gap-1">
        <p class="text-muted-foreground px-2 text-xs">{{ group.label }}</p>
        <div v-for="item in group.items" :key="item.id" class="group/row relative">
          <TooltipProvider :ignore-non-keyboard-focus="true">
            <Tooltip>
              <TooltipTrigger as-child>
                <button
                  type="button"
                  class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm"
                  :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
                  :title="conversationLabel(item)"
                  @click="emit('choose', item.id)"
                >
                  {{ conversationLabel(item) }}
                </button>
              </TooltipTrigger>
              <TooltipContent side="right" class="max-w-xs whitespace-normal">{{ conversationLabel(item) }}</TooltipContent>
            </Tooltip>
          </TooltipProvider>
          <div class="absolute inset-y-0 right-1 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 focus-within:opacity-100">
            <button
              type="button"
              class="hover:bg-sidebar-accent rounded p-1"
              :aria-label="`Archive ${conversationLabel(item)}`"
              title="Archive"
              @click.stop="emit('archive', item.id, true)"
            >
              <ArchiveIcon class="size-4" />
            </button>
            <button
              type="button"
              class="hover:bg-destructive/10 text-destructive rounded p-1"
              :aria-label="`Delete ${conversationLabel(item)}`"
              title="Delete"
              @click.stop="pendingDelete = item"
            >
              <Trash2Icon class="size-4" />
            </button>
          </div>
        </div>
      </div>
      <Collapsible v-if="archivedConversations.length > 0" v-model:open="archivedOpen" class="mt-2">
        <CollapsibleTrigger class="text-muted-foreground hover:text-foreground flex w-full items-center gap-1 px-2 text-xs data-[state=open]:[&>svg]:rotate-180">
          <ChevronRightIcon class="size-3.5 transition-transform" />
          Archived ({{ archivedConversations.length }})
        </CollapsibleTrigger>
        <CollapsibleContent>
          <div class="mt-1 flex flex-col gap-1">
            <div v-for="item in archivedConversations" :key="item.id" class="group/row relative">
              <TooltipProvider :ignore-non-keyboard-focus="true">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm opacity-70"
                      :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
                      :title="conversationLabel(item)"
                      @click="emit('choose', item.id)"
                    >
                      {{ conversationLabel(item) }}
                    </button>
                  </TooltipTrigger>
                  <TooltipContent side="right" class="max-w-xs whitespace-normal">{{ conversationLabel(item) }}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
              <div class="absolute inset-y-0 right-1 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 focus-within:opacity-100">
                <button
                  type="button"
                  class="hover:bg-sidebar-accent rounded p-1"
                  :aria-label="`Restore ${conversationLabel(item)}`"
                  title="Restore"
                  @click.stop="emit('archive', item.id, false)"
                >
                  <ArchiveRestoreIcon class="size-4" />
                </button>
                <button
                  type="button"
                  class="hover:bg-destructive/10 text-destructive rounded p-1"
                  :aria-label="`Delete ${conversationLabel(item)}`"
                  title="Delete"
                  @click.stop="pendingDelete = item"
                >
                  <Trash2Icon class="size-4" />
                </button>
              </div>
            </div>
          </div>
        </CollapsibleContent>
      </Collapsible>
      </aside>
    </div>
    <slot />
    <UsageModal
      :open="usageOpen"
      :subject="subject"
      :on-sign-out="onSignOut"
      @update:open="emit('update:usageOpen', $event)"
    />
    <AdminModal :open="adminOpen" @update:open="emit('update:adminOpen', $event)" />
    <ConfirmDialog
      :open="pendingDelete !== null"
      :title="pendingDelete ? `Delete ${conversationLabel(pendingDelete)}?` : 'Delete conversation?'"
      description="The conversation and its messages will be removed permanently. This cannot be undone."
      confirm-label="Delete"
      cancel-label="Cancel"
      destructive
      testid="chat-delete-dialog"
      confirm-testid="chat-delete-confirm"
      cancel-testid="chat-delete-cancel"
      @update:open="pendingDelete = $event ? pendingDelete : null"
      @confirm="pendingDelete && emit('remove', pendingDelete.id); pendingDelete = null"
      @cancel="pendingDelete = null"
    />
    <PanelResizer
      v-if="sourceOpen"
      side="right"
      :width="rightWidth"
      @resize="(w) => emit('resizeRight', w)"
      @resize-end="(w) => emit('resizeRight', w)"
    />
    <div
      class="relative h-full min-h-0 shrink-0 overflow-hidden transition-[width] duration-300 ease-out motion-reduce:transition-none"
      :style="{ width: sourceOpen ? `min(${rightWidth}px, 100vw)` : '0px' }"
      data-testid="source-slot"
    >
      <aside
        v-if="sourceOpen"
        aria-label="Source"
        class="bg-background fixed inset-y-0 right-0 z-30 flex h-full w-full max-w-md min-h-0 flex-col border-l shadow-xl lg:static lg:inset-auto lg:z-auto lg:max-w-none lg:shrink-0 lg:shadow-none"
        :style="{ width: `min(${rightWidth}px, 100vw)` }"
        data-testid="source-panel"
      >
        <div class="flex min-h-0 flex-1 flex-col">
          <ReaderPanel
            :document-id="readerLocation?.documentId ?? null"
            :chunk-id="readerLocation?.chunkId ?? null"
            :section-path="readerLocation?.sectionPath ?? []"
            :char-start="readerLocation?.charStart"
            :char-end="readerLocation?.charEnd"
            :start-ms="readerLocation?.startMs"
            :claim="readerLocation?.claim"
            :add-target="addTarget"
            :added-titles="addedTitles"
            :excluded-titles="excludedTitles"
            :relevance-query="sidebarRelevanceQuery"
            @open-document="emit('openDocument', $event)"
            @add-work="(title, kind) => emit('addWork', title, kind)"
            @exclude-work="emit('excludeWork', $event)"
            @remove-work="emit('removeWork', $event)"
          />
        </div>
      </aside>
    </div>
  </div>
</template>
