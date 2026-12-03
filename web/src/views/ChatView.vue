<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArchiveIcon, ArchiveRestoreIcon, ChevronRightIcon, Trash2Icon } from '@lucide/vue'

import ChatFilters from '@/components/ChatFilters.vue'
import CitedAnswer from '@/components/CitedAnswer.vue'
import ReaderPanel from '@/components/ReaderPanel.vue'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'

import {
  Conversation,
  ConversationContent,
  ConversationEmptyState,
} from '@/components/ai-elements/conversation'
import { Loader } from '@/components/ai-elements/loader'
import {
  Message,
  MessageActions,
  MessageContent,
} from '@/components/ai-elements/message'
import {
  PromptInput,
  PromptInputFooter,
  PromptInputSubmit,
  PromptInputTextarea,
} from '@/components/ai-elements/prompt-input'
import { Suggestion, Suggestions } from '@/components/ai-elements/suggestion'
import { useChat } from '@/composables/useChat'
import { useSourcePane } from '@/composables/useSourcePane'
import { listFacets, APIError, type CitationPayload, type ConversationSummary, type FacetsResponse } from '@/lib/api'
import { sourceHref } from '@/lib/reader-url'

const route = useRoute()
const router = useRouter()
const {
  messages,
  conversationId,
  streaming,
  conversations,
  listLoading,
  listError,
  loadError,
  refreshConversations,
  loadConversation,
  send,
  stop,
  newConversation,
  archiveConversation,
  removeConversation,
} = useChat()
const { location, open, close } = useSourcePane()

const facetKinds = ref<FacetsResponse['kinds']>([])
const facetSources = ref<FacetsResponse['sources']>([])
const selectedKinds = ref<string[]>([])
const selectedSources = ref<string[]>([])
const filtersError = ref('')
const filtersOpen = ref(false)

onMounted(() => {
  void refreshConversations()
  void loadFacets()
})

async function loadFacets() {
  try {
    const facets = await listFacets()
    facetKinds.value = facets.kinds
    facetSources.value = facets.sources
    filtersError.value = ''
  } catch {
    filtersError.value = 'Could not load filters'
  }
}

function toggleValue(list: string[], value: string) {
  return list.includes(value) ? list.filter((item) => item !== value) : [...list, value]
}

function toggleKind(kind: string) {
  selectedKinds.value = toggleValue(selectedKinds.value, kind)
}

function toggleSource(id: string) {
  selectedSources.value = toggleValue(selectedSources.value, id)
}

function sourceChipLabel(id: string) {
  const source = facetSources.value.find((item) => item.id === id)
  const name = source?.name.trim() ?? ''
  return name === '' ? id : name
}

function openSource(citation: CitationPayload) {
  const href = sourceHref(citation)
  if (href !== null) {
    open(href)
  }
}

function ask(text: string) {
  void send(text, { kinds: selectedKinds.value, sources: selectedSources.value })
}

watch(
  () => route.query.conversation_id,
  (id) => {
    if (typeof id === 'string' && id !== '' && id !== conversationId.value && !streaming.value) {
      void loadConversation(id)
    }
  },
  { immediate: true },
)

watch(conversationId, (id) => {
  if (id === '' || id === route.query.conversation_id) {
    return
  }
  void router.replace({ path: '/', query: { conversation_id: id } })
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
  for (const item of conversations.value) {
    if (item.archived) {
      continue
    }
    buckets[conversationBucket(item.updated_at, startToday)]?.items.push(item)
  }
  return buckets.filter((bucket) => bucket.items.length > 0)
})

const archivedConversations = computed(() => conversations.value.filter((item) => item.archived))

const archivedOpen = ref(false)

function phaseWord(phase: string) {
  if (phase === 'searching') {
    return 'Searching'
  }
  if (phase === 'reading') {
    return 'Reading'
  }
  if (phase === 'writing') {
    return 'Writing'
  }
  return 'Waiting'
}

