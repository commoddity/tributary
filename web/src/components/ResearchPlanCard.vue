<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { CircleHelpIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { METHOD_EXPLAINER, METHOD_HINT, METHOD_REWORK, methodLabel } from '@/lib/method-label'
import { relationWords } from '@/lib/plan-graph'

/**
 * A research plan, rendered as something a person reads rather than a database
 * form.
 *
 * The earlier screen showed fifteen concepts as editable inputs with raw ids
 * (`c_two_mechanisms`) and a seven-option select per relation, which read as
 * gibberish: copying the page concatenated every option. Here every id is gone
 * from the page, each relation is a sentence, and the only controls are the
 * decisions a person actually makes at a checkpoint.
 *
 * The question is not repeated. The plan arrives directly under the reader's own
 * message, so restating it made the card look like a new question rather than an
 * answer to the one on screen.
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
type PlanConcept = {
  id?: string
  term: string
  kind?: string
  period?: string
  sense?: string
  /** A few words for the diagram node, deliberately unlike `sense`. */
  gloss?: string
}
type PlanRelation = {
  from: string
  to: string
  relation: string
  sentence: string
  /** One sentence on what the relation means, shown under the bullet. */
  why?: string
}
type PlanWork = { title: string; author?: string; year?: number; in_corpus: boolean }
type PlanMethod = { name: string; description?: string; when_to_use?: string }
/** isSource reports whether a concept names a work or a person, not an idea. */
function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const props = defineProps<{
  method: string
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  /** The works and authors the plan is grounded in, resolved by the server. */
  works?: PlanWork[]
  /** Whether the job still waits for approval. */
  editable: boolean
  /** True once the plan has been approved and the buttons no longer act. */
  spent?: boolean
  busy?: boolean
  /** The methods the server will accept, for the picker. */
  methods?: PlanMethod[]
}>()

const emit = defineEmits<{
  start: []
  /** A change the reader typed, in their own words. */
  edit: [instruction: string]
  /** A different method, chosen from the list the server offers. */
  method: [name: string]
}>()

const concepts = computed(() => props.concepts ?? [])
/** ideas are what the research is about; sources are what it reads. */
const ideas = computed(() => concepts.value.filter((concept) => !isSource(concept)))
const works = computed(() => props.works ?? [])
/**
 * Two lists, because they are two different promises. A work the corpus holds
 * will be read; a work it does not hold is named because the question turns on
 * it, and saying so plainly is the only honest way to list it. The old
 * "(not in the corpus)" read as a broken source.
 */
const heldWorks = computed(() => works.value.filter((work) => work.in_corpus))
const backgroundWorks = computed(() => works.value.filter((work) => !work.in_corpus))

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
const methodChoices = computed(() => props.methods ?? [])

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

