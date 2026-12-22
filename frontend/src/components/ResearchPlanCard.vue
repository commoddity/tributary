<script setup lang="ts">
import { computed } from 'vue'

import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import { Button } from '@/components/ui/button'
import { relationWords } from '@/lib/plan-graph'

type PlanSubQuestion = { id: string; text: string; rationale?: string }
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

/** isSource reports whether a concept names a work or a person, not an idea. */
function isSource(concept: PlanConcept): boolean {
  const kind = (concept.kind ?? '').toLowerCase().trim()
  return kind === 'work' || kind === 'actor'
}

const props = defineProps<{
  subQuestions: PlanSubQuestion[]
  concepts: PlanConcept[]
  relations: PlanRelation[]
  /** The works and authors the plan is grounded in, resolved by the server. */
  works?: PlanWork[]
  /** scoped is whether the harvest searches only the named works. */
  scoped?: boolean
  /** focusOnly is the reader's own choice, which reports when it could not be honoured. */
  focusOnly?: boolean
  expected?: PlanWork[]
  /** focusSuggestions are corpus works found during planning, split by kind. */
  focusSuggestions?: {
    books?: { title: string; author?: string; year?: number; in_corpus?: boolean }[]
    articles?: { title: string; author?: string; year?: number; in_corpus?: boolean }[]
    summary?: string
    loading?: boolean
    none_reason?: string
  } | null
  /** True once the plan has been approved, so the card says so. */
  spent?: boolean
  failed?: boolean
  pendingAdded?: string[]
  pendingRemoved?: string[]
}>()

const emit = defineEmits<{
  addWork: [title: string]
}>()

const concepts = computed(() => props.concepts ?? [])
/** ideas are what the research is about; sources are what it reads. */
const ideas = computed(() => concepts.value.filter((concept) => !isSource(concept)))
const works = computed(() => props.works ?? [])
const pendingAdded = computed(() => props.pendingAdded ?? [])
const pendingRemoved = computed(() => props.pendingRemoved ?? [])
const heldWorks = computed(() =>
  works.value.filter((work) => work.in_corpus && !pendingRemoved.value.includes(work.title)),
)
const removedWorks = computed(() =>
  works.value.filter((work) => work.in_corpus && pendingRemoved.value.includes(work.title)),
)
const addedWorks = computed(() => {
  const held = new Set(works.value.map((work) => work.title.toLowerCase()))
  const seen = new Set<string>()
  return pendingAdded.value.filter((title) => {
    const key = title.trim().toLowerCase()
    if (key === '' || held.has(key) || seen.has(key)) return false
    seen.add(key)
    return true
  })
})
const backgroundWorks = computed(() => works.value.filter((work) => !work.in_corpus))

/** expectedWorks excludes the reader's focus, and is empty under confinement: a
 * closed search cannot return anything the focus list does not already hold. */
const expectedWorks = computed(() => {
  if (props.scoped) return []
  const named = new Set(works.value.map((work) => work.title.toLowerCase()))
  return (props.expected ?? []).filter((work) => !named.has(work.title.toLowerCase()))
})

/** suggestedBooks and suggestedArticles exclude works already named in the plan. */
const suggestedBooks = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return (props.focusSuggestions?.books ?? []).filter((work) => !named.has(work.title.trim().toLowerCase()))
})
const suggestedArticles = computed(() => {
  const named = new Set(works.value.map((work) => work.title.trim().toLowerCase()))
  return (props.focusSuggestions?.articles ?? []).filter((work) => !named.has(work.title.trim().toLowerCase()))
})
const hasFocusSuggestions = computed(
  () =>
    suggestedBooks.value.length > 0 ||
    suggestedArticles.value.length > 0 ||
    Boolean(props.focusSuggestions?.summary) ||
    Boolean(props.focusSuggestions?.none_reason) ||
    Boolean(props.focusSuggestions?.loading),
)

const hasNamedWorks = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0,
)

/** namedWorksNote is the promise the harvest will actually keep, which is the one
 * thing this note exists for. */
