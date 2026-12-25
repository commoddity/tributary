<script setup lang="ts">
import { computed, ref } from 'vue'

import DownloadDialog from '@/components/DownloadDialog.vue'
import { isFileLink } from '@/lib/citation-display'

export type ResearchWorkItem = {
  title: string
  author?: string
  year?: number
  kind?: string
  url?: string
  why?: string
  score?: number
}

const props = defineProps<{
  work: ResearchWorkItem
  excluded: boolean
  pending: boolean
  disabled: boolean
  /** allowExclude shows the exclude control; suggestions in the chat plan hide it. */
  allowExclude?: boolean
}>()

const emit = defineEmits<{
  add: [title: string]
  remove: [title: string]
  exclude: [title: string]
}>()

const confirmDownload = ref(false)

/** outboundHref is the web URL for a work that links to a page (e.g. an article). */
const outboundHref = computed(() => {
  const url = (props.work.url ?? '').trim()
  if (url === '' || isFileLink(url)) return ''
  return url
})

/** downloadUrl is the file URL for a book, when the corpus records one. */
const downloadUrl = computed(() => {
  const url = (props.work.url ?? '').trim()
  if (url === '') return ''
  if (isFileLink(url)) return url
  return (props.work.kind ?? '').toLowerCase() === 'book' ? url : ''
})

/** isBook decides which affordance the title offers: a book downloads, an article opens. */
const isBook = computed(() => {
  const kind = (props.work.kind ?? '').toLowerCase()
  if (kind === 'book') return true
  if (kind !== '') return false
  return downloadUrl.value !== ''
})

function onTitleClick(event: MouseEvent) {
  if (props.disabled) {
    event.preventDefault()
    return
  }
  if (isBook.value) {
    event.preventDefault()
    confirmDownload.value = true
  }
}

/** onRowClick toggles focus unless the click landed on a control or link inside the card. */
function onRowClick(event: MouseEvent) {
  if (props.disabled && !props.pending) return
  const target = event.target as HTMLElement | null
  if (target?.closest('a, button')) return
  if (props.pending) emit('remove', props.work.title)
  else emit('add', props.work.title)
}

function downloadFile(url: string) {
  const a = document.createElement('a')
  a.href = url
  a.rel = 'noopener noreferrer'
  a.download = ''
  a.click()
}
</script>

