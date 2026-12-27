<script setup lang="ts">
import PhaseSection from '@/components/PhaseSection.vue'
import ResearchFlowStack from '@/components/ResearchFlowStack.vue'
import type { ResearchPlanShape, ResearchProgressFacts } from '@/lib/research-narration'

defineProps<{
  jobId: string
  state: string
  finished: number
  total: number
  questions: string[]
  plan: ResearchPlanShape | null
  facts: ResearchProgressFacts | null
  revision: number
  statusDetail: string
  statusFlavour: string
  passages: { title: string; text: string; authors?: string[]; chunk_id?: number }[]
  question: string
  reportFinishing: boolean
  method: string
}>()

const emit = defineEmits<{
  'collapse-start': []
  'phase-settled': []
  'plan-toggle': [expanded: boolean]
}>()
</script>

<template>
  <PhaseSection
    :phase="'reading'"
    :job-id="jobId"
    class="flex flex-col gap-2"
    data-testid="research-flow-area"
  >
    <ResearchFlowStack
      :state="state"
      :finished="finished"
      :total="total"
      :questions="questions"
      :plan="plan"
      :facts="facts"
      :revision="revision"
      :status-detail="statusDetail"
      :status-flavour="statusFlavour"
      :passages="passages"
      :question="question"
      :report-finishing="reportFinishing"
      :method="method"
      @collapse-start="emit('collapse-start')"
      @phase-settled="emit('phase-settled')"
      @plan-toggle="emit('plan-toggle', $event)"
    />
  </PhaseSection>
</template>
