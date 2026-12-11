<script setup lang="ts">
/**
 * How many works this thread cites, as a button that opens the source list.
 *
 * It replaces a row of chips naming each work. On a comparison question the chips were
 * the two works the turn was scoped to, which read as a list of what was being compared
 * and then duplicated the source list that already existed elsewhere on the page. A
 * count says the one thing the row was for — there is more to read — and the dialog
 * behind it is where the names belong.
 */
import { computed } from 'vue'

import type { CitationPayload } from '@/lib/api'
import { citedWorks } from '@/lib/citation-display'

const props = defineProps<{
  citations: CitationPayload[]
}>()

const emit = defineEmits<{
  (e: 'show'): void
}>()

/** The count is works, not passages: a book cited nine times is one work. */
const count = computed(() => citedWorks(props.citations).length)

const label = computed(() => (count.value === 1 ? '1 work cited' : `${count.value} works cited`))
</script>

<template>
  <button
    v-if="count > 0"
    type="button"
    class="border-border bg-background hover:bg-muted rounded-full border px-2 py-0.5 text-xs"
    aria-haspopup="dialog"
    data-testid="cited-works-button"
    @click="emit('show')"
  >
    {{ label }}
  </button>
</template>
