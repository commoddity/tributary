<script setup lang="ts">
import { computed, ref } from 'vue'

import ResearchDock from '@/components/ResearchDock.vue'
import { Button } from '@/components/ui/button'
import type { ResearchCoverage } from '@/lib/research'

const props = withDefaults(defineProps<{
  coverage: ResearchCoverage | null
  busy?: boolean
}>(), {
  busy: false,
})

const emit = defineEmits<{
  (e: 'approve'): void
  (e: 'stop'): void
}>()

const expanded = ref(true)

const HELP =
  'Review what the harvest found for each question before writing starts. You can approve and write the report from this evidence, or stop and edit the plan.'

const subQuestions = computed(() => props.coverage?.sub_questions ?? [])
const reviewGaps = computed(() => props.coverage?.review_gaps ?? [])

const line = computed(() => {
  const total = subQuestions.value.length
  if (total === 0) return 'No evidence collected yet'
  const covered = subQuestions.value.filter((item) => item.answered).length
  return `${covered} of ${total} questions covered`
})

function questionStatus(answered: boolean, sufficient?: boolean): string {
  if (!answered) return 'Unanswered'
  if (sufficient === false) return 'Thin evidence'
  return 'Covered'
}

function approve() {
  if (props.busy) return
  emit('approve')
}

function stop() {
  if (props.busy) return
  emit('stop')
}
</script>

<template>
  <ResearchDock
    :open="expanded"
    testid="research-coverage-panel"
    title="Harvest coverage"
    :line="line"
    :busy="busy"
    :help="HELP"
    :attached="false"
    :closable="false"
    keep-mounted
  >
    <template #actions>
      <Button
        type="button"
        size="sm"
        :disabled="busy"
        data-testid="research-coverage-stop"
        @click.stop="stop"
      >
        Stop and edit plan
      </Button>
      <Button
        type="button"
        size="sm"
        :disabled="busy"
        data-testid="research-coverage-approve"
        @click.stop="approve"
      >
        Approve and write
      </Button>
    </template>

    <div class="flex flex-col gap-3 p-4" data-testid="research-coverage-body">
      <p
        v-if="subQuestions.length === 0"
        class="text-muted-foreground text-sm"
      >
        No evidence was collected for this plan yet.
      </p>
      <section
        v-for="sub in subQuestions"
        :key="sub.id"
        class="border-border rounded-md border p-3"
        :data-testid="`research-coverage-question-${sub.id}`"
      >
        <div class="flex items-start justify-between gap-2">
          <p class="text-sm font-medium leading-snug">{{ sub.text }}</p>
          <span
            class="text-muted-foreground shrink-0 text-[0.7rem]"
            :data-testid="`research-coverage-status-${sub.id}`"
          >
            {{ questionStatus(sub.answered, sub.sufficient) }}
          </span>
        </div>

        <p class="text-muted-foreground mt-1 text-xs">
          {{ sub.evidence_count }} evidence item{{ sub.evidence_count === 1 ? '' : 's' }}
          <template v-if="(sub.titles ?? []).length > 0">
            · {{ (sub.titles ?? []).join(', ') }}
          </template>
        </p>

        <ul v-if="(sub.quotes ?? []).length > 0 || (sub.notes ?? []).length > 0" class="mt-2 flex flex-col gap-1.5">
          <li
            v-for="(quote, index) in sub.quotes ?? []"
            :key="`q-${index}`"
            class="text-muted-foreground border-border border-l-2 pl-2 text-xs leading-snug"
          >
            {{ quote }}
          </li>
          <li
            v-for="(note, index) in sub.notes ?? []"
            :key="`n-${index}`"
            class="text-muted-foreground text-xs italic leading-snug"
          >
            {{ note }}
          </li>
        </ul>

        <p v-if="sub.harvest_note" class="text-muted-foreground mt-2 text-xs italic leading-snug" data-testid="research-coverage-harvest-note">
          {{ sub.harvest_note }}
        </p>

        <div v-if="sub.passages && sub.passages.length > 0" class="mt-2">
          <p class="text-muted-foreground text-[0.65rem] uppercase tracking-wide">Passages</p>
          <ul class="mt-1 flex flex-col gap-1">
            <li
              v-for="passage in sub.passages"
              :key="passage.chunk_id"
              class="text-xs leading-snug"
            >
              <span class="font-medium">{{ passage.title }}</span>
              <span v-if="(passage.authors ?? []).length > 0" class="text-muted-foreground">
                · {{ (passage.authors ?? []).join(', ') }}
              </span>
              <p v-if="passage.quote" class="text-muted-foreground mt-0.5">
                {{ passage.quote }}
              </p>
            </li>
          </ul>
        </div>

        <div v-if="(sub.review_gaps ?? []).length > 0" class="mt-2">
          <p class="text-muted-foreground text-[0.65rem] uppercase tracking-wide">Review gaps</p>
          <ul class="mt-1 list-disc pl-4 text-xs leading-snug">
            <li v-for="(gap, index) in sub.review_gaps ?? []" :key="`g-${index}`">
              {{ gap }}
            </li>
          </ul>
        </div>
      </section>

      <section
        v-if="reviewGaps.length > 0"
        class="border-border rounded-md border p-3"
        data-testid="research-coverage-review-gaps"
      >
        <p class="text-muted-foreground text-xs uppercase tracking-wide">Review gaps</p>
        <ul class="mt-1 list-disc pl-4 text-xs leading-snug">
          <li v-for="(gap, index) in reviewGaps" :key="`rg-${index}`">
            {{ gap }}
          </li>
        </ul>
      </section>
    </div>
  </ResearchDock>
</template>
