<script setup lang="ts">
import { computed } from 'vue'

import type { CitationPayload } from '@/lib/api'
import type { CitedWork } from '@/lib/citation-display'
import { kindBadgeClass, kindName } from '@/lib/kind-label'
import { formatDate } from '@/lib/citation-display'

const props = defineProps<{
  work: CitedWork
}>()

const emit = defineEmits<{
  open: [citation: CitationPayload]
}>()

const first = computed<CitationPayload | undefined>(() => props.work.citations[0])

const kind = computed(() => (first.value?.kind ?? '').trim())
const badge = computed(() => (kind.value === '' ? '' : kindName(kind.value)))
const publication = computed(() => (first.value?.source_name ?? '').trim())
const date = computed(() => formatDate(first.value?.published_at))

function activate() {
  if (first.value !== undefined) {
    emit('open', first.value)
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    activate()
  }
}
</script>

<template>
  <div
    role="button"
    tabindex="0"
    class="bg-background hover:border-foreground/40 focus-visible:ring-ring/50 flex min-w-0 cursor-pointer flex-col gap-1 rounded-md border p-2 text-left transition-colors focus-visible:ring-2 focus-visible:outline-none"
    data-testid="work-card"
    @click="activate"
    @keydown="onKeydown"
  >
    <div class="flex min-w-0 items-start gap-1.5" data-work-row="title">
      <span
        v-if="badge"
        class="inline-flex shrink-0 items-center rounded-full border px-1.5 py-0.5 text-[0.65rem] leading-none font-medium"
        :class="kindBadgeClass(kind)"
        data-testid="work-card-kind"
      >{{ badge }}</span>
      <span class="min-w-0 flex-1 truncate text-sm leading-snug font-medium">{{ work.title }}</span>
    </div>
    <p
      v-if="work.byline"
      class="text-muted-foreground truncate text-xs"
      data-work-row="byline"
    >{{ work.byline }}</p>
    <p
      v-if="publication || date"
      class="text-muted-foreground truncate text-xs"
      data-work-row="publication"
    >
      <span v-if="publication">{{ publication }}</span>
      <span v-if="publication && date" aria-hidden="true"> · </span>
      <span v-if="date">{{ date }}</span>
    </p>
    <div
      class="mt-0.5 flex flex-wrap items-center gap-1"
      data-work-row="passages"
      @click.stop
      @keydown.stop
    >
      <slot name="passages" />
    </div>
  </div>
</template>
