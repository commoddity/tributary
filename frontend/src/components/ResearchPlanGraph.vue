<script setup lang="ts">
import { computed } from 'vue'

import PlanDiagram from '@/components/PlanDiagram.vue'
import { toPlanDiagramInputs, type PlanConcept, type PlanRelation } from '@/lib/plan-graph'

const props = defineProps<{
  concepts: PlanConcept[]
  relations: PlanRelation[]
}>()

const inputs = computed(() => toPlanDiagramInputs(props.concepts, props.relations))
const drawable = computed(() => inputs.value.nodes.length > 0 && inputs.value.edges.length > 0)
</script>

<template>
  <PlanDiagram
    v-if="drawable"
    :nodes="inputs.nodes"
    :edges="inputs.edges"
    testid="research-plan-graph"
  />
</template>
