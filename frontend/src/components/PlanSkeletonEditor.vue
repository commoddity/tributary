<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDownIcon, ArrowUpIcon, PlusIcon, XIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import type { ResearchConcept, ResearchRelation } from '@/lib/research'

const KINDS = ['concept', 'period', 'place', 'actor', 'work']

const props = defineProps<{
  concepts: ResearchConcept[]
  relations: ResearchRelation[]
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'update', skeleton: { concepts: ResearchConcept[]; relations: ResearchRelation[] }): void
}>()

/** sources are the plan's works and actors. The Focus works control owns them, so
 * this editor renders them nowhere but still lets an arrow point at one. */
function isSource(kind: string | undefined): boolean {
  return kind === 'work' || kind === 'actor'
}

/** rows are the idea concepts with their position in the full array, because every
 * edit writes back to the array the parent sent. */
const rows = computed(() =>
  props.concepts
    .map((concept, index) => ({ concept, index }))
    .filter((row) => !isSource(row.concept.kind)),
)

function commit(concepts: ResearchConcept[], relations = props.relations) {
  emit('update', { concepts, relations })
}

function editConcept(index: number, patch: Partial<ResearchConcept>) {
  // A new meaning clears the derived label, so the server relabels the node from what
  // the idea now means instead of leaving the old wording on it.
  const next = 'sense' in patch ? { ...patch, gloss: '' } : patch
  commit(props.concepts.map((concept, at) => (at === index ? { ...concept, ...next } : concept)))
}

/** move swaps one idea with its neighbour idea, skipping the sources between them. */
function move(index: number, by: number) {
  const at = rows.value.findIndex((row) => row.index === index)
  const neighbour = rows.value[at + by]
  if (at < 0 || !neighbour) return
  const next = [...props.concepts]
  const here = next[index]
  const there = next[neighbour.index]
  if (!here || !there) return
  next[index] = there
  next[neighbour.index] = here
  commit(next)
}

/** removeConcept takes the idea's arrows with it: an arrow to a term nobody can see is
 * not a claim the reader can judge, and the planner cannot reconnect it. */
function removeConcept(index: number) {
  const gone = props.concepts[index]
  if (!gone) return
  commit(
    props.concepts.filter((_, at) => at !== index),
    props.relations.filter((rel) => rel.from !== gone.id && rel.to !== gone.id),
  )
}

function addConcept() {
  const taken = new Set(props.concepts.map((concept) => concept.id ?? ''))
  let n = 1
  while (taken.has(`c${n}`)) n += 1
  commit([...props.concepts, { id: `c${n}`, term: '', kind: 'concept', sense: '' }])
}

const canMoveUp = (index: number) => rows.value[0]?.index !== index
const canMoveDown = (index: number) => rows.value[rows.value.length - 1]?.index !== index
</script>

<template>
  <div class="flex flex-col gap-2" data-testid="plan-skeleton-editor">
    <div class="flex items-baseline justify-between gap-2">
      <span class="text-muted-foreground text-xs">
        The order here is the order the report uses. A term may appear twice when its senses differ.
      </span>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="shrink-0"
        :disabled="busy === true || props.concepts.length >= 20"
        data-testid="plan-skeleton-add-concept"
        @click="addConcept"
      >
        <PlusIcon class="size-3.5" aria-hidden="true" /> Add
      </Button>
    </div>
    <ul class="flex flex-col gap-1.5">
      <li
        v-for="row in rows"
        :key="row.concept.id ?? row.index"
        class="border-border bg-background flex flex-col gap-1 rounded-md border p-2"
        data-testid="plan-skeleton-concept"
      >
        <div class="flex items-center gap-1.5">
          <input
            :value="row.concept.term"
            :aria-label="`Term ${row.index + 1}`"
            :disabled="busy === true"
            placeholder="The idea"
            :data-testid="`plan-skeleton-term-${row.concept.id ?? row.index}`"
            class="border-input focus-visible:border-ring min-w-0 flex-1 rounded-md border bg-transparent px-2 py-1 text-sm"
            @input="editConcept(row.index, { term: ($event.target as HTMLInputElement).value })"
          />
          <select
            :value="row.concept.kind ?? 'concept'"
            :aria-label="`Kind ${row.index + 1}`"
            :disabled="busy === true"
            class="border-input focus-visible:border-ring shrink-0 rounded-md border bg-transparent px-1.5 py-1 text-xs"
            data-testid="plan-skeleton-kind"
            @change="editConcept(row.index, { kind: ($event.target as HTMLSelectElement).value })"
          >
            <option v-for="kind in KINDS" :key="kind" :value="kind">{{ kind }}</option>
          </select>
          <button
            type="button"
            :aria-label="`Move ${row.concept.term} up`"
            :disabled="busy === true || !canMoveUp(row.index)"
            class="text-muted-foreground hover:text-foreground disabled:opacity-40"
            data-testid="plan-skeleton-up"
            @click="move(row.index, -1)"
          >
            <ArrowUpIcon class="size-3.5" aria-hidden="true" />
          </button>
          <button
            type="button"
            :aria-label="`Move ${row.concept.term} down`"
            :disabled="busy === true || !canMoveDown(row.index)"
            class="text-muted-foreground hover:text-foreground disabled:opacity-40"
            data-testid="plan-skeleton-down"
            @click="move(row.index, 1)"
          >
            <ArrowDownIcon class="size-3.5" aria-hidden="true" />
          </button>
          <button
            type="button"
            :aria-label="`Remove ${row.concept.term}`"
            :disabled="busy === true"
            class="text-muted-foreground hover:text-foreground"
            data-testid="plan-skeleton-remove-concept"
            @click="removeConcept(row.index)"
          >
            <XIcon class="size-3.5" aria-hidden="true" />
          </button>
        </div>
        <textarea
          :value="row.concept.sense"
          :aria-label="`Sense ${row.index + 1}`"
          :disabled="busy === true"
          placeholder="What this means here"
          rows="1"
          class="border-input focus-visible:border-ring field-sizing-content min-h-7 w-full resize-y rounded-md border bg-transparent px-2 py-1 text-xs"
          data-testid="plan-skeleton-sense"
          @input="editConcept(row.index, { sense: ($event.target as HTMLTextAreaElement).value })"
        />
      </li>
    </ul>
  </div>
</template>
