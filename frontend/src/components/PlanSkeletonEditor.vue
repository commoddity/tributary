<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDownIcon, ArrowUpIcon, PlusIcon, XIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import type { ResearchConcept, ResearchRelation } from '@/lib/research'

const KINDS = ['concept', 'period', 'place', 'actor', 'work']
const PREDICATES = [
  'contradicts',
  'mediates',
  'reproduces',
  'determines',
  'transforms_into',
  'presupposes',
  'expresses',
]

const props = defineProps<{
  concepts: ResearchConcept[]
  relations: ResearchRelation[]
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'update', skeleton: { concepts: ResearchConcept[]; relations: ResearchRelation[] }): void
}>()

/** sources are the plan's works and actors. The Focus works control owns them, so
 * this editor renders them nowhere but still lets a relation point at one. */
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
  commit(props.concepts.map((concept, at) => (at === index ? { ...concept, ...patch } : concept)))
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
  commit([...props.concepts, { id: `c${n}`, term: '', kind: 'concept', sense: '', gloss: '' }])
}

function editRelation(index: number, patch: Partial<ResearchRelation>) {
  commit(props.concepts, props.relations.map((rel, at) => (at === index ? { ...rel, ...patch } : rel)))
}

function removeRelation(index: number) {
  commit(props.concepts, props.relations.filter((_, at) => at !== index))
}

function moveRelation(index: number, by: number) {
  const next = [...props.relations]
  const to = index + by
  if (to < 0 || to >= next.length) return
  const [taken] = next.splice(index, 1)
  if (!taken) return
  next.splice(to, 0, taken)
  commit(props.concepts, next)
}

function addRelation() {
  const first = rows.value[0]?.concept
  const second = rows.value[1]?.concept ?? first
  if (!first || !second) return
  commit(props.concepts, [
    ...props.relations,
    { from: first.id ?? '', to: second.id ?? '', relation: 'determines', why: '' },
  ])
}

const canAddRelation = computed(() => rows.value.length >= 2)
const canMoveUp = (index: number) => rows.value[0]?.index !== index
const canMoveDown = (index: number) => rows.value[rows.value.length - 1]?.index !== index
</script>

