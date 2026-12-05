<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'

import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { ChevronRightIcon } from '@lucide/vue'

/**
 * A research plan, rendered as something a person reads rather than a database
 * form.
 *
 * The earlier screen showed fifteen concepts as editable inputs with raw ids
 * (`c_two_mechanisms`) and a seven-option select per relation, which read as
 * gibberish: copying the page concatenated every option. Here every id is gone
 * from the page, each relation is a sentence, and the only controls are the two
 * decisions a person actually makes at a checkpoint.
 *
 * The search queries are not on the page. They are instructions to the
 * retrieval layer, and showing them made the checkpoint look like a technical
 * dump. Each sub-question carries a rationale instead, which is the part a
 * person can actually judge.
 */
type PlanSubQuestion = { id: string; text: string; rationale?: string }
// The kind is still part of the payload, because the server uses it to decide
// whether a concept is a named work worth scoping to. The card does not show it.
type PlanConcept = { term: string; kind?: string; period?: string; sense?: string }
type PlanRelation = { from: string; to: string; relation: string; sentence: string }

const props = defineProps<{
  question: string
  method: string
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  /** Whether the job still waits for approval. */
  editable: boolean
  busy?: boolean
  /** Why the plan changed last time, when an edit was applied. */
  changeNote?: string
}>()

const emit = defineEmits<{
  start: []
  /** A change the reader typed, in their own words. */
  edit: [instruction: string]
}>()

const concepts = computed(() => props.concepts ?? [])
const relations = computed(() => props.relations ?? [])
const subQuestions = computed(() => props.subQuestions ?? [])

/**
 * The edit box is where "Change something" leads. The button used to emit an
 * event that only set a mode already set, so clicking it did nothing visible —
 * the reader was left looking at an unchanged page.
 */
const editing = ref(false)
const instruction = ref('')
const editBox = ref<HTMLTextAreaElement | null>(null)
/**
 * The supporting sections start collapsed.
 *
 * The plan's job is to let a person check that the research points the right
 * way; the questions are that, and the concept list is background. Left open,
 * the list pushed the questions off the top of the screen, so the least
 * actionable part of the plan was the only part visible.
 */
const detailsOpen = ref(false)

async function beginEdit() {
  editing.value = true
  await nextTick()
  editBox.value?.focus()
}

function cancelEdit() {
  editing.value = false
  instruction.value = ''
}

function submitEdit() {
  const text = instruction.value.trim()
  if (text === '') {
    return
  }
  emit('edit', text)
  instruction.value = ''
  editing.value = false
}

/**
 * conceptLine renders one idea the way a reader would say it.
 *
 * The kind used to be printed in parentheses — "Africa (place)", "Rodney
 * (actor)" — which is the model's schema leaking onto the page: a reader learns
 * nothing from being told that a place is a place. The sense is kept because it
 * is the only part that carries meaning when one term has two readings, and the
 * period only when it is not already obvious from the term.
 */
function conceptLine(concept: PlanConcept): string {
  const head = concept.term
  const details: string[] = []
  if (concept.period && concept.period.trim() !== '' && !head.includes(concept.period)) {
    details.push(concept.period)
  }
  const withDetails = details.length > 0 ? `${head} (${details.join(', ')})` : head
  return concept.sense ? `${withDetails} — ${concept.sense}` : withDetails
}
</script>

<template>
  <section class="border-border rounded-lg border p-4" data-testid="research-plan">
    <p class="text-sm leading-relaxed">
      Here is how I would answer that. Read it before anything is retrieved, and tell me if the plan
      points the wrong way.
    </p>

    <!-- The question is repeated here on purpose. The plan arrives as its own
         turn, and a reader scrolling back needs to see what was asked without
         hunting for the message above. -->
    <p v-if="question" class="text-muted-foreground mt-2 text-sm italic" data-testid="research-plan-question">
      “{{ question }}”
    </p>

    <h3 class="mt-4 text-sm font-semibold">What I will investigate</h3>
    <ol class="mt-2 flex list-decimal flex-col gap-3 pl-5 text-sm" data-testid="research-plan-questions">
      <li v-for="(sub, index) in subQuestions" :key="sub.id">
        <span>{{ sub.text }}</span>
        <span
          v-if="sub.rationale"
          class="text-muted-foreground mt-0.5 block text-xs"
          data-testid="research-plan-rationale"
        >
          {{ sub.rationale }}
        </span>
        <span class="sr-only">Question {{ index + 1 }}</span>
      </li>
    </ol>

    <template v-if="concepts.length > 0 || relations.length > 0">
      <Collapsible v-model:open="detailsOpen" class="mt-4">
        <CollapsibleTrigger
          class="text-muted-foreground hover:text-foreground flex items-center gap-1 text-xs"
          data-testid="research-plan-details"
        >
          <ChevronRightIcon class="size-3.5 transition-transform" />
          <span v-if="detailsOpen">Hide the ideas and how they connect</span>
          <span v-else>Show the ideas and how they connect</span>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <template v-if="concepts.length > 0">
            <h3 class="mt-3 text-sm font-semibold">The ideas in play</h3>
            <ul class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-sm" data-testid="research-plan-concepts">
              <li v-for="concept in concepts" :key="concept.term + (concept.sense ?? '')">
                {{ conceptLine(concept) }}
              </li>
            </ul>
          </template>

          <template v-if="relations.length > 0">
            <h3 class="mt-4 text-sm font-semibold">How they connect</h3>
            <ul class="mt-2 flex flex-col gap-1 text-sm" data-testid="research-plan-relations">
              <li v-for="relation in relations" :key="relation.sentence">
                {{ relation.sentence }}
              </li>
            </ul>
          </template>
        </CollapsibleContent>
      </Collapsible>
    </template>

    <p class="text-muted-foreground mt-4 text-xs">
      Method: {{ method }}.
      <span v-if="changeNote">{{ changeNote }}</span>
    </p>

    <div v-if="editable && !editing" class="mt-4 flex flex-wrap gap-2">
      <Button type="button" :disabled="busy" @click="emit('start')">Start research</Button>
      <Button type="button" variant="outline" :disabled="busy" @click="beginEdit">
        Change something
      </Button>
    </div>

    <form v-if="editable && editing" class="mt-4 flex flex-col gap-2" @submit.prevent="submitEdit">
      <label class="text-sm font-medium" for="research-change">What should change?</label>
      <textarea
        id="research-change"
        ref="editBox"
        v-model="instruction"
        data-testid="research-plan-instruction"
        rows="2"
        class="border-input focus-visible:border-ring w-full resize-y rounded-md border bg-transparent px-3 py-2 text-sm"
        placeholder="Drop the third question and ask about the chapter instead."
      />
      <div class="flex flex-wrap gap-2">
        <Button type="submit" :disabled="busy || instruction.trim() === ''">Apply the change</Button>
        <Button type="button" variant="ghost" :disabled="busy" @click="cancelEdit">Cancel</Button>
      </div>
    </form>
  </section>
</template>
