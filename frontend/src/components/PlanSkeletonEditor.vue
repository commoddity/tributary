<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowDownIcon, ArrowUpIcon, PlusIcon, XIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import type { ResearchConcept } from '@/lib/research'

const KINDS = ['concept', 'period', 'place', 'actor', 'work']

const props = defineProps<{
  concepts: ResearchConcept[]
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'update', concepts: ResearchConcept[]): void
}>()

/** sources are the plan's works and actors. The Focus works control owns them, so this
 * editor renders them nowhere. */
function isSource(kind: string | undefined): boolean {
  return kind === 'work' || kind === 'actor'
}

/** rows are the idea concepts with their position in the full array, because every edit
 * writes back to the array the parent sent. */
const rows = computed(() =>
  props.concepts
    .map((concept, index) => ({ concept, index }))
    .filter((row) => !isSource(row.concept.kind)),
)

function commit(concepts: ResearchConcept[]) {
  emit('update', concepts)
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

/** pendingRemoval is the idea whose delete was pressed, awaiting a yes. Removing one
 * takes its arrows with it, which is more than a reader pressing an X may expect. */
const pendingRemoval = ref<{ id: string; term: string } | null>(null)

function askRemove(index: number) {
  const concept = props.concepts[index]
  if (!concept) return
  pendingRemoval.value = { id: concept.id ?? '', term: concept.term?.trim() || 'this idea' }
}

/** removeConcept drops the idea by id, so a row that moved while the dialog was open
 * still removes the idea the reader pressed and not whatever is now in its place. */
function removeConcept(id: string) {
  if (id === '') return
  commit(props.concepts.filter((concept) => concept.id !== id))
}

function confirmRemove() {
  const pending = pendingRemoval.value
  pendingRemoval.value = null
  if (pending === null) return
  removeConcept(pending.id)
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
            @click="askRemove(row.index)"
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

    <Dialog :open="pendingRemoval !== null" @update:open="pendingRemoval = null">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Remove this idea from the plan?</DialogTitle>
          <DialogDescription>
            <span class="font-medium italic">{{ pendingRemoval?.term }}</span> will be taken out of
            the plan when you press Save modified plan or Start research. The plan's connections are
            redrawn from the ideas that remain, so an arrow that depended on this one goes with it.
            Nothing is written until then.
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button type="button" variant="ghost" data-testid="plan-skeleton-remove-cancel" @click="pendingRemoval = null">
            Keep it
          </Button>
          <Button type="button" variant="destructive" data-testid="plan-skeleton-remove-confirm" @click="confirmRemove">
            Remove
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
