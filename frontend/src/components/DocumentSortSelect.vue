<script setup lang="ts">
import { ArrowUpDownIcon } from '@lucide/vue'

import type { BrowseSort } from '@/lib/api'

const model = defineModel<BrowseSort>({ required: true })

const options: { value: BrowseSort; label: string }[] = [
  { value: 'relevance', label: 'Relevance' },
  { value: 'date_desc', label: 'Newest' },
  { value: 'date_asc', label: 'Oldest' },
  { value: 'author', label: 'Author' },
  { value: 'publication', label: 'Publication' },
  { value: 'title', label: 'Title' },
]
</script>

<template>
  <div class="relative inline-flex items-center">
    <ArrowUpDownIcon
      aria-hidden="true"
      class="text-muted-foreground pointer-events-none absolute left-2 size-3.5"
    />
    <select
      v-model="model"
      aria-label="Sort documents"
      class="border-input hover:bg-muted focus-visible:border-ring appearance-none rounded-md border bg-transparent py-1.5 pr-6 pl-7 text-xs"
      data-testid="documents-sort"
    >
      <option v-for="option in options" :key="option.value" :value="option.value">
        {{ option.label }}
      </option>
    </select>
  </div>
</template>
