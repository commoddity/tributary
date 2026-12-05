<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'

import { Button } from '@/components/ui/button'
import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import { relationWords } from '@/lib/plan-graph'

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
// whether a concept is a named work worth scoping to. The card uses it to keep
// works and authors out of the ideas list: an author is not an idea to
// investigate, it is the source the ideas are read in.
type PlanConcept = { id?: string; term: string; kind?: string; period?: string; sense?: string }
type PlanRelation = { from: string; to: string; relation: string; sentence: string }
type PlanWork = { title: string; author?: string; year?: number; in_corpus: boolean }

/** isSource reports whether a concept names a work or a person, not an idea. */
function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const props = defineProps<{
  question: string
  method: string
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  /** The works and authors the plan is grounded in, resolved by the server. */
  works?: PlanWork[]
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
/** ideas are what the research is about; sources are what it reads. */
const ideas = computed(() => concepts.value.filter((concept) => !isSource(concept)))
const sources = computed(() => props.works ?? [])

/**
 * graphConcepts is what the diagram draws: the ideas a relation touches.
 *
 * A work, an author, and a concept the plan named but never used are not part of
 * the argument the diagram exists to show. They have their own sections, and
 * drawing them as dashed orphans made the picture mostly empty space with two
 * boxes cut off at the bottom.
 */
const graphConcepts = computed(() => {
  const related = new Set<string>()
  for (const relation of props.relations ?? []) {
    related.add(relation.from)
    related.add(relation.to)
  }
  return ideas.value.filter((concept) => concept.id !== undefined && related.has(concept.id))
})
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
 * terms resolves a relation's concept ids to the words the reader saw.
 *
 * A relation arrives as `{from: "c3", to: "c5"}`. Showing either id would be the
 * old failure — `c_two_mechanisms` on the page — so the sentence is built from
 * the concepts, and a relation whose endpoints are missing falls back to the
 * server's own sentence rather than printing an id.
 */
const terms = computed(() => {
  const byID = new Map<string, string>()
  for (const concept of concepts.value) {
    if (concept.id) byID.set(concept.id, concept.term)
  }
  return byID
})

/** readableRelations is what the "How they connect" list renders. */
const readableRelations = computed(() =>
  relations.value.map((relation) => ({
    termFrom: terms.value.get(relation.from) ?? '',
    termTo: terms.value.get(relation.to) ?? '',
    relation: relation.relation,
    // A relation whose ends did not resolve keeps the server's sentence, which
    // was written from the stored plan and therefore has the words.
    fallback: relation.sentence,
  })),
)

/** conceptDetail is the part of an idea worth reading beside its name. */
function conceptDetail(concept: PlanConcept): string {
  const parts: string[] = []
  if (concept.sense && concept.sense.trim() !== '') parts.push(concept.sense.trim())
  // The period is information when the plan recorded one, and it is short.
  if (concept.period && concept.period.trim() !== '') parts.push(concept.period.trim())
  return parts.join(' · ')
}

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
      <h3 class="mt-4 text-sm font-semibold">How the ideas connect</h3>
      <!-- Shown always, not behind a chevron: it is the fastest way to see
           whether the plan points the right way, and hiding the most useful part
           of the page behind a disclosure was the wrong default.

           Only the ideas that are actually connected: a work, an author and an
           unrelated place are sources and background, not part of the argument
           the diagram is showing. They have their own sections below, and
           drawing them as dashed orphans made the picture mostly empty space. -->
      <ResearchPlanGraph
        v-if="graphConcepts.length > 0"
        :concepts="graphConcepts"
        :relations="relations"
        class="mt-2"
      />

      <template v-if="ideas.length > 0">
        <h3 class="mt-4 text-sm font-semibold">The ideas in play</h3>
        <!-- A bulleted list, because each idea is its own thing to check. Every
             idea carries what it means here: a bare label is not something a
             reader can agree or disagree with, and the planner is told to supply
             the sense for exactly that reason. -->
        <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-concepts">
          <li v-for="concept in ideas" :key="concept.term + (concept.sense ?? '')">
            <span class="font-medium">{{ concept.term }}</span>
            <span v-if="conceptDetail(concept)" class="text-muted-foreground"> — {{ conceptDetail(concept) }}</span>
            <!-- Shown rather than left blank: a missing definition is the plan
                 being thin, and silently omitting it hides that. -->
            <span v-else class="text-muted-foreground/70 italic"> — no definition given</span>
          </li>
        </ul>
      </template>

      <template v-if="sources.length > 0">
        <h3 class="mt-4 text-sm font-semibold">Sources it will read</h3>
        <!-- Works and authors, apart from the ideas: a source is not a thing to
             investigate, it is where the investigation reads. The year is the
             corpus record, so a wide question with several works says which
             edition of each. -->
        <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-works">
          <li v-for="work in sources" :key="work.title">
            <span class="font-medium italic">{{ work.title }}</span>
            <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
            <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
            <!-- A work the corpus does not hold is worth flagging: the plan is
                 asking about something outside the library. -->
            <span v-if="!work.in_corpus" class="text-muted-foreground/70"> (not in the corpus)</span>
          </li>
        </ul>
      </template>

      <template v-if="relations.length > 0">
        <h3 class="mt-4 text-sm font-semibold">How they connect</h3>
        <!-- The ideas in plain text and the connector in muted italics, joined by
             an arrow. Nothing here is a link, so nothing is blue: colouring the
             terms like links was the previous bug. -->
        <ul class="mt-2 flex flex-col gap-1 text-sm" data-testid="research-plan-relations">
          <li v-for="relation in readableRelations" :key="relation.fallback" class="flex flex-wrap items-baseline gap-1.5">
            <template v-if="relation.termFrom && relation.termTo">
              <span class="font-medium">{{ relation.termFrom }}</span>
              <span class="flex items-baseline gap-1 text-muted-foreground">
                <span aria-hidden="true">→</span>
                <span class="italic">{{ relationWords(relation.relation) }}</span>
              </span>
              <span class="font-medium">{{ relation.termTo }}</span>
            </template>
            <span v-else class="text-muted-foreground">{{ relation.fallback }}</span>
          </li>
        </ul>
      </template>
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