<template>
  <li
    class="relative flex items-start justify-between gap-2 rounded-md border py-1.5 pr-2 transition-colors"
    :class="[
      props.disabled && !props.pending ? 'cursor-default' : 'cursor-pointer',
      props.excluded
        ? 'border-red-500/70 bg-red-100/80 pl-11 text-red-950 hover:bg-red-100 dark:border-red-500/60 dark:bg-red-950/50 dark:text-red-100 dark:hover:bg-red-950/60'
        : props.pending
          ? 'border-emerald-500/80 bg-emerald-100/80 pl-11 text-emerald-950 hover:bg-emerald-100/90 dark:border-emerald-500/60 dark:bg-emerald-950/50 dark:text-emerald-100 dark:hover:bg-emerald-950/60'
          : 'border-border/60 bg-muted/20 pl-2 text-muted-foreground hover:border-border hover:bg-muted/40',
    ]"
    data-testid="research-plan-expected-item"
    @click="onRowClick"
  >
    <span
      v-if="props.pending"
      aria-hidden="true"
      class="absolute top-0 bottom-0 left-0 flex w-9 items-center justify-center rounded-l-md border-r border-emerald-200/70 bg-emerald-50/60 text-emerald-700/80 dark:border-emerald-900/40 dark:bg-emerald-950/40 dark:text-emerald-300/80"
      data-testid="research-plan-expected-added-tab"
    >
      ✓
    </span>
    <span class="flex min-w-0 gap-1.5">
      <span v-if="!props.pending" aria-hidden="true" class="shrink-0">·</span>
      <span class="flex min-w-0 flex-col">
        <span class="min-w-0">
          <span
            v-if="outboundHref !== '' && !isBook && props.disabled"
            class="font-semibold underline underline-offset-2"
            :class="props.excluded ? 'line-through opacity-70' : 'opacity-70'"
            data-testid="research-plan-work-title-disabled"
          >{{ props.work.title }}</span>
          <a
            v-else-if="outboundHref !== '' && !isBook"
            :href="outboundHref"
            target="_blank"
            rel="noopener noreferrer"
            class="font-semibold underline underline-offset-2 transition-opacity hover:opacity-75"
            :class="props.excluded ? 'line-through opacity-70' : ''"
            data-testid="research-plan-work-title-link"
          >{{ props.work.title }}</a>
          <button
            v-else-if="isBook && downloadUrl !== ''"
            type="button"
            class="text-left font-semibold underline underline-offset-2 transition-opacity hover:opacity-75 disabled:pointer-events-none disabled:opacity-60"
            :class="props.excluded ? 'line-through opacity-70' : ''"
            :disabled="props.disabled"
            data-testid="research-plan-work-title-download"
            @click="onTitleClick"
          >{{ props.work.title }}</button>
          <span v-else class="italic" :class="props.excluded ? 'line-through opacity-70' : ''">{{
            props.work.title
          }}</span>
          <span
            v-if="props.excluded"
            class="ml-1 rounded bg-red-100 px-1 py-0.5 text-[0.65rem] font-medium text-red-900 dark:bg-red-900/60 dark:text-red-100"
          >
            Excluded
          </span>
        </span>
        <span
          v-if="props.work.author || props.work.year"
          class="text-muted-foreground mt-0.5 text-[0.68rem]"
          data-testid="research-plan-expected-meta"
        >
          <span v-if="props.work.author">{{ props.work.author }}</span>
          <span v-if="props.work.author && props.work.year">, </span>
          <span v-if="props.work.year">{{ props.work.year }}</span>
        </span>
        <span
          v-if="props.work.why"
          class="text-muted-foreground/90 mt-0.5 text-[0.68rem] leading-snug italic"
          data-testid="research-plan-work-why"
        >{{ props.work.why }}</span>
      </span>
    </span>
    <span class="flex shrink-0 items-center gap-1">
      <button
        type="button"
        class="inline-flex items-center gap-0.5 rounded border px-1.5 py-0.5 text-[0.68rem] leading-none transition-colors disabled:cursor-default disabled:opacity-50"
        :class="
          props.pending
            ? 'border-emerald-500/80 bg-emerald-100 text-emerald-900 dark:border-emerald-500/60 dark:bg-emerald-950/50 dark:text-emerald-100'
            : 'border-emerald-400 bg-emerald-100 text-emerald-900 hover:bg-emerald-200 dark:border-emerald-500/70 dark:bg-emerald-950/50 dark:text-emerald-100 dark:hover:bg-emerald-950/70'
        "
        :disabled="props.disabled && !props.pending"
        :aria-pressed="props.pending"
        :aria-label="
          props.pending
            ? `Remove ${props.work.title} from focus works`
            : `Add ${props.work.title} as a focus work`
        "
        data-testid="research-plan-expected-add"
        @click="props.pending ? emit('remove', props.work.title) : emit('add', props.work.title)"
      >
        {{ props.pending ? '✓ Focus' : '+ Focus' }}
      </button>
      <button
        v-if="props.allowExclude !== false"
        type="button"
        class="inline-flex items-center gap-0.5 rounded border px-1.5 py-0.5 text-[0.68rem] leading-none transition-colors disabled:cursor-default disabled:opacity-50"
        :class="
          props.excluded
            ? 'border-red-600 bg-red-200 font-medium text-red-950 dark:border-red-500 dark:bg-red-900/70 dark:text-red-50'
            : 'border-red-500/80 bg-red-100/80 text-red-900 hover:bg-red-200/80 dark:border-red-500/80 dark:bg-red-950/50 dark:text-red-100 dark:hover:bg-red-950/70'
        "
        :disabled="props.disabled"
        :aria-label="
          props.excluded
            ? `Unexclude ${props.work.title}`
            : `Exclude ${props.work.title} from the research`
        "
        data-testid="research-plan-expected-exclude"
        @click="emit('exclude', props.work.title)"
      >
        {{ props.excluded ? '✕ Excluded' : '− Exclude' }}
      </button>
    </span>
    <DownloadDialog
      :open="confirmDownload"
      :title="props.work.title"
      :authors="props.work.author"
      :url="downloadUrl"
      @update:open="confirmDownload = $event"
      @confirm="confirmDownload = false; downloadFile(downloadUrl)"
    />
  </li>
</template>