/** readableRelations is what the "How the ideas connect" list renders. */
const readableRelations = computed(() =>
  relations.value.map((relation) => ({
    termFrom: terms.value.get(relation.from) ?? '',
    termTo: terms.value.get(relation.to) ?? '',
    relation: relation.relation,
    why: (relation.why ?? '').trim(),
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

/** methodLine names what the chosen method does, so the picker is not opaque. */
const chosenMethod = computed(() =>
  methodChoices.value.find((item) => item.name === props.method),
)

/**
 * methodDescription is the one sentence saying what the method does.
 *
 * It is always on the page, not only in a tooltip: a reader confirming what the
 * current method is should not have to hover to find out.
 */
const methodDescription = computed(() => (chosenMethod.value?.description ?? '').trim())

/**
 * methodDescriptionOf is what a method does, for the tooltip's list.
 *
 * It reads `description`, not `when_to_use`: the tooltip's job is to say what
 * each method *is*, while "when to use it" is a judgement the reader is making
 * for themselves. Falling back to `when_to_use` keeps an operator's file useful
 * when it supplies only one of the two.
 */
function methodDescriptionOf(choice: PlanMethod): string {
  const description = (choice.description ?? '').trim()
  return description !== '' ? description : (choice.when_to_use ?? '').trim()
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
    <div>
      <h2 class="font-display text-sm tracking-[0.18em] uppercase">Research Plan</h2>
      <p class="text-muted-foreground mt-1 text-xs italic">
        Read the plan below before anything is retrieved, and tell me if it points the wrong way.
      </p>
    </div>

    <div class="mt-4">
      <SectionHeading title="What I will investigate" />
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
    </div>

    <div v-if="ideas.length > 0" class="mt-6">
      <SectionHeading title="The ideas in play" note="Each term is what the plan means by it here." />
      <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-concepts">
        <li v-for="concept in ideas" :key="concept.term + (concept.sense ?? '')">
          <span class="font-medium">{{ concept.term }}</span>
          <span v-if="conceptDetail(concept)" class="text-muted-foreground"> — {{ conceptDetail(concept) }}</span>
          <!-- Shown rather than left blank: a missing definition is the plan
               being thin, and silently omitting it hides that. -->
          <span v-else class="text-muted-foreground/70 italic"> — no definition given</span>
        </li>
      </ul>
    </div>

    <div v-if="graphConcepts.length > 0 || relations.length > 0" class="mt-6">
      <SectionHeading
        title="How the ideas connect"
        note="The diagram is the shape of the argument; the list below says what each arrow claims."
      />
      <ResearchPlanGraph
        v-if="graphConcepts.length > 0"
        :concepts="graphConcepts"
        :relations="relations"
        class="mt-3"
      />
      <ul v-if="relations.length > 0" class="mt-3 flex flex-col gap-2 text-sm" data-testid="research-plan-relations">
        <li v-for="relation in readableRelations" :key="relation.fallback">
          <template v-if="relation.termFrom && relation.termTo">
            <span class="flex flex-wrap items-baseline gap-1.5">
              <span class="font-medium">{{ relation.termFrom }}</span>
              <span class="text-muted-foreground flex items-baseline gap-1">
                <span aria-hidden="true">→</span>
                <span class="italic">{{ relationWords(relation.relation) }}</span>
                <span aria-hidden="true">→</span>
              </span>
              <span class="font-medium">{{ relation.termTo }}</span>
            </span>
            <span v-if="relation.why" class="text-muted-foreground mt-0.5 block text-xs">{{ relation.why }}</span>
          </template>
          <span v-else class="text-muted-foreground">{{ relation.fallback }}</span>
        </li>
      </ul>
    </div>

    <div v-if="heldWorks.length > 0" class="mt-6">
      <SectionHeading title="Sources it will read" note="Works in this library. Each claim in the report cites one." />
      <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-works">
        <li v-for="work in heldWorks" :key="work.title">
          <span class="font-medium italic">{{ work.title }}</span>
          <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
          <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
        </li>
      </ul>
    </div>

    <div v-if="backgroundWorks.length > 0" class="mt-6">
      <SectionHeading
        title="Background"
        note="Named because the question turns on it, but not in this library — it will not be searched."
      />
      <ul class="mt-2 flex list-disc flex-col gap-1.5 pl-5 text-sm" data-testid="research-plan-background">
        <li v-for="work in backgroundWorks" :key="work.title">
          <span class="font-medium italic">{{ work.title }}</span>
          <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
        </li>
      </ul>
    </div>

    <div class="mt-6 flex flex-col gap-3 border-t pt-4">
      <div class="flex w-full flex-col gap-1.5" data-testid="research-plan-method">
        <span class="font-display text-xs tracking-[0.14em] uppercase">Method</span>

        <!-- What a method is for, always on the page above the control rather
             than behind a hover. A reader deciding whether to change it should
             not have to discover a tooltip first. -->
        <p class="text-muted-foreground text-xs" data-testid="research-plan-method-explainer">
          {{ METHOD_EXPLAINER }}
        </p>
        <!-- What pressing it costs. Without this a reader does not know the
             questions are rewritten, which is surprising the first time. -->
        <p class="text-muted-foreground/80 text-xs italic" data-testid="research-plan-method-rework">
          {{ METHOD_REWORK }}
        </p>

        <!-- The select and the chosen method's description sit side by side: the
             description labels the selection, so putting it underneath made it
             read as a second, unrelated note. -->
        <div class="flex flex-col gap-1.5 sm:flex-row sm:items-start sm:gap-3">
          <select
            id="research-method"
            class="border-input focus-visible:border-ring w-full max-w-xs shrink-0 rounded-md border bg-transparent px-2 py-1.5 text-sm"
            :value="method"
            :disabled="!editable || busy"
            @change="emit('method', ($event.target as HTMLSelectElement).value)"
          >
            <!-- The value is the slug the server accepts; the label is the phrase
                 a reader can choose between. Showing "literature-review" asked
                 someone to pick an identifier. -->
            <option v-for="choice in methodChoices" :key="choice.name" :value="choice.name">
              {{ methodLabel(choice.name) }}
            </option>
            <option v-if="!methodChoices.some((choice) => choice.name === method)" :value="method">
              {{ methodLabel(method) }}
            </option>
          </select>
          <!-- What the chosen method does, beside the control rather than below
               it, so it reads as the label for the current selection. -->
          <span
            v-if="methodDescription"
            class="text-muted-foreground text-xs leading-snug sm:pt-1.5"
            data-testid="research-plan-method-what"
          >
            {{ methodDescription }}
          </span>
        </div>

        <!-- A real tooltip trigger: a native `title` on a span does not open on
             hover in practice, which is why the previous one looked dead. It
             lists what each method does, which is a comparison and so belongs on
             demand. -->
        <TooltipProvider :ignore-non-keyboard-focus="true">
          <Tooltip>
            <TooltipTrigger as-child>
              <button
                type="button"
                class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 flex w-full items-center gap-1 text-left text-xs underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:outline-none"
                aria-label="What each method does"
                data-testid="research-plan-method-hint"
              >
                <CircleHelpIcon class="size-3.5 shrink-0" aria-hidden="true" />
                <span>{{ METHOD_HINT }}</span>
              </button>
            </TooltipTrigger>
            <TooltipContent class="max-w-80" data-testid="research-plan-method-tooltip">
              <ul class="flex flex-col gap-1.5">
                <li v-for="choice in methodChoices" :key="choice.name" class="text-xs leading-snug">
                  <span class="font-medium">{{ methodLabel(choice.name) }}</span>
                  <span class="text-background/70"> — {{ methodDescriptionOf(choice) }}</span>
                </li>
              </ul>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>

      <!-- The decisions sit at the bottom right of the card, under the method
           control they act on. They used to be top-aligned beside it, which put
           the card's two most important buttons in its least expected place. -->
      <div v-if="editable && !editing" class="flex flex-wrap justify-end gap-2">
        <Button type="button" :disabled="busy" @click="emit('start')">Start research</Button>
        <Button type="button" variant="outline" :disabled="busy" @click="beginEdit">Change something</Button>
      </div>
      <p
        v-else-if="spent"
        class="text-muted-foreground text-right text-xs italic"
        data-testid="research-plan-spent"
      >
        This plan has been approved, so these controls no longer apply.
      </p>
    </div>

    <form v-if="editable && editing" class="mt-3 flex flex-col gap-2" @submit.prevent="submitEdit">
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

    <!-- No change note. The card shows the plan, so a sentence saying "I replaced
         7 questions and removed 2 ideas and switched the method" described a diff
         of something the reader can see, in counts they cannot act on. -->
  </section>
</template>
