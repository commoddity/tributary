<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDownIcon, ShuffleIcon } from '@lucide/vue'

import { METHOD_ORDER, methodLabel } from '@/lib/method-label'
import type { Suggestion, SuggestionPools } from '@/lib/research'

const props = defineProps<{
  /** pools is every method's examples, keyed by method slug. A missing method has none. */
  pools?: SuggestionPools
  counts?: { documents: number; books: number; articles: number }
}>()

const counter = computed(() => {
  const counts = props.counts
  if (!counts || counts.documents <= 0) {
    return ''
  }
  const parts: string[] = []
  const works = counts.documents === 1 ? '1 work' : `${counts.documents.toLocaleString()} works`
  parts.push(works)
  if (counts.books > 0) {
    parts.push(counts.books === 1 ? '1 book' : `${counts.books.toLocaleString()} books`)
  }
  if (counts.articles > 0) {
    parts.push(counts.articles === 1 ? '1 article' : `${counts.articles.toLocaleString()} articles`)
  }
  return parts.join(' · ')
})

const emit = defineEmits<{
  (e: 'stage', question: string, method: string, works: string[]): void
}>()

/** SuggestionPick is how many the empty state shows at once. */
const SuggestionPick = 3

/** methods are the three the client offers, whether or not each has a pool yet. */
const methods = METHOD_ORDER

const poolsOf = computed<SuggestionPools>(() => props.pools ?? {})

/** hasAny is whether any method has examples at all: with none the section is not drawn. */
const hasAny = computed(() => methods.some((method) => (poolsOf.value[method]?.length ?? 0) > 0))

/**
 * shown is each method's three for this session. A method's draw is made once and kept, so
 * switching away and back shows the same three rather than a fresh shuffle.
 */
const shown = ref<Record<string, Suggestion[]>>({})

/** active is the method the control has selected. */
const active = ref('')

function drawFrom(pool: Suggestion[], avoid: Suggestion[]): Suggestion[] {
  if (pool.length <= SuggestionPick) {
    return [...pool]
  }
  const blocked = new Set(avoid.map((item) => item.question))
  const fresh = pool.filter((item) => !blocked.has(item.question))
  // A pool of six or fewer cannot avoid three and still offer three, so it reorders instead.
  const from = fresh.length >= SuggestionPick ? fresh : pool
  const shuffled = [...from]
  for (let i = shuffled.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[shuffled[i], shuffled[j]] = [shuffled[j]!, shuffled[i]!]
  }
  return shuffled.slice(0, SuggestionPick)
}

/** fill draws a method's three if this session has none for it yet. */
function fill(method: string) {
  if (shown.value[method]?.length) return
  const pool = poolsOf.value[method] ?? []
  if (pool.length === 0) return
  shown.value = { ...shown.value, [method]: drawFrom(pool, []) }
}

/** reshuffle redraws the active method's three, avoiding the ones on screen. */
function reshuffle() {
  const method = active.value
  const pool = poolsOf.value[method] ?? []
  if (pool.length === 0) return
  shown.value = { ...shown.value, [method]: drawFrom(pool, shown.value[method] ?? []) }
}

function choose(method: string) {
  if ((poolsOf.value[method]?.length ?? 0) === 0) return
  active.value = method
  fill(method)
}

const current = computed<Suggestion[]>(() => shown.value[active.value] ?? [])

/** open is the section's own state: a reader who has seen the examples can put them away. */
const open = ref(true)

watch(
  () => props.pools,
  () => {
    shown.value = {}
    const first = methods.find((method) => (poolsOf.value[method]?.length ?? 0) > 0)
    active.value = first ?? ''
    if (first) fill(first)
  },
  { immediate: true, deep: true },
)

function stage(suggestion: Suggestion) {
  emit('stage', suggestion.question, active.value, suggestion.works ?? [])
}
</script>

