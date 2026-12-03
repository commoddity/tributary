<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import ChatFilters from '@/components/ChatFilters.vue'
import CitedAnswer from '@/components/CitedAnswer.vue'
import ReaderPanel from '@/components/ReaderPanel.vue'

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
import { Shimmer } from '@/components/ai-elements/shimmer'
import { Suggestion, Suggestions } from '@/components/ai-elements/suggestion'
import { useChat } from '@/composables/useChat'
import { useSourcePane } from '@/composables/useSourcePane'
import { listFacets, type CitationPayload, type FacetsResponse } from '@/lib/api'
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
} = useChat()
const { location, open, close } = useSourcePane()

const facetKinds = ref<FacetsResponse['kinds']>([])
const facetSources = ref<FacetsResponse['sources']>([])
const selectedKinds = ref<string[]>([])
const selectedSources = ref<string[]>([])
const filtersError = ref('')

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

function conversationLabel(updatedAt: string, id: string) {
  const date = new Date(updatedAt)
  if (Number.isNaN(date.getTime())) {
    return id
  }
  return date.toLocaleString()
}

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

function onSubmit(payload: { text: string }) {
  if (streaming.value) {
    stop()
    return
  }
  ask(payload.text)
}

function copyAnswer(content: string) {
  void navigator.clipboard.writeText(content)
}
</script>

<template>
  <div class="flex min-h-0 flex-1">
    <aside aria-label="Conversations" class="flex w-64 flex-col gap-2 border-r p-3">
      <h2>Conversations</h2>
      <button type="button" @click="startNew">
        New conversation
      </button>
      <Loader v-if="listLoading" />
      <p v-if="listError" role="alert">
        {{ listError }}
      </p>
      <p v-if="!listLoading && conversations.length === 0">
        No conversations yet.
      </p>
      <button
        v-for="item in conversations"
        :key="item.id"
        type="button"
        @click="chooseConversation(item.id)"
      >
        {{ conversationLabel(item.updated_at, item.id) }}
      </button>
    </aside>
    <section class="flex min-w-0 flex-1 flex-col">
      <p v-if="loadError" role="alert">
        {{ loadError }}
      </p>
      <Conversation class="min-h-0 flex-1">
        <ConversationContent>
          <ConversationEmptyState v-if="messages.length === 0" title="Ask a question." description="">
            <p>Ask a question.</p>
            <Suggestions>
              <Suggestion suggestion="What subjects are in the corpus?" @click="ask" />
              <Suggestion suggestion="Which documents mention a place?" @click="ask" />
            </Suggestions>
          </ConversationEmptyState>
          <Message v-for="message in messages" :key="message.id || message.role + message.content" :from="message.role">
            <MessageContent v-if="message.role === 'user'">
              {{ message.content }}
            </MessageContent>
            <template v-else>
              <CitedAnswer
                v-if="message.content !== ''"
                :content="message.content"
                :citations="message.citations"
                @open="openSource"
              />
              <Shimmer v-else-if="message.streaming">
                {{ phaseWord(message.phase) }}
              </Shimmer>
              <MessageActions v-if="message.content !== ''">
                <button type="button" @click="copyAnswer(message.content)">
                  Copy
                </button>
              </MessageActions>
            </template>
          </Message>
        </ConversationContent>
      </Conversation>
      <PromptInput @submit="onSubmit">
        <PromptInputTextarea />
        <PromptInputFooter>
          <p v-if="filtersError" role="alert">
            {{ filtersError }}
          </p>
          <ChatFilters
            v-else
            :kinds="facetKinds"
            :sources="facetSources"
            :selected-kinds="selectedKinds"
            :selected-sources="selectedSources"
            @toggle-kind="toggleKind"
            @toggle-source="toggleSource"
          />
          <PromptInputSubmit :status="streaming ? 'streaming' : 'ready'" />
        </PromptInputFooter>
      </PromptInput>
    </section>
    <aside
      v-if="location"
      aria-label="Source"
      class="fixed inset-0 z-40 flex min-h-0 flex-col overflow-y-auto bg-background lg:static lg:inset-auto lg:z-auto lg:w-96 lg:shrink-0 lg:border-l"
    >
      <button type="button" @click="close()">Close</button>
      <ReaderPanel
        :document-id="location.documentId"
        :chunk-id="location.chunkId"
        :section-path="location.sectionPath"
        :char-start="location.charStart"
        :char-end="location.charEnd"
        :start-ms="location.startMs"
      />
    </aside>
  </div>
</template>
