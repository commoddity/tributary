<script setup lang="ts">
import { computed } from 'vue'

import { relationWords } from '@/lib/plan-graph'
import type { ResearchConcept, ResearchRelation } from '@/lib/research'

/**
 * PlanRelations renders the argument's arrows read-only. An arrow is a derived claim, so
 * there is nothing here to type into: changing the ideas or the prompt above re-draws it.
 */
const props = defineProps<{
  concepts: ResearchConcept[]
  relations: ResearchRelation[]
}>()

/** terms resolves an id to the words a reader sees, so an arrow never renders an id. */
const terms = computed(() => {
  const byID = new Map<string, string>()
  for (const concept of props.concepts) {
    byID.set(concept.id ?? '', concept.term ?? '')
  }
  return byID
})

/** arrows are the relations the ideas still support, in plan order. */
const arrows = computed(() =>
  props.relations.filter((relation) => terms.value.has(relation.from) && terms.value.has(relation.to)),
)
</script>

<template>
  <div class="flex flex-col gap-2" data-testid="plan-relations">
    <p class="text-muted-foreground text-xs">
      These arrows follow from the ideas above and from what you asked for, so they are rewritten
      when you change either. Removing an idea removes its arrows.
    </p>
    <ul v-if="arrows.length > 0" class="flex flex-col gap-2">
      <li
        v-for="arrow in arrows"
        :key="`${arrow.from}-${arrow.to}-${arrow.relation}`"
        class="border-border bg-background flex flex-col gap-1 rounded-md border p-2"
        data-testid="plan-relation"
      >
        <span class="flex flex-wrap items-baseline gap-1.5 text-xs">
          <span class="font-medium">{{ terms.get(arrow.from) }}</span>
          <span class="text-muted-foreground italic">{{ relationWords(arrow.relation) }}</span>
          <span class="font-medium">{{ terms.get(arrow.to) }}</span>
        </span>
        <p v-if="arrow.why" class="text-muted-foreground text-xs" data-testid="plan-relation-why">
          {{ arrow.why }}
        </p>
      </li>
    </ul>
    <p v-else class="text-muted-foreground text-xs italic" data-testid="plan-relations-empty">
      No arrows yet. Adding a second idea gives the argument something to connect.
    </p>
  </div>
</template>
