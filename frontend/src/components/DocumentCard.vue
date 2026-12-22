<script setup lang="ts">
import { computed } from 'vue'
import { Trash2Icon } from '@lucide/vue'

import ExternalLinkButton from '@/components/ExternalLinkButton.vue'
import FavouriteStar from '@/components/FavouriteStar.vue'
import { formatDate } from '@/lib/citation-display'
import { useFavourites } from '@/composables/useFavourites'
import type { BrowseDocument } from '@/lib/api'

const props = withDefaults(
  defineProps<{
    document: BrowseDocument
    /** removable shows the delete control, used by the favourites tab. */
    removable?: boolean
    /** canAdd shows the + control that stages this work into the active context. */
    canAdd?: boolean
    /** added marks a work already staged in the active context. */
    added?: boolean
  }>(),
  { removable: false, canAdd: false, added: false },
)

const emit = defineEmits<{
  open: [document: BrowseDocument]
  remove: [document: BrowseDocument]
  add: [document: BrowseDocument]
}>()

const { isFavourite, toggle } = useFavourites()

const subheader = computed(() => {
  const authors = (props.document.authors ?? []).join(', ').trim()
  const source = (props.document.source_name ?? '').trim()
  return [authors, source].filter((part) => part !== '').join(' · ')
})

const date = computed(() => formatDate(props.document.published_at))

const canonicalHref = computed(() => {
  const link = (props.document.canonical_url ?? '').trim()
  return link.startsWith('http://') || link.startsWith('https://') ? link : ''
})

const saved = computed(() => isFavourite(props.document.id))

function open() {
  emit('open', props.document)
}

function onStar() {
  void toggle(props.document.id, props.document.title)
}
</script>

<template>
  <article
    class="border-border bg-card hover:bg-muted/40 relative flex flex-col gap-1 rounded-lg border py-2 pr-3 transition-colors"
    :class="canAdd ? 'pl-11' : 'pl-3'"
    data-testid="document-card"
  >
    <button
      v-if="canAdd"
      type="button"
      class="absolute top-0 bottom-0 left-0 flex w-9 items-center justify-center rounded-l-lg border-r text-[0.65rem] font-bold tracking-wider uppercase transition-colors focus-visible:ring-2 focus-visible:outline-none"
      :class="
        added
          ? 'border-emerald-200/70 bg-emerald-50/60 text-emerald-700/80 dark:border-emerald-900/40 dark:bg-emerald-950/40 dark:text-emerald-300/80'
          : 'border-blue-200/60 bg-blue-50/40 text-blue-600/80 hover:bg-blue-100/50 dark:border-blue-900/40 dark:bg-blue-950/30 dark:text-blue-300/80 dark:hover:bg-blue-950/50'
      "
      :title="added ? `${document.title} is already added` : `Add ${document.title} as a focus work`"
      :aria-label="added ? `${document.title} is already added` : `Add ${document.title} as a focus work`"
      :aria-pressed="added"
      :disabled="added"
      :data-testid="added ? 'document-card-added' : 'document-card-add'"
      @click="emit('add', document)"
    >
      <span v-if="added" aria-hidden="true">✓</span>
      <span v-else aria-hidden="true" class="flex rotate-90 items-center gap-0.5 whitespace-nowrap select-none">
        <span aria-hidden="true" class="text-[0.8rem] leading-none">+</span>
        ADD FOCUS
      </span>
    </button>
    <div class="flex items-start justify-between gap-2">
      <button
        type="button"
        class="min-w-0 flex-1 text-left text-sm font-medium hover:underline focus-visible:outline-none"
        data-testid="document-card-title"
        @click="open"
      >
        {{ document.title }}
      </button>
      <span class="flex shrink-0 items-center gap-1">
        <span
          v-if="date"
          class="border-border bg-muted text-muted-foreground inline-flex items-center rounded-full border px-2 py-0.5 text-[0.7rem] leading-none font-medium tabular-nums"
          data-testid="document-card-date"
        >
          {{ date }}
        </span>
        <FavouriteStar
          compact
          :active="saved"
          :label="saved ? `Remove ${document.title} from favourites` : `Save ${document.title} to favourites`"
          testid="document-card-star"
          @click="onStar"
        />
        <button
          v-if="removable"
          type="button"
          class="text-muted-foreground hover:text-foreground rounded-md p-1 focus-visible:ring-2 focus-visible:outline-none"
          :aria-label="`Remove ${document.title} from favourites`"
          data-testid="document-card-remove"
          @click="emit('remove', document)"
        >
          <Trash2Icon aria-hidden="true" class="size-3.5" />
        </button>
      </span>
    </div>
    <p
      v-if="subheader"
      class="text-muted-foreground truncate text-xs"
      data-testid="document-card-subheader"
    >
      {{ subheader }}
    </p>
    <div v-if="canonicalHref" class="mt-0.5 flex items-center gap-2">
      <ExternalLinkButton :href="canonicalHref" testid="document-card-canonical" />
    </div>
  </article>
</template>