function chooseConversation(id: string) {
  if (streaming.value) {
    return
  }
  void router.push({ path: '/', query: { conversation_id: id } })
}

function startNew() {
  newConversation()
  void router.replace({ path: '/', query: {} })
}

async function toggleArchive(id: string, archived: boolean) {
  try {
    await archiveConversation(id, archived)
    if (archived && conversationId.value === id) {
      void router.replace({ path: '/', query: {} })
    }
    await refreshConversations()
  } catch (err) {
    listError.value = err instanceof APIError ? err.message : 'Could not update the conversation'
  }
}

async function removeChat(id: string) {
  try {
    await removeConversation(id)
    if (conversationId.value === id) {
      void router.replace({ path: '/', query: {} })
    }
    await refreshConversations()
  } catch (err) {
    listError.value = err instanceof APIError ? err.message : 'Could not delete the conversation'
  }
}

function onSubmit(payload: { text: string }) {
  if (streaming.value) {
    stop()
    return
  }
  ask(payload.text)
}

function copyAnswer(content: string, citations: CitationPayload[]) {
  const titles = citations.map((item) => item.title?.trim() ?? '').filter((title) => title !== '')
  const text = titles.length === 0 ? content : `${content}\n\nSources\n${titles.join('\n')}`
  void navigator.clipboard.writeText(text)
}

function answerError(message: string) {
  if (message === 'answer failed' || message === 'answer_failed') {
    return 'The answer failed.'
  }
  return message
}
</script>

