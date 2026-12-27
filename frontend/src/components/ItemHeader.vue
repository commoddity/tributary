<script setup lang="ts">
import { computed } from 'vue'

import FavouriteStar from '@/components/FavouriteStar.vue'
import { kindBadgeClass, kindName } from '@/lib/kind-label'

const props = withDefaults(
  defineProps<{
    title: string
    kind?: string
    publication?: string
    authors?: string
    date?: string
    citedFor?: string
    favourite?: boolean
    showFavourite?: boolean
  }>(),
  {
    kind: '',
    publication: '',
    authors: '',
    date: '',
    citedFor: '',
    favourite: false,
    showFavourite: true,
  },
)

const emit = defineEmits<{
  favourite: []
}>()

const badge = computed(() => (props.kind === '' ? '' : kindName(props.kind)))
</script>

<template>
  <header
    class="flex flex-col gap-1.5 border-b pb-2 shadow-sm"
    data-testid="item-header"
  >
    <div class="flex items-center gap-2" data-header-row="title">
      <h2 class="min-w-0 flex-1 text-base leading-snug font-semibold break-words">{{ title }}</h2>
      <div class="flex shrink-0 items-center gap-1">
        <span
          v-if="badge"
          class="inline-flex h-7 items-center rounded-full border px-2 text-[0.7rem] leading-none font-medium"
          :class="kindBadgeClass(kind)"
          data-testid="item-header-kind"
        >{{ badge }}</span>
        <FavouriteStar
          v-if="showFavourite"
          :active="favourite"
          :label="favourite ? 'Remove from favourites' : 'Save to favourites'"
          testid="item-header-favourite"
          @click="emit('favourite')"
        />
      </div>
    </div>

    <p
      v-if="publication"
      class="text-muted-foreground min-w-0 max-w-full text-xs break-words"
      data-header-row="publication"
    >{{ publication }}</p>

    <p
      v-if="authors || date"
      class="min-w-0 max-w-full text-sm break-words"
      data-header-row="author-date"
    >
      <span v-if="authors" class="font-medium">{{ authors }}</span>
      <span v-if="authors && date" class="text-muted-foreground" aria-hidden="true"> · </span>
      <span v-if="date" class="text-muted-foreground">{{ date }}</span>
    </p>

    <div v-if="$slots.subheader" data-header-row="subheader">
      <slot name="subheader" />
    </div>

    <p
      v-if="citedFor"
      class="min-w-0 max-w-full rounded-md border border-blue-300/70 bg-blue-50/70 px-2 py-1 text-xs break-words text-blue-950 dark:border-blue-800/60 dark:bg-blue-950/35 dark:text-blue-100"
      data-header-row="cited-for"
      data-testid="citation-claim"
    >
      <span class="font-medium">Cited for:</span> {{ citedFor }}
    </p>

    <div class="flex min-w-0 max-w-full flex-wrap items-center gap-1" data-header-row="actions">
      <slot name="actions" />
    </div>
  </header>
</template>