const namedWorksNote = computed(() => {
  if (props.scoped) {
    return 'The research reads only these works, and every claim cites one of them.'
  }
  if (props.focusOnly) {
    return 'You asked to search only these works, but the library does not hold them all, so the search also ranges over the corpus.'
  }
  return 'These works are read as well as the corpus, so the report may also cite works this list does not show.'
})

/** namedWorksEmptyNote is the case a survey question produces. */
const namedWorksEmptyNote =
  'This plan is about a topic rather than particular texts, so the search ranges over the whole library and cites whatever it finds.'

const hasSourcesSection = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0 ||
    // The preview alone is reason enough to show the section. A survey plan names
    // no works at all, so without this the card hid the only list that told the
    // reader what would be read.
    expectedWorks.value.length > 0,
)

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

    <div v-if="hasSourcesSection" class="mt-6">
      <!-- Three different things were all called "sources", which confused even
           the person who built this. They are now named for what they are:

             Named works      the works the plan chose, by title
             Search results   what the corpus returns for this plan's ideas
             Cited            what the report actually quoted

           "Source" is reserved for the third. The heading says what the list IS
           rather than what it will do, because a plan naming several works the
           library lacks does not confine the search to them — it stops confining
           it at all — so "sources it will read" was a promise the harvest could
           not keep. -->
      <SectionHeading
        :title="hasNamedWorks ? 'Focus works' : 'No focus works'"
        :note="hasNamedWorks ? namedWorksNote : namedWorksEmptyNote"
      />
      <!-- Read-only, like every other section here. Every control lives in the
           Modify plan panel docked above the composer, so "what the plan says"
           and "what I can change" are never mixed on the page. Pending changes
           are shown here anyway, because a reader who scrolled back to the plan
           should see them in the section they affect. -->
      <ul
        v-if="hasNamedWorks"
        class="mt-2 flex flex-col gap-1.5 text-sm"
        data-testid="research-plan-works"
      >
        <li v-for="work in removedWorks" :key="'rm-' + work.title" class="flex items-baseline gap-2">
          <span class="font-medium italic line-through opacity-50">{{ work.title }}</span>
          <span class="text-muted-foreground/70 text-xs italic">will be removed</span>
        </li>
        <li v-for="work in heldWorks" :key="work.title">
          <span class="font-medium italic">{{ work.title }}</span>
          <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
          <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
        </li>
        <li v-for="title in addedWorks" :key="'add-' + title">
          <span class="font-medium italic">{{ title }}</span>
          <span class="text-muted-foreground/70 ml-1 text-xs italic">(will be added)</span>
        </li>
      </ul>
      <!-- Works the library lacks are a note, not a section.
           They were a heading of their own, which made "a book we hold" and "a
           book we do not" look like two categories of source. They are not: one
           is a source and one is a gap, and a gap in the middle of the sources
           is better said in one line than given a title that implies it belongs
           among them. It also stopped appearing whenever the planner named
           something the corpus merely lacked a row for, which was usually a
           defect rather than a fact about the question. -->
      <!-- The corpus's own answer, under the plan's stated sources.
           The list above is what the plan named; this is what a search on the
           plan's ideas actually returns. For a survey question the first is nearly
           empty and this is the useful one, so it is labelled as the expectation
           rather than presented as another promise. -->
      <!-- Same heading component as every other section. It was a plain paragraph
           here, so the one block that explains where citations come from was the
           only part of the card without a heading a reader could scan to. -->
      <SectionHeading
        v-if="expectedWorks.length > 0"
        class="border-border mt-3"
        title="Search results"
        note="What this library returns for the plan's ideas right now. The report cites from the evidence these lead to, so this is the shape of what will be cited rather than a complete list."
        data-testid="research-plan-expected"
      >
        <ul class="text-muted-foreground mt-1.5 flex flex-col gap-1 text-xs">
          <li v-for="work in expectedWorks" :key="work.title" class="flex gap-1.5">
            <span aria-hidden="true">·</span>
            <span class="min-w-0">
              <span class="italic">{{ work.title }}</span>
              <span v-if="work.author"> — {{ work.author }}</span>
              <span v-if="work.year">, {{ work.year }}</span>
            </span>
          </li>
        </ul>
      </SectionHeading>
      <p
        v-if="backgroundWorks.length > 0"
        class="text-muted-foreground mt-2 text-xs italic"
        data-testid="research-plan-missing-works"
      >
        {{ scoped ? 'Not in this library, so they cannot be read:' : 'Not in this library, so they are not read directly:' }}
        <span v-for="(work, index) in backgroundWorks" :key="work.title">
          {{ work.title }}<span v-if="index < backgroundWorks.length - 1">, </span>
        </span>.
      </p>
    </div>

    <div v-if="hasFocusSuggestions" class="mt-6" data-testid="research-plan-focus-suggestions">
      <SectionHeading
        title="Suggested focus works"
        note="Books and articles the library offers for this plan, with why they may help."
      />
      <p
        v-if="focusSuggestions?.loading"
        class="text-muted-foreground mt-2 text-xs"
        data-testid="research-plan-focus-card-loading"
      >
        Searching the library for relevant books and articles…
      </p>
      <template v-else>
        <p
          v-if="focusSuggestions?.summary"
          class="text-muted-foreground mt-2 text-xs"
          data-testid="research-plan-focus-card-summary"
        >
          {{ focusSuggestions.summary }}
        </p>
        <p
          v-else-if="suggestedBooks.length === 0 && suggestedArticles.length === 0 && focusSuggestions?.none_reason"
          class="text-muted-foreground mt-2 text-xs italic"
          data-testid="research-plan-focus-card-none"
        >
          {{ focusSuggestions.none_reason }}
        </p>
        <div v-if="suggestedBooks.length > 0" class="mt-2 flex flex-col gap-1" data-testid="research-plan-focus-card-books">
          <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase">Books</span>
          <ul class="flex flex-col gap-1.5 text-sm">
            <li v-for="work in suggestedBooks" :key="'cb-' + work.title" class="flex items-start justify-between gap-2">
              <span class="min-w-0">
                <span class="font-medium italic">{{ work.title }}</span>
                <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
              </span>
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="h-6 shrink-0 px-2 text-xs"
                :aria-label="`Add ${work.title} as a focus work`"
                :disabled="spent || failed"
                data-testid="research-plan-focus-card-add-book"
                @click="emit('addWork', work.title)"
              >
                +
              </Button>
            </li>
          </ul>
        </div>
        <div v-if="suggestedArticles.length > 0" class="mt-2 flex flex-col gap-1" data-testid="research-plan-focus-card-articles">
          <span class="text-muted-foreground text-[0.65rem] tracking-[0.12em] uppercase">Articles</span>
          <ul class="flex flex-col gap-1.5 text-sm">
            <li v-for="work in suggestedArticles" :key="'ca-' + work.title" class="flex items-start justify-between gap-2">
              <span class="min-w-0">
                <span class="font-medium italic">{{ work.title }}</span>
                <span v-if="work.author" class="text-muted-foreground"> — {{ work.author }}</span>
                <span v-if="work.year" class="text-muted-foreground">, {{ work.year }}</span>
              </span>
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="h-6 shrink-0 px-2 text-xs"
                :aria-label="`Add ${work.title} as a focus work`"
                :disabled="spent || failed"
                data-testid="research-plan-focus-card-add-article"
                @click="emit('addWork', work.title)"
              >
                +
              </Button>
            </li>
          </ul>
        </div>
      </template>
    </div>

    <p
      v-if="failed"
      class="text-muted-foreground mt-6 border-t pt-4 text-xs italic"
      data-testid="research-plan-failed"
    >
      This research stopped before it could finish, so this plan can no longer be
      started. Asking the question again is the way forward.
    </p>
    <p
      v-else-if="spent"
      class="text-muted-foreground mt-6 border-t pt-4 text-xs italic"
      data-testid="research-plan-spent"
    >
      This plan has been approved, so these controls no longer apply.
    </p>
  </section>
</template>