<template>
  <div class="flex min-h-0 flex-1">
    <aside aria-label="Conversations" class="bg-sidebar text-sidebar-foreground flex w-64 shrink-0 flex-col gap-3 border-r p-3">
      <Button type="button" variant="secondary" class="w-full justify-start rounded-full" @click="startNew">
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
          <button
            type="button"
            class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm"
            :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
            @click="chooseConversation(item.id)"
          >
            {{ conversationLabel(item) }}
          </button>
          <div class="absolute inset-y-0 right-1 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 focus-within:opacity-100">
            <button
              type="button"
              class="hover:bg-sidebar-accent rounded p-1"
              :aria-label="`Archive ${conversationLabel(item)}`"
              title="Archive"
              @click.stop="toggleArchive(item.id, true)"
            >
              <ArchiveIcon class="size-4" />
            </button>
            <button
              type="button"
              class="hover:bg-destructive/10 text-destructive rounded p-1"
              :aria-label="`Delete ${conversationLabel(item)}`"
              title="Delete"
              @click.stop="removeChat(item.id)"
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
              <button
                type="button"
                class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm opacity-70"
                :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
                @click="chooseConversation(item.id)"
              >
                {{ conversationLabel(item) }}
              </button>
              <div class="absolute inset-y-0 right-1 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 focus-within:opacity-100">
                <button
                  type="button"
                  class="hover:bg-sidebar-accent rounded p-1"
                  :aria-label="`Restore ${conversationLabel(item)}`"
                  title="Restore"
                  @click.stop="toggleArchive(item.id, false)"
                >
                  <ArchiveRestoreIcon class="size-4" />
                </button>
                <button
                  type="button"
                  class="hover:bg-destructive/10 text-destructive rounded p-1"
                  :aria-label="`Delete ${conversationLabel(item)}`"
                  title="Delete"
                  @click.stop="removeChat(item.id)"
                >
                  <Trash2Icon class="size-4" />
                </button>
              </div>
            </div>
          </div>
        </CollapsibleContent>
      </Collapsible>
    </aside>
    <section class="flex min-w-0 flex-1 flex-col">
      <p v-if="loadError" role="alert" class="text-destructive px-4 pt-3 text-sm">
        {{ loadError }}
      </p>
      <Conversation class="min-h-0 flex-1">
        <ConversationContent class="mx-auto w-full max-w-3xl">
          <ConversationEmptyState v-if="messages.length === 0" title="Ask a question." description="">
            <p class="text-lg">Ask a question.</p>
            <Suggestions class="justify-center">
              <Suggestion suggestion="What subjects are in the corpus?" @click="ask" />
              <Suggestion suggestion="Which documents mention a place?" @click="ask" />
            </Suggestions>
          </ConversationEmptyState>
          <Message v-for="message in messages" :key="message.id || message.role + message.content" :from="message.role">
            <MessageContent v-if="message.role === 'user'">
              {{ message.content }}
            </MessageContent>
            <div v-else class="flex min-w-0 flex-1 flex-col gap-2">
              <p v-if="message.streaming && message.content === ''" role="status" class="text-muted-foreground text-sm">
                {{ phaseWord(message.phase) }}
              </p>
              <CitedAnswer
                v-if="message.content !== ''"
                :content="message.content"
                :citations="message.citations"
                @open="openSource"
              />
              <p v-if="message.error !== '' && !message.streaming" role="alert" class="text-destructive text-sm">
                {{ answerError(message.error) }}
              </p>
              <MessageActions v-if="message.content !== ''">
                <Button type="button" variant="ghost" size="sm" @click="copyAnswer(message.content, message.citations)">
                  Copy
                </Button>
              </MessageActions>
            </div>
          </Message>
        </ConversationContent>
      </Conversation>
      <div class="mx-auto w-full max-w-3xl px-4 pb-4">
        <PromptInput @submit="onSubmit">
          <PromptInputTextarea />
          <PromptInputFooter>
            <div class="flex min-w-0 flex-1 flex-col gap-2">
              <p v-if="filtersError" role="alert" class="text-destructive text-sm">
                {{ filtersError }}
              </p>
              <div v-else class="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  class="hover:bg-muted flex items-center gap-1 rounded-full border px-3 py-1 text-sm"
                  :aria-expanded="filtersOpen"
                  @click="filtersOpen = !filtersOpen"
                >
                  Filters
                  <ChevronRightIcon class="size-3.5 transition-transform" :class="filtersOpen ? 'rotate-90' : ''" />
                </button>
                <button
                  v-for="kind in selectedKinds"
                  :key="kind"
                  type="button"
                  class="hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                  @click="toggleKind(kind)"
                >
                  {{ kind }}
                </button>
                <button
                  v-for="id in selectedSources"
                  :key="id"
                  type="button"
                  class="hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
                  @click="toggleSource(id)"
                >
                  {{ sourceChipLabel(id) }}
                </button>
              </div>
              <ChatFilters
                v-if="filtersOpen && !filtersError"
                :kinds="facetKinds"
                :sources="facetSources"
                :selected-kinds="selectedKinds"
                :selected-sources="selectedSources"
                @toggle-kind="toggleKind"
                @toggle-source="toggleSource"
              />
            </div>
            <PromptInputSubmit :status="streaming ? 'streaming' : 'ready'" />
          </PromptInputFooter>
        </PromptInput>
      </div>
    </section>
    <aside
      v-if="location"
      aria-label="Source"
      class="bg-background fixed inset-y-0 right-0 z-40 flex w-full max-w-md min-h-0 flex-col border-l shadow-xl lg:static lg:inset-auto lg:z-auto lg:w-96 lg:max-w-none lg:shrink-0 lg:shadow-none"
    >
      <div class="flex items-center justify-between gap-2 border-b px-4 py-2">
        <p class="text-sm font-medium">Source</p>
        <button type="button" class="hover:bg-muted rounded-md px-2 py-1 text-sm" @click="close()">Close</button>
      </div>
      <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 py-3">
        <ReaderPanel
          :document-id="location.documentId"
          :chunk-id="location.chunkId"
          :section-path="location.sectionPath"
          :char-start="location.charStart"
          :char-end="location.charEnd"
          :start-ms="location.startMs"
        />
      </div>
    </aside>
  </div>
</template>
