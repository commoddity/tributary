<script setup lang="ts">
import { computed } from 'vue'

import { askedDisagreement, followUpAsk } from '@/lib/continue-prompt'

const props = defineProps<{
  content: string
}>()

const ask = computed(() => followUpAsk(props.content))
const hasAims = computed(
  () => ask.value.disagreements.length > 0 || ask.value.openQuestions.length > 0,
)
const disagreementCards = computed(() =>
  ask.value.disagreements.map((aim) => ({ aim, parsed: askedDisagreement(aim) })),
)
</script>

<template>
  <div
    v-if="ask.question !== '' || hasAims"
    class="flex flex-col gap-2"
    data-testid="follow-up-asked"
  >
    <div
      v-if="ask.question !== ''"
      class="border-border bg-muted/40 rounded-md border px-3 py-2 text-sm"
      aria-readonly="true"
      data-testid="follow-up-asked-question"
    >
      <p class="text-muted-foreground text-xs font-medium">
        This research report is focused on answering your question.
      </p>
      <p class="mt-1">{{ ask.question }}</p>
    </div>

    <ul
      v-if="disagreementCards.length > 0"
      class="flex flex-col gap-2"
      data-testid="follow-up-asked-disagreements"
    >
      <li
        v-for="card in disagreementCards"
        :key="card.aim"
        class="border-border bg-background/70 rounded-md border px-3 py-2 text-sm"
        aria-readonly="true"
        data-testid="follow-up-asked-disagreement"
      >
        <p class="text-muted-foreground text-xs font-medium">
          This research report is focused on resolving this disagreement.
        </p>
        <template v-if="card.parsed">
          <p v-if="card.parsed.subject" class="mt-1 font-medium">{{ card.parsed.subject }}</p>
          <div class="mt-2 grid gap-2 sm:grid-cols-2">
            <div class="rounded border border-emerald-300/70 bg-emerald-50/50 px-2.5 py-1.5 dark:border-emerald-700/60 dark:bg-emerald-950/30">
              <p class="text-[10px] font-semibold tracking-[0.12em] text-emerald-800/80 uppercase dark:text-emerald-300/80">
                The claim
              </p>
              <p class="mt-0.5">{{ card.parsed.claim }}</p>
            </div>
            <div class="rounded border border-red-300/60 bg-red-50/40 px-2.5 py-1.5 dark:border-red-800/50 dark:bg-red-950/20">
              <p class="text-[10px] font-semibold tracking-[0.12em] text-red-800/80 uppercase dark:text-red-300/80">
                Against
              </p>
              <p class="mt-0.5">{{ card.parsed.against }}</p>
            </div>
          </div>
        </template>
        <p v-else class="mt-1">{{ card.aim }}</p>
      </li>
    </ul>

    <ul
      v-if="ask.openQuestions.length > 0"
      class="flex flex-col gap-2"
      data-testid="follow-up-asked-open-questions"
    >
      <li
        v-for="question in ask.openQuestions"
        :key="question"
        class="border-sky-200 bg-background/70 rounded-md border px-3 py-2 text-sm dark:border-sky-800/60"
        aria-readonly="true"
        data-testid="follow-up-asked-open-question"
      >
        <p class="text-muted-foreground text-xs font-medium">
          This research report is focused on answering this open question.
        </p>
        <p class="mt-1">{{ question }}</p>
      </li>
    </ul>
  </div>
</template>
