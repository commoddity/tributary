<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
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
import UsageModal from '@/components/UsageModal.vue'
import AdminModal from '@/components/AdminModal.vue'
import {
  LEFT_CAPSULE,
  RIGHT_CAPSULE,
  chatColumnPads,
} from '@/composables/usePanelLayout'
import { branding } from '@/lib/branding'
import ReaderPanel from '@/components/ReaderPanelTabs.vue'
import ReaderFullscreen from '@/components/ReaderFullscreen.vue'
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
  email?: string
  /** isAdmin decides whether the admin shield is rendered at all. */
  isAdmin?: boolean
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
  email: undefined,
  isAdmin: undefined,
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
  openDocument: [doc: { id: number }]
  addWork: [title: string, kind?: string]
  excludeWork: [title: string]
  removeWork: [title: string]
}>()

const isAdmin = computed(() => props.isAdmin ?? (props.permissions ?? []).includes('admin:manage'))
const rightCapsule = ref<HTMLElement | null>(null)
const rightCapsuleWidth = ref(RIGHT_CAPSULE)
const rightCapsuleHeight = ref(40)
let rightCapsuleObserver: ResizeObserver | null = null
const leftCapsule = ref<HTMLElement | null>(null)
const leftCapsuleWidth = ref(LEFT_CAPSULE)
const leftCapsuleHeight = ref(40)
let leftCapsuleObserver: ResizeObserver | null = null

function measureRightCapsule() {
  const rect = rightCapsule.value?.getBoundingClientRect()
  if (rect && rect.width > 0) {
    rightCapsuleWidth.value = rect.width
    rightCapsuleHeight.value = rect.height
  }
}

function measureLeftCapsule() {
  const rect = leftCapsule.value?.getBoundingClientRect()
  if (rect && rect.width > 0) {
    leftCapsuleWidth.value = rect.width
    leftCapsuleHeight.value = rect.height
  }
}

const chatColumnPad = computed(() => chatColumnPads({
  leftCollapsed: props.leftCollapsed,
  leftCapsuleWidth: leftCapsuleWidth.value,
  rightCapsuleWidth: rightCapsuleWidth.value,
}))

const leftCapsuleLeft = computed(() =>
  props.leftCollapsed
    ? 'calc(2.75rem + 1rem)'
    : `calc(min(${props.leftWidth}px, 100vw) + 0.5rem)`,
)

const rightCapsuleRight = computed(() =>
  `calc(0.5rem + ${props.sourceOpen ? `min(${props.rightWidth}px, 100vw)` : '0px'})`,
)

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
    <button
      type="button"
      class="fixed top-2 left-0 z-40 inline-flex h-10 items-center justify-center overflow-hidden transition-[width,opacity] duration-500 ease-in-out motion-reduce:transition-none"
      :class="leftCollapsed ? 'pointer-events-none opacity-0' : 'opacity-100'"
      :style="{ width: leftCollapsed ? '0px' : `min(${leftWidth}px, 100vw)` }"
      :aria-hidden="leftCollapsed ? true : undefined"
      :tabindex="leftCollapsed ? -1 : undefined"
      aria-label="Hide conversations"
      data-testid="brand-wide"
      @click="emit('update:leftCollapsed', true)"
    >
      <img :src="branding.full" alt="" class="h-[1.875rem] w-auto max-w-full px-3 brightness-0 dark:invert" />
    </button>
    <button
      type="button"
      class="fixed top-2 left-2 z-40 inline-flex size-11 shrink-0 items-center justify-center rounded-full pl-1 transition-opacity duration-500 ease-in-out motion-reduce:transition-none"
      :class="leftCollapsed ? 'opacity-100' : 'pointer-events-none opacity-0'"
      aria-label="Show conversations"
      :aria-expanded="false"
      :aria-hidden="leftCollapsed ? undefined : true"
      :tabindex="leftCollapsed ? 0 : -1"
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
      class="bg-background fixed top-2 z-40 flex items-center gap-1 rounded-full border px-1.5 py-1 shadow-sm transition-[left] duration-500 ease-in-out motion-reduce:transition-none"
      :style="{ left: leftCapsuleLeft }"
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
      class="bg-background fixed top-2 z-40 flex items-center gap-1 rounded-full border px-1.5 py-1 shadow-sm transition-[right] duration-500 ease-in-out motion-reduce:transition-none"
      :style="{ right: rightCapsuleRight }"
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
              <SettingsMenu
                v-if="subject"
                :disabled="!subject"
                @open-account="emit('update:usageOpen', true)"
              />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Settings</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      v-if="isAdmin"
      class="fixed bottom-2 z-40 flex items-center rounded-full border border-blue-500/70 bg-blue-500/10 shadow-sm backdrop-blur-sm transition-[right] duration-500 ease-in-out motion-reduce:transition-none"
      :style="{
        right: rightCapsuleRight,
        width: `${rightCapsuleWidth}px`,
        height: `${rightCapsuleHeight}px`,
      }"
      data-testid="app-chrome-admin"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="inline-flex h-full w-full items-center justify-center gap-1.5 rounded-full px-3 text-xs font-medium tracking-wide text-blue-600 hover:bg-blue-500/15 dark:text-blue-300"
              aria-label="Admin view"
              data-testid="admin-open"
              @click="emit('update:adminOpen', true)"
            >
              <ShieldCheckIcon aria-hidden="true" class="size-3.5" />
              ADMIN
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">Admin view</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      v-if="debugExportOn"
      class="fixed bottom-2 z-40 flex items-center rounded-full border border-stop/70 bg-stop/10 shadow-sm backdrop-blur-sm transition-[left] duration-500 ease-in-out motion-reduce:transition-none"
      :style="{
        left: leftCapsuleLeft,
        width: `${leftCapsuleWidth}px`,
        height: `${leftCapsuleHeight}px`,
      }"
      data-testid="app-chrome-debug"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex h-full w-full">
              <DebugExportButton :conversation-id="routeConversationId" />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Export debug bundle</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      class="relative min-h-0 shrink-0 overflow-hidden transition-[width] duration-500 ease-in-out motion-reduce:transition-none"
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
    <div
      class="flex min-h-0 min-w-0 flex-1 flex-col transition-[padding] duration-500 ease-in-out motion-reduce:transition-none"
      :style="{ paddingLeft: `${chatColumnPad.left}px`, paddingRight: `${chatColumnPad.right}px` }"
      data-testid="chat-column"
    >
      <slot />
    </div>
    <ReaderFullscreen />
    <UsageModal
      :open="usageOpen"
      :email="email"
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
    <div
      class="relative h-full min-h-0 shrink-0 overflow-hidden transition-[width] duration-500 ease-in-out motion-reduce:transition-none"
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
