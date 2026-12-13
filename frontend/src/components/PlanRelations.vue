<script setup lang="ts">
import { computed } from 'vue'

import { relationWords } from '@/lib/plan-graph'
import type { ResearchConcept, ResearchRelation } from '@/lib/research'

/**
 * PlanRelations renders the argument's arrows. The endpoints come from the ideas, so a
 * reader cannot point one at the wrong term; the sentence under each is theirs to correct.
 */
const props = defineProps<{
  concepts: ResearchConcept[]
  relations: ResearchRelation[]
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'update', relations: ResearchRelation[]): void
}>()

/** sources are drawn as works rather than ideas, but an arrow may still start at one. */
function isSource(kind: string | undefined): boolean {
  return kind === 'work' || kind === 'actor'
}

const terms = computed(() => {
  const byID = new Map<string, { term: string; source: boolean }>()
  for (const concept of props.concepts) {
    byID.set(concept.id ?? '', { term: concept.term ?? '', source: isSource(concept.kind) })
  }
  return byID
})

/** arrows are the relations the ideas still support, in plan order. */
const arrows = computed(() =>
  props.relations
    .map((relation, index) => ({ relation, index }))
    .filter((row) => terms.value.has(row.relation.from) && terms.value.has(row.relation.to)),
)

function rewrite(index: number, why: string) {
  emit(
    'update',
    props.relations.map((relation, at) => (at === index ? { ...relation, why } : relation)),
  )
}
</script>

<template>
  <div class="flex flex-col gap-2" data-testid="plan-relations">
    <p class="text-muted-foreground text-xs">
      These arrows follow from the ideas above: removing an idea removes its arrows. Say what each
      arrow claims — that is the part a reader can disagree with.
    </p>
    <ul v-if="arrows.length > 0" class="flex flex-col gap-2">
      <li
        v-for="row in arrows"
        :key="`${row.relation.from}-${row.relation.to}-${row.index}`"
        class="border-border bg-background flex flex-col gap-1 rounded-md border p-2"
        data-testid="plan-relation"
      >
        <span class="flex flex-wrap items-baseline gap-1.5 text-xs">
          <span class="font-medium">{{ terms.get(row.relation.from)?.term }}</span>
          <span class="text-muted-foreground italic">{{ relationWords(row.relation.relation) }}</span>
          <span class="font-medium">{{ terms.get(row.relation.to)?.term }}</span>
        </span>
        <textarea
          :value="row.relation.why"
          :aria-label="`What ${terms.get(row.relation.from)?.term} ${relationWords(row.relation.relation)} ${terms.get(row.relation.to)?.term} claims`"
          :disabled="busy === true"
          placeholder="What this arrow claims"
          rows="1"
          class="border-input focus-visible:border-ring field-sizing-content min-h-7 w-full resize-y rounded-md border bg-transparent px-2 py-1 text-xs"
          data-testid="plan-relation-why"
          @input="rewrite(row.index, ($event.target as HTMLTextAreaElement).value)"
        />
      </li>
    </ul>
    <p v-else class="text-muted-foreground text-xs italic" data-testid="plan-relations-empty">
      No arrows yet. Adding a second idea gives the argument something to connect.
    </p>
  </div>
</template>
