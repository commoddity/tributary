<script setup lang="ts">
import { computed } from 'vue'

import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'

/**
 * ScopeWorksControl is the works section of the research setup, in the wording its method declares.
 */
const props = defineProps<{
  /** mode is the method's works_mode: `filter` confines a search, `add` extends it. */
  mode: string
  works: string[]
  /** staging lets the reader change the choice; a thread shows it read-only. */
  staging: boolean
  /** focusOnly is the reader's answer to whether the named works are the whole shelf. */
  focusOnly?: boolean
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:works', works: string[]): void
  (e: 'update:focusOnly', value: boolean): void
  (e: 'choose'): void
}>()

const title = computed(() => (props.mode === 'filter' ? 'Works to compare' : 'Include specific sources'))

const hint = computed(() =>
  props.mode === 'filter'
    ? 'The works this comparison sets against each other. These and only these are searched.'
    : 'Search and select works that must be included in the research.',
)

/** scopeable is the survey's choice: a comparison's works already are the shelf, so
 * there is nothing to decide and a switch saying so would be a second rule. */
const scopeable = computed(() => props.staging && props.mode === 'add' && props.works.length > 0)

const scopeLabel = computed(() => (props.focusOnly === true ? 'Only include these works' : 'Include these works'))

const scopeHint = computed(() =>
  props.focusOnly === true
    ? 'Searches these works and nothing else. Note that a question they do not answer will go unanswered.'
    : 'Searches the whole library, and reads these works as well, so the report may also cite what else it finds.',
)

function remove(title: string) {
  emit('update:works', props.works.filter((work) => work !== title))
}
</script>

<template>
  <div class="flex flex-col gap-1.5" data-testid="scope-works">
    <span class="text-xs font-medium">{{ title }}</span>
    <p class="text-muted-foreground text-xs">{{ hint }}</p>
    <ul v-if="works.length > 0" class="flex flex-wrap gap-1" data-testid="scope-works-chosen">
      <li
        v-for="work in works"
        :key="work"
        class="flex items-center gap-1 rounded-full border border-blue-300/70 bg-blue-50/60 px-2 py-0.5 text-xs text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/40 dark:text-blue-200"
      >
        {{ work }}
        <button
          v-if="staging"
          type="button"
          :aria-label="`Remove ${work}`"
          :disabled="busy"
          @click="remove(work)"
        >
          ×
        </button>
      </li>
    </ul>
    <div v-if="scopeable" class="border-border mt-1 flex flex-col gap-1 rounded-md border px-2 py-1.5">
      <div class="flex items-center gap-2">
        <Switch
          id="scope-focus-only"
          :model-value="focusOnly === true"
          :disabled="busy"
          data-testid="scope-focus-only"
          @update:model-value="emit('update:focusOnly', $event === true)"
        />
        <label for="scope-focus-only" class="text-xs font-medium" data-testid="scope-focus-only-label">
          {{ scopeLabel }}
        </label>
      </div>
      <p class="text-muted-foreground text-xs" data-testid="scope-focus-only-hint">{{ scopeHint }}</p>
    </div>
    <Button
      v-if="staging"
      type="button"
      size="sm"
      class="self-start border border-blue-300/70 bg-blue-50 text-blue-700 hover:bg-blue-100 dark:border-blue-400/40 dark:bg-blue-500/15 dark:text-blue-300 dark:hover:bg-blue-500/25"
      :disabled="busy"
      data-testid="scope-choose-works"
      @click="emit('choose')"
    >
      {{ works.length > 0 ? 'Change sources' : 'Search specific sources' }}
    </Button>
  </div>
</template>
