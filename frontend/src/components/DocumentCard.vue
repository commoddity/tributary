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
    /** excluded marks a work the reader excluded from the active research. */
    excluded?: boolean
    /** canRemoveFocus offers a remove control on an added focus work. */
    canRemoveFocus?: boolean
    /** includeMode labels the add control for the research setup's include mode. */
    includeMode?: boolean
    /** hideExclude suppresses the exclusion action where the context has none. */
    hideExclude?: boolean
  }>(),
  {
    removable: false,
    canAdd: false,
    added: false,
    excluded: false,
    canRemoveFocus: false,
    includeMode: false,
    hideExclude: false,
  },
)

const emit = defineEmits<{
  open: [document: BrowseDocument]
  remove: [document: BrowseDocument]
  add: [document: BrowseDocument]
  exclude: [document: BrowseDocument]
  removeFocus: [document: BrowseDocument]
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
    :class="[
      canAdd && added ? 'pl-11' : 'pl-3',
      excluded
        ? 'border-red-400/70 bg-red-50/60 hover:bg-red-50/80 dark:border-red-500/50 dark:bg-red-950/30'
        : '',
    ]"
    data-testid="document-card"
  >
    <button
      v-if="canAdd && added"
      type="button"
      class="absolute top-0 bottom-0 left-0 flex w-9 items-center justify-center rounded-l-lg border-r transition-colors focus-visible:ring-2 focus-visible:outline-none"
      :class="
        includeMode
          ? 'border-blue-200/70 bg-blue-50/60 text-blue-700/80 dark:border-blue-900/40 dark:bg-blue-950/40 dark:text-blue-300/80'
          : 'border-emerald-200/70 bg-emerald-50/60 text-emerald-700/80 dark:border-emerald-900/40 dark:bg-emerald-950/40 dark:text-emerald-300/80'
      "
      :title="`${document.title} is already added`"
      :aria-label="`${document.title} is already added`"
      :aria-pressed="added"
      :disabled="added"
      data-testid="document-card-added"
      @click="emit('add', document)"
    >
      <span aria-hidden="true">✓</span>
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
    <div
      v-if="subheader || canonicalHref"
      class="flex items-center justify-between gap-2"
      data-testid="document-card-author-row"
    >
      <p
        v-if="subheader"
        class="text-muted-foreground min-w-0 truncate text-xs"
        data-testid="document-card-subheader"
      >
        {{ subheader }}
      </p>
      <span v-else class="min-w-0 flex-1" />
      <ExternalLinkButton
        v-if="canonicalHref"
        :href="canonicalHref"
        class="shrink-0"
        testid="document-card-canonical"
      />
    </div>
    <div
      v-if="canAdd"
      class="mt-1 flex items-center gap-2 border-t border-border/50 pt-1.5 text-xs"
      data-testid="document-card-research-row"
    >
      <span
        class="text-muted-foreground text-[0.65rem] font-medium tracking-wider uppercase"
      >
        Research
      </span>
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded border px-1.5 py-0.5 text-[0.7rem] leading-none transition-colors focus-visible:ring-2 focus-visible:outline-none disabled:cursor-default"
        :class="
          includeMode
            ? added
              ? 'border-blue-300 bg-blue-50 text-blue-800 dark:border-blue-700/60 dark:bg-blue-950/40 dark:text-blue-200'
              : 'border-blue-400 bg-blue-100 text-blue-900 hover:bg-blue-200 dark:border-blue-500/70 dark:bg-blue-950/50 dark:text-blue-100 dark:hover:bg-blue-950/70'
            : added
              ? 'border-emerald-300 bg-emerald-50 text-emerald-800 dark:border-emerald-700/60 dark:bg-emerald-950/40 dark:text-emerald-200'
              : 'border-emerald-400 bg-emerald-100 text-emerald-900 hover:bg-emerald-200 dark:border-emerald-500/70 dark:bg-emerald-950/50 dark:text-emerald-100 dark:hover:bg-emerald-950/70'
        "
        :title="added ? `${document.title} is already included` : `Include ${document.title} in research setup`"
        :aria-label="added ? `${document.title} is already included` : `Include ${document.title} in research setup`"
        :aria-pressed="added"
        data-testid="document-card-focus"
        @click="added ? emit('removeFocus', document) : emit('add', document)"
      >
        {{ includeMode ? (added ? '✓ Included' : '+ Include') : added ? '✓ Focus' : '+ Focus' }}
      </button>
      <button
        v-if="canRemoveFocus"
        type="button"
        class="text-muted-foreground hover:text-destructive inline-flex items-center gap-1 rounded border px-1.5 py-0.5 text-[0.7rem] leading-none transition-colors focus-visible:ring-2 focus-visible:outline-none"
        :title="`Remove ${document.title} from focus works`"
        :aria-label="`Remove ${document.title} from focus works`"
        data-testid="document-card-remove-focus"
        @click="emit('removeFocus', document)"
      >
        Remove
      </button>
      <button
        v-if="!hideExclude"
        type="button"
        class="inline-flex items-center gap-1 rounded border px-1.5 py-0.5 text-[0.7rem] leading-none transition-colors focus-visible:ring-2 focus-visible:outline-none"
        :class="
          excluded
            ? 'border-red-600 bg-red-200 font-medium text-red-950 dark:border-red-500 dark:bg-red-900/70 dark:text-red-50'
            : 'border-red-500/80 bg-red-100/80 text-red-900 hover:bg-red-200/80 dark:border-red-500/80 dark:bg-red-950/50 dark:text-red-100 dark:hover:bg-red-950/70'
        "
        :title="excluded ? `${document.title} is excluded from this research` : `Exclude ${document.title} from this research`"
        :aria-label="excluded ? `${document.title} is excluded from this research` : `Exclude ${document.title} from this research`"
        :aria-pressed="excluded"
        data-testid="document-card-exclude"
        @click="emit('exclude', document)"
      >
        {{ excluded ? '✕ Excluded' : '− Exclude' }}
      </button>
    </div>
  </article>
</template>