<template>
  <div class="flex flex-col gap-3" data-testid="plan-skeleton-editor">
    <div class="flex flex-col gap-1.5">
      <div class="flex items-baseline justify-between gap-2">
        <span class="text-xs font-medium">The ideas</span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          :disabled="busy === true || props.concepts.length >= 20"
          data-testid="plan-skeleton-add-concept"
          @click="addConcept"
        >
          <PlusIcon class="size-3.5" aria-hidden="true" /> Add
        </Button>
      </div>
      <p class="text-muted-foreground text-xs">
        The order here is the order the report uses. A term may appear twice when its senses differ.
      </p>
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
          <input
            :value="row.concept.sense"
            :aria-label="`Sense ${row.index + 1}`"
            :disabled="busy === true"
            placeholder="What this means here"
            class="border-input focus-visible:border-ring rounded-md border bg-transparent px-2 py-1 text-xs"
            data-testid="plan-skeleton-sense"
            @input="editConcept(row.index, { sense: ($event.target as HTMLInputElement).value })"
          />
          <input
            :value="row.concept.gloss"
            :aria-label="`Gloss ${row.index + 1}`"
            :disabled="busy === true"
            placeholder="A few words for the diagram"
            class="border-input focus-visible:border-ring rounded-md border bg-transparent px-2 py-1 text-xs"
            data-testid="plan-skeleton-gloss"
            @input="editConcept(row.index, { gloss: ($event.target as HTMLInputElement).value })"
          />
        </li>
      </ul>
    </div>

    <div class="flex flex-col gap-1.5">
      <div class="flex items-baseline justify-between gap-2">
        <span class="text-xs font-medium">How they connect</span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          :disabled="busy === true || !canAddRelation"
          data-testid="plan-skeleton-add-relation"
          @click="addRelation"
        >
          <PlusIcon class="size-3.5" aria-hidden="true" /> Add
        </Button>
      </div>
      <p class="text-muted-foreground text-xs">
        Each arrow is a claim. The sentence says what it claims, which is what a reader can agree or
        disagree with.
      </p>
      <ul class="flex flex-col gap-1.5">
        <li
          v-for="(rel, index) in props.relations"
          :key="`${rel.from}-${rel.to}-${index}`"
          class="border-border bg-background flex flex-col gap-1 rounded-md border p-2"
          data-testid="plan-skeleton-relation"
        >
          <div class="flex items-center gap-1.5">
            <select
              :value="rel.from"
              :aria-label="`From ${index + 1}`"
              :disabled="busy === true"
              class="border-input focus-visible:border-ring min-w-0 flex-1 rounded-md border bg-transparent px-1.5 py-1 text-xs"
              data-testid="plan-skeleton-relation-from"
              @change="editRelation(index, { from: ($event.target as HTMLSelectElement).value })"
            >
              <option v-for="concept in props.concepts" :key="concept.id" :value="concept.id">
                {{ concept.term }}
              </option>
            </select>
            <select
              :value="rel.relation"
              :aria-label="`Relation ${index + 1}`"
              :disabled="busy === true"
              class="border-input focus-visible:border-ring shrink-0 rounded-md border bg-transparent px-1.5 py-1 text-xs italic"
              data-testid="plan-skeleton-relation-predicate"
              @change="editRelation(index, { relation: ($event.target as HTMLSelectElement).value })"
            >
              <option v-for="predicate in PREDICATES" :key="predicate" :value="predicate">
                {{ predicate }}
              </option>
            </select>
            <select
              :value="rel.to"
              :aria-label="`To ${index + 1}`"
              :disabled="busy === true"
              class="border-input focus-visible:border-ring min-w-0 flex-1 rounded-md border bg-transparent px-1.5 py-1 text-xs"
              data-testid="plan-skeleton-relation-to"
              @change="editRelation(index, { to: ($event.target as HTMLSelectElement).value })"
            >
              <option v-for="concept in props.concepts" :key="concept.id" :value="concept.id">
                {{ concept.term }}
              </option>
            </select>
            <button
              type="button"
              :aria-label="`Move relation ${index + 1} up`"
              :disabled="busy === true || index === 0"
              class="text-muted-foreground hover:text-foreground disabled:opacity-40"
              data-testid="plan-skeleton-relation-up"
              @click="moveRelation(index, -1)"
            >
              <ArrowUpIcon class="size-3.5" aria-hidden="true" />
            </button>
            <button
              type="button"
              :aria-label="`Move relation ${index + 1} down`"
              :disabled="busy === true || index === props.relations.length - 1"
              class="text-muted-foreground hover:text-foreground disabled:opacity-40"
              data-testid="plan-skeleton-relation-down"
              @click="moveRelation(index, 1)"
            >
              <ArrowDownIcon class="size-3.5" aria-hidden="true" />
            </button>
            <button
              type="button"
              :aria-label="`Remove relation ${index + 1}`"
              :disabled="busy === true"
              class="text-muted-foreground hover:text-foreground"
              data-testid="plan-skeleton-remove-relation"
              @click="removeRelation(index)"
            >
              <XIcon class="size-3.5" aria-hidden="true" />
            </button>
          </div>
          <input
            :value="rel.why"
            :aria-label="`Why ${index + 1}`"
            :disabled="busy === true"
            placeholder="What this relation claims"
            class="border-input focus-visible:border-ring rounded-md border bg-transparent px-2 py-1 text-xs"
            data-testid="plan-skeleton-relation-why"
            @input="editRelation(index, { why: ($event.target as HTMLInputElement).value })"
          />
        </li>
      </ul>
    </div>
  </div>
</template>