<template>
  <!-- Wider than the transcript on purpose: 150% of the reading measure (the container is
       max-w-6xl, 72rem, against the transcript's max-w-3xl, 48rem), so three bubbles sit in
       one row as choices rather than stacking as a list. -->
  <div class="flex flex-col items-center gap-7" data-testid="new-research-session">
    <!-- 60% up from the old text-xs (0.75rem to 1.2rem): the heading names the screen, and at
         the small size it read as a label above the bubbles rather than as its title. -->
    <p class="font-display text-[1.2rem] leading-tight tracking-[0.14em] text-center uppercase">
      Start a new research session
    </p>

    <!-- The library's size, before the explanation: a question is worth asking when the
         reader can see there is something to answer it from.

         The line is always rendered with a reserved height. The counts arrive after the
         first paint, and a `v-if` here added ~44px when they did, pushing the heading,
         the paragraphs and the composer down — the shift the reader saw on every reload.
         An empty string keeps the row's height and draws nothing. -->
    <p
      class="text-muted-foreground min-h-4 text-xs tracking-wide tabular-nums"
      data-testid="corpus-counter"
    >
      {{ counter === '' ? '\u00a0' : `Corpus Size: ${counter}` }}
    </p>

    <div class="feathered-rule h-px w-full" aria-hidden="true" data-testid="rule-heading" />

    <p class="text-muted-foreground max-w-2xl text-center text-sm leading-relaxed text-balance">
      <em>Ask a question to start a new research session: a detailed plan that traces the contents of the corpus, expands the question into a detailed examination and suggests a list of sources. Before you ask, you can say what the question may read — the kinds of work, whether news outlets are included — and pick the method that shapes the answer. You keep full control to customize the plan and its sources before the research begins.</em>
    </p>

    <p class="text-muted-foreground max-w-2xl text-center text-sm leading-relaxed text-balance">
      The results returned by the tool remain faithful to the words of the human authors of the corpus, with each claim containing a concrete citation you can follow to its exact place in the original text. The goal is to trace arguments across a deep and wide body of work across many years, cultures and schools of thought.
    </p>

    <p class="text-muted-foreground max-w-2xl text-center text-sm leading-relaxed text-balance">
      This tool is here to help you find answers to questions other intellectuals have attempted to answer and inform your position from established research. This is not a tool that invents arguments or takes the place of reasoning; the guiding philosophy is <em><strong>"the system retrieves; the human thinks"</strong></em>.
    </p>

    <div class="feathered-rule h-px w-full" aria-hidden="true" data-testid="rule-explanation" />

    <!-- The examples are one bordered area on an off-colour surface rather than loose
         bubbles on the page: they are a set of suggestions, and the panel says so before
         the reader has to work it out from their shape. Open by default, because a reader
         who has never seen them needs them; the header puts them away once they have. -->
    <section
      v-if="hasAny"
      class="bg-muted/30 border-border w-full overflow-hidden rounded-xl border"
      data-testid="examples-panel"
    >
      <button
        type="button"
        class="hover:bg-muted/50 flex w-full items-center gap-2 px-4 py-3 text-left transition-colors"
        :aria-expanded="open"
        aria-controls="examples-body"
        data-testid="examples-toggle"
        @click="open = !open"
      >
        <ChevronDownIcon
          aria-hidden="true"
          class="text-muted-foreground size-4 shrink-0 transition-transform"
          :class="open ? '' : '-rotate-90'"
        />
        <span class="font-display text-xs tracking-[0.14em] uppercase">Example questions</span>
        <span class="text-muted-foreground ml-auto text-xs">
          {{ open ? 'Hide' : 'Show' }}
        </span>
      </button>

      <div v-show="open" id="examples-body" class="flex flex-col gap-3 px-4 pb-4">
        <!-- The control sits above the hint, because it decides which examples the hint is
             about; the reshuffle is beside it rather than in the header so it is only
             reachable while the examples are on screen. -->
        <div class="flex items-center gap-2">
          <div
            class="divide-border border-border bg-background grid grid-cols-3 divide-x overflow-hidden rounded-full border sm:flex-none"
            role="radiogroup"
            aria-label="Example method"
            data-testid="example-methods"
          >
            <button
              v-for="method in methods"
              :key="method"
              type="button"
              role="radio"
              :aria-checked="active === method"
              :disabled="(poolsOf[method]?.length ?? 0) === 0"
              :title="(poolsOf[method]?.length ?? 0) === 0
                ? `Examples for ${methodLabel(method)} are still being written.`
                : undefined"
              class="px-3 py-1.5 text-xs whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-40"
              :class="active === method
                ? 'bg-primary text-primary-foreground'
                : 'text-muted-foreground hover:bg-muted hover:text-foreground'"
              :data-testid="`example-method-${method}`"
              @click="choose(method)"
            >
              {{ methodLabel(method) }}
            </button>
          </div>
          <button
            type="button"
            class="border-border bg-background text-muted-foreground hover:bg-muted hover:text-foreground inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs transition-colors disabled:opacity-40"
            :disabled="current.length === 0"
            aria-label="Shuffle these examples"
            data-testid="example-reshuffle"
            @click="reshuffle"
          >
            <ShuffleIcon aria-hidden="true" class="size-3.5" />
            Shuffle
          </button>
        </div>

        <p class="text-muted-foreground max-w-3xl text-[11px] leading-tight text-balance sm:text-xs sm:leading-snug">
          Each example is written for the method above it. Choosing one fills the question
          box with that method already set, so you can change it before you begin.
        </p>

        <div class="grid w-full gap-3 sm:grid-cols-3" data-testid="suggestion-bubbles">
          <!-- One third each at the wider measure, with the text balanced so a two-line bubble
               splits evenly instead of leaving an orphan word on its own line. -->
          <button
            v-for="suggestion in current"
            :key="suggestion.question"
            type="button"
            class="border-border bg-background hover:bg-muted focus-visible:ring-ring/50 flex min-h-20 items-center justify-center rounded-xl border px-4 py-3 text-center text-sm leading-snug text-balance transition-colors focus-visible:ring-2 focus-visible:outline-none"
            data-testid="suggestion-bubble"
            @click="stage(suggestion)"
          >
            {{ suggestion.question }}
          </button>
        </div>
      </div>
    </section>

    <!-- The prompt belongs here, under the examples, not pinned to the bottom of the screen:
         on a new chat the reader has just been given three ways in, and the box to type a
         fourth is the next thing they want. The view supplies the control; the copy and the
         rule are the screen's. -->
    <div class="feathered-rule mt-2 h-px w-full" aria-hidden="true" data-testid="rule-prompt" />

    <p class="font-display text-m tracking-[0.14em] text-center uppercase">
      What do you want to learn about?
    </p>

    <div class="w-full max-w-2xl">
      <slot name="prompt" />
    </div>
  </div>
</template>
