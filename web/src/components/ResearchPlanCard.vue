<script setup lang="ts">
import { computed } from 'vue'

import ResearchPlanGraph from '@/components/ResearchPlanGraph.vue'
import SectionHeading from '@/components/SectionHeading.vue'
import { relationWords } from '@/lib/plan-graph'

/**
 * A research plan, rendered as something a person reads rather than a database
 * form.
 *
 * **This component is a document.** Everything here displays; nothing here is a
 * control. The rule for the whole checkpoint: the plan doc shows text, and
 * `ResearchModifyPlan.vue` is the config panel. A work listed here is prose — an
 * italic title with its author and year — not a bordered row, because a border
 * reads as "you can click this", and the place to click is the panel docked above
 * the composer.
 *
 * That split exists for two reasons. The card scrolls away with the transcript, so
 * a reader deciding what to ask next would lose the controls; and mixing prose with
 * inputs made it impossible to tell what the plan *is* from what could be changed
 * about it.
 *
 * The question is not repeated. The plan arrives directly under the reader's own
 * message, so restating it made the card look like a new question rather than an
 * answer to the one on screen.
 *
 * The search queries are not on the page. They are instructions to the retrieval
 * layer, and showing them made the checkpoint look like a technical dump. Each
 * sub-question carries a rationale instead, which is the part a person can judge.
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
  /**
   * True when the harvest will read only these works.
   *
   * False means the search stays corpus-wide and will cite sources this card never
   * named. The section's note used to promise that every claim cites one of the
   * works listed, which was true for a scoped plan and false for a survey: a reader
   * asked a synthesis question, saw one book listed, and got a report citing
   * seventeen works. The list was never wrong, the promise was.
   */
  scoped?: boolean
  /**
   * Works the corpus actually offers for this plan, found by searching its ideas.
   *
   * The list above only holds the works the PLAN named, which for a survey
   * question is one book or none — while the report cited thirty-eight. This is
   * what the reader was really asking for: the shape of what will be read.
   */
  expected?: PlanWork[]
  /** True once the plan has been approved, so the card says so. */
  spent?: boolean
  /**
   * True when the job this plan belongs to stopped before writing a report.
   *
   * The plan itself is still worth reading — it is what the reader approved — but
   * the checkpoint is over, so the card says so rather than leaving the dock to
   * offer a Start that the server will refuse.
   */
  failed?: boolean
  /**
   * Works the reader has staged for addition, and titles staged for removal.
   *
   * The panel owns the staging; the card shows it, so a reader who has scrolled
   * back to the plan sees the pending change in the section it affects rather
   * than only in the dock.
   */
  pendingAdded?: string[]
  pendingRemoved?: string[]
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
const pendingAdded = computed(() => props.pendingAdded ?? [])
const pendingRemoved = computed(() => props.pendingRemoved ?? [])
const heldWorks = computed(() =>
  works.value.filter((work) => work.in_corpus && !pendingRemoved.value.includes(work.title)),
)
const removedWorks = computed(() =>
  works.value.filter((work) => work.in_corpus && pendingRemoved.value.includes(work.title)),
)
/**
 * addedWorks excludes anything the plan already reads.
 *
 * A pending addition and a held work are the same thing once the write lands, so
 * the two lists briefly overlapped and the same book appeared twice — once with
 * its metadata and once as "(will be added)". The card is downstream of the
 * panel's staging and cannot know when that staging is stale, so it refuses to
 * print a duplicate rather than trusting its input.
 */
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

/** expectedWorks excludes anything already listed above, which is the reader's focus. */
const expectedWorks = computed(() => {
  const named = new Set(works.value.map((work) => work.title.toLowerCase()))
  return (props.expected ?? []).filter((work) => !named.has(work.title.toLowerCase()))
})

/**
 * hasSourcesSection is whether the plan's sources block holds anything useful.
 *
 * It includes works the library lacks, so a plan naming only a missing work still
 * shows the note explaining why nothing can be read. A multi-line `v-if` here was
 * silently false for that case and the whole section vanished, which is the worst
 * outcome: the reader saw neither the sources nor the reason there were none.
 */
/**
 * hasNamedWorks is whether the plan named any work at all.
 *
 * A survey question legitimately produces a plan with none: the corpus is the
 * subject, and the search finds its own sources. Without this the card printed a
 * "Sources it will read" heading over an empty list, which reads as a plan with no
 * sources rather than one aimed at everything.
 */
const hasNamedWorks = computed(
  () =>
    heldWorks.value.length > 0 ||
    removedWorks.value.length > 0 ||
    addedWorks.value.length > 0 ||
    backgroundWorks.value.length > 0,
)

/**
 * namedWorksNote explains what the named works mean for the search.
 *
 * The distinction is real and invisible unless said: when the corpus holds every
 * named work, the harvest reads only those; otherwise the search is corpus-wide and
 * the named ones get no special treatment. A reader deciding whether to approve
 * needs to know which of those they are getting.
 */
const namedWorksNote = computed(() =>
  props.scoped
    ? 'The research reads only these works, and every claim cites one of them.'
    : 'The works this question is about. The library does not hold them all, so the search is not limited to them — it ranges over the whole corpus.',
)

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
