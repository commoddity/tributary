<script setup lang="ts">
/**
 * Filter panel for the chat prompt.
 *
 * Kinds are two fixed toggles rather than a tag cloud: a reader filters by
 * article or by book far more often than by anything else, and pinning them
 * means the current state is always visible without opening the panel. Sources
 * are a searchable multiselect, because a corpus can carry dozens of
 * publications and a wall of chips is unreadable — the count beside each name
 * is what makes the long tail scannable.
 */
import { computed, ref } from 'vue'
import { CheckIcon, ChevronDownIcon, SearchIcon } from '@lucide/vue'

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const props = defineProps<{
  kinds: { kind: string; count: number }[]
  sources: { id: string; name: string; count: number }[]
  selectedKinds: string[]
  selectedSources: string[]
}>()

const emit = defineEmits<{
  toggleKind: [kind: string]
  toggleSource: [id: string]
}>()

/** kindLabel capitalises the API's lowercase kind for display. */
function kindLabel(kind: string): string {
  return kind.charAt(0).toUpperCase() + kind.slice(1)
}

function sourceLabel(source: { id: string; name: string }) {
  const name = source.name.trim()
  return name === '' ? source.id : name
}

const query = ref('')

const filteredSources = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (q === '') return props.sources
  return props.sources.filter((item) => sourceLabel(item).toLowerCase().includes(q))
})

const selectedCount = computed(() => props.selectedSources.length)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <!-- Kind toggles and the source picker share one row: the pills stay put
         whether or not the panel is open, and the picker sits beside them. -->
    <div role="group" aria-label="Content type" class="flex flex-wrap items-center gap-2">
      <button
        v-for="item in kinds"
        :key="item.kind"
        type="button"
        class="aria-pressed:bg-secondary aria-pressed:border-foreground/40 flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs transition-colors"
        :aria-pressed="selectedKinds.includes(item.kind)"
        @click="emit('toggleKind', item.kind)"
      >
        <CheckIcon v-if="selectedKinds.includes(item.kind)" aria-hidden="true" class="size-3" />
        {{ kindLabel(item.kind) }}
        <span class="text-muted-foreground">{{ item.count }}</span>
      </button>
    </div>

    <!-- With no sources to choose (the collapsed summary row) only the pills
         render; an empty picker would be a dead control. -->
    <Popover v-if="sources.length > 0">
      <PopoverTrigger as-child>
        <button
          type="button"
          class="hover:bg-muted flex w-52 items-center justify-between gap-2 rounded-full border px-3 py-1 text-xs"
          :aria-label="selectedCount > 0 ? `Sources: ${selectedCount} selected` : 'Choose sources'"
        >
          <span class="truncate">
            {{ selectedCount > 0 ? `${selectedCount} source${selectedCount === 1 ? '' : 's'} selected` : 'All sources' }}
          </span>
          <ChevronDownIcon aria-hidden="true" class="size-3.5 shrink-0" />
        </button>
      </PopoverTrigger>
      <PopoverContent class="w-72 p-0" align="start">
        <div class="flex items-center gap-2 border-b px-3 py-2">
          <SearchIcon aria-hidden="true" class="text-muted-foreground size-3.5 shrink-0" />
          <input
            v-model="query"
            type="search"
            placeholder="Filter sources"
            aria-label="Filter sources"
            class="placeholder:text-muted-foreground w-full bg-transparent text-xs outline-none"
          />
        </div>
        <ul role="listbox" aria-multiselectable="true" aria-label="Sources" class="max-h-64 overflow-y-auto p-1">
          <li v-for="item in filteredSources" :key="item.id">
            <button
              type="button"
              role="option"
              class="hover:bg-muted flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-xs"
              :aria-selected="selectedSources.includes(item.id)"
              @click="emit('toggleSource', item.id)"
            >
              <CheckIcon
                aria-hidden="true"
                class="size-3.5 shrink-0"
                :class="selectedSources.includes(item.id) ? 'opacity-100' : 'opacity-0'"
              />
              <span class="min-w-0 flex-1 truncate">{{ sourceLabel(item) }}</span>
              <span class="text-muted-foreground shrink-0">{{ item.count }}</span>
            </button>
          </li>
          <li v-if="filteredSources.length === 0" class="text-muted-foreground px-2 py-3 text-xs">
            No source matches “{{ query }}”.
          </li>
        </ul>
      </PopoverContent>
    </Popover>
  </div>
</template>
