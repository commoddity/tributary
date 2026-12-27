<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import { METHOD_ORDER, methodLabel, methodTint } from '@/lib/method-label'
import type { Suggestion, SuggestionPools, SuggestionWork } from '@/lib/research'

const props = defineProps<{
  /** pools is every method's examples, keyed by method slug. A missing method has none. */
  pools?: SuggestionPools
  counts?: { documents: number; books: number; articles: number }
  /** blurbs is each method's own sentence, from the server's method list rather than a copy
   * the client invents, so the subheader cannot drift from what the method documents say. */
  blurbs?: Record<string, string>
  /** method is the setup's current method; when set the chosen segment follows it. */
  method?: string
  /** selectedQuestion is the staged example still in the composer, so that bubble stays marked. */
  selectedQuestion?: string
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
  (e: 'method', method: string): void
}>()

/** SuggestionPick is how many the empty state shows at once. */
const SuggestionPick = 3

/** offered are the three the client shows, whether or not each has a pool yet. */
const offered = METHOD_ORDER

/** defaultMethod is the method the control starts on when its pool has examples. */
const defaultMethod = 'literature-review'

const poolsOf = computed<SuggestionPools>(() => props.pools ?? {})

/** hasAny is whether any method has examples at all: with none the section is not drawn. */
const hasAny = computed(() => offered.some((method) => (poolsOf.value[method]?.length ?? 0) > 0))

/**
 * shown is each method's three for this session. A method's draw is made once and kept, so
 * switching away and back shows the same three rather than a fresh draw.
 */
const shown = ref<Record<string, Suggestion[]>>({})

/** active is the method the control has selected. */
const active = ref('')

/** blurb is the chosen method's own sentence, which the panel shows under the control. */
const blurb = computed(() => props.blurbs?.[active.value] ?? '')

/** segmentStyle tints a chosen segment in its own method's colour, and leaves the rest on
 * the surface: the identity is the point, and a filled pair would read as two actions. */
function segmentStyle(method: string, chosen: boolean) {
  const tint = methodTint(method)
  if (tint === undefined) return undefined
  return chosen ? tint : { color: tint.color }
}

/** credit is one work in a caption: the author's surname and the year, or whichever of the
 * two the corpus records, so an unattributed work still says something or says nothing. */
function credit(work: SuggestionWork): string {
  const surname = (work.authors?.[0] ?? '').trim().split(/\s+/).pop() ?? ''
  if (surname !== '' && work.year !== undefined && work.year > 0) return `${surname} ${work.year}`
  return surname
}

/** caption names both works in one short line: a comparison's question states the claim, and
 * this states which pair is set against it. Empty when neither work carries a credit. */
function caption(suggestion: Suggestion): string {
  const parts = (suggestion.works ?? []).map(credit).filter((part) => part !== '')
  return parts.join(' · ')
}

/** pairTip is the tooltip: both full titles with their authors, which is where the detail
 * lives because two titles cannot fit on a card that also holds a question. */
function pairTip(suggestion: Suggestion): string {
  const works = suggestion.works ?? []
  if (works.length === 0) return suggestion.question
  const described = works.map((work) => {
    const authors = (work.authors ?? []).join(', ')
    return authors === '' ? work.title : `${work.title} — ${authors}`
  })
  return described.join('\n')
}

/** drawFrom picks SuggestionPick distinct questions, excluding any already on screen. */
function drawFrom(pool: Suggestion[], exclude: Suggestion[]): Suggestion[] {
  const shownKeys = new Set(exclude.map((suggestion) => suggestion.question))
  const available = pool.filter((suggestion) => !shownKeys.has(suggestion.question))
  if (available.length === 0) {
    const shuffled = [...pool]
    for (let i = shuffled.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1))
      ;[shuffled[i], shuffled[j]] = [shuffled[j]!, shuffled[i]!]
    }
    return shuffled.slice(0, SuggestionPick)
  }
  const shuffled = [...available]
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

function choose(method: string) {
  const pool = poolsOf.value[method] ?? []
  if (pool.length === 0) return
  const alreadyActive = active.value === method
  if (props.method === undefined) active.value = method
  if (!alreadyActive) pickedQuestion.value = ''
  if (alreadyActive) {
    shown.value = { ...shown.value, [method]: drawFrom(pool, shown.value[method] ?? []) }
  } else {
    fill(method)
  }
  emit('method', method)
}

watch(
  () => props.method,
  (method) => {
    if (!method || method === active.value) return
    const pool = poolsOf.value[method] ?? []
    if (pool.length === 0) return
    active.value = method
    fill(method)
    pickedQuestion.value = ''
  },
)

const current = computed<Suggestion[]>(() => shown.value[active.value] ?? [])

const pickedQuestion = ref('')

const selectedQuestion = computed(() => {
  if (props.selectedQuestion !== undefined) return props.selectedQuestion.trim()
  return pickedQuestion.value
})

function bubbleSelected(suggestion: Suggestion): boolean {
  return selectedQuestion.value !== '' && selectedQuestion.value === suggestion.question
}

function bubbleStyle(suggestion: Suggestion) {
  if (!bubbleSelected(suggestion)) return undefined
  return methodTint(active.value)
}

/** EXAMPLES_OPEN_KEY defaults to open: a reader who has never seen the examples needs them. */
const EXAMPLES_OPEN_KEY = 'tributary.examples_open'

/** open is the section's own state: a reader who has seen the examples can put them away. */
const open = ref(readOpen())

function readOpen(): boolean {
  try {
    return localStorage.getItem(EXAMPLES_OPEN_KEY) !== 'false'
  } catch {
    return true
  }
}

watch(open, rememberOpen)

function rememberOpen(value: boolean): void {
  try {
    localStorage.setItem(EXAMPLES_OPEN_KEY, String(value))
  } catch {
    // Storage can be unavailable (private mode, quota); the section still toggles.
  }
}

watch(
  () => props.pools,
  () => {
    shown.value = {}
    const hasPool = (method: string) => (poolsOf.value[method]?.length ?? 0) > 0
    const first = hasPool(defaultMethod)
      ? defaultMethod
      : offered.find((method) => hasPool(method))
    active.value = first ?? ''
    if (first && props.method && hasPool(props.method)) active.value = props.method
    if (active.value) fill(active.value)
    pickedQuestion.value = ''
  },
  { immediate: true, deep: true },
)

function stage(suggestion: Suggestion) {
  pickedQuestion.value = suggestion.question
  emit('stage', suggestion.question, active.value, (suggestion.works ?? []).map((work) => work.title))
}
</script>

<template>
  <!-- Wider than the transcript on purpose: 150% of the reading measure (the container is
       max-w-6xl, 72rem, against the transcript's max-w-3xl, 48rem), so three bubbles sit in
       one row as choices rather than stacking as a list. `w-full` is load-bearing: without
       it this column hugs its widest child, so putting the examples away shrank the panel,
       the rules and the prompt box with it. -->
  <div class="flex w-full flex-col items-center gap-4" data-testid="new-research-session">
    <!-- The heading and the library's size are one block, not two sections: they name the
         same thing, and a screen gap between them read as a title with an unrelated line
         under it. -->
    <div class="flex flex-col items-center gap-1">
      <!-- 60% up from the old text-xs (0.75rem to 1.2rem): the heading names the screen, and
           at the small size it read as a label above the bubbles rather than as its title. -->
      <p class="font-display text-[1.2rem] leading-tight tracking-[0.14em] text-center uppercase">
        Start a new research session
      </p>

      <!-- The line is always rendered with a reserved height. The counts arrive after the
           first paint, and a `v-if` here added ~44px when they did, pushing the heading,
           the paragraphs and the composer down — the shift the reader saw on every reload.
           An empty string keeps the row's height and draws nothing. -->
      <p
        class="text-muted-foreground min-h-4 text-xs tracking-wide tabular-nums"
        data-testid="corpus-counter"
      >
        {{ counter === '' ? '\u00a0' : `Corpus Size: ${counter}` }}
      </p>
    </div>

    <!-- The same measure as the prompt box below it: a rule that spans the panel reads as
         belonging to the examples, and this one separates the title from the copy. -->
    <div class="feathered-rule h-px w-full max-w-2xl" aria-hidden="true" data-testid="rule-heading" />

    <!-- The same measure as the prompt box below it, so the copy sits in the column the reader
         types in. No `text-balance`: balancing shortens every line to even them out, which
         insets the text from the box's own edges and is what made the two look unaligned. -->
    <div class="text-muted-foreground mx-auto w-full max-w-2xl text-center text-sm leading-snug" data-testid="description-block">
      <p>
        <em>Ask a question to start a new research session: a detailed plan that traces the contents of the corpus, expands the question into a detailed examination and suggests a list of sources. Before you ask, you can say what the question may read - the kinds of work, whether news outlets are included - and pick the research method. You can customize the plan and its sources before the research work begins.</em>
      </p>
      <p class="mt-2">
        The results returned by the tool remain faithful to the words of the human authors of the corpus, with each claim containing a concrete citation you can follow to its exact place in the original text. The goal is to trace arguments across a deep and wide body of work comprising many authors and sources.
      </p>
      <p class="mt-2">
        This tool is here to help you find answers to questions other intellectuals have attempted to answer and inform your position from established research. This is not a tool that invents arguments or takes the place of genuine reasoning; the guiding philosophy is <em><strong>"the system retrieves; the human thinks"</strong></em>.
      </p>
    </div>

    <!-- The same measure as the prompt box and the copy above, so the rules bound the
         content column rather than the wider bubble row. -->
    <div class="feathered-rule h-px w-full max-w-2xl" aria-hidden="true" data-testid="rule-explanation" />

    <!-- The examples are one bordered area on an off-colour surface rather than loose
         bubbles on the page, so the panel says they are a set of suggestions. Open by
         default; the header puts them away once a reader has seen them.

         Closed, it narrows to the column the reader types in: a stripe as wide as the
         bubble row would read as the screen's own edge. The width is animated through
         `max-w`, so both states are one element rather than a swap.

         Border and radius are the prompt box's own in both states, so the stripe reads as
         the same kind of box the reader types in; only the divider inside it is dropped. -->
    <section
      v-if="hasAny"
      class="border-input mx-auto w-full overflow-hidden rounded-lg border transition-[max-width,background-color] duration-300 ease-out motion-reduce:transition-none"
      :class="open ? 'max-w-6xl bg-muted/30' : 'max-w-2xl bg-muted/60'"
      data-testid="examples-panel"
    >
      <!-- The divider between the header and the bubbles goes transparent rather than being
           removed, so the stripe cannot lose a pixel of height as it shuts. -->
      <button
        type="button"
        data-display-face
        class="hover:bg-muted flex w-full items-center justify-center gap-2 border-b px-4 py-2 text-center transition-colors"
        :class="open ? 'border-border bg-muted/60' : 'border-transparent bg-transparent'"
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
        <span class="text-xs tracking-[0.14em] uppercase">Example questions</span>
      </button>

      <!-- The body collapses by animating its own height, not by toggling display, so the
           prompt below it slides up instead of jumping. `grid-template-rows: 1fr → 0fr`
           animates a height that is not known in advance; the inner box clips so the
           content does not spill while it closes.

           Both paddings go to zero with it: border-box height 0 still pays for padding, so
           the 8px of `pt-2` alone survived the collapse as a darker band under the stripe. -->
      <div
        id="examples-body"
        class="grid transition-[grid-template-rows] duration-300 ease-out motion-reduce:transition-none"
        :class="open ? 'grid-rows-[1fr]' : 'grid-rows-[0fr]'"
        :aria-hidden="open ? undefined : 'true'"
        :inert="open ? undefined : true"
      >
        <div
          class="flex min-h-0 flex-col items-center gap-2 overflow-hidden px-4 transition-[padding,opacity] duration-300 ease-out motion-reduce:transition-none"
          :class="open ? 'py-2 opacity-100' : 'py-0 opacity-0'"
        >
          <!-- The control sits above the bubbles because it decides which examples are
               shown; the label above it says what the control is for, since three method
               names alone do not tell a new reader that choosing one changes the examples. -->
          <p class="font-display text-[0.65rem] tracking-[0.14em] text-muted-foreground uppercase" data-testid="example-methods-label">
            Choose a research method
          </p>
          <div class="flex flex-wrap items-center justify-center gap-2">
            <div
              class="divide-border border-border bg-background grid grid-cols-4 divide-x overflow-hidden rounded-full border"
              role="radiogroup"
              aria-label="Example method"
              data-testid="example-methods"
            >
              <button
                v-for="method in offered"
                :key="method"
                type="button"
                role="radio"
                :aria-checked="active === method"
                :disabled="(poolsOf[method]?.length ?? 0) === 0"
                :title="(poolsOf[method]?.length ?? 0) === 0
                  ? `Examples for ${methodLabel(method)} are still being written.`
                  : undefined"
                class="px-3 py-1.5 text-xs whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-40"
                :class="active === method ? 'font-medium' : 'hover:bg-muted'"
                :style="segmentStyle(method, active === method)"
                :data-testid="`example-method-${method}`"
                @click="choose(method)"
              >
                {{ methodLabel(method) }}
              </button>
            </div>
          </div>

          <!-- Both lines below reserve their height whether or not they have content. A
               method's sentence and its questions are different lengths, so without a fixed
               box a switch would move the composer under the reader's cursor. The blurb
               carries 3px of padding and no fixed height: its single line then sits 11px from
               the control and the bubbles, the same gap the method label above it keeps. Long
               copy is clamped rather than wrapped, so the height cannot vary either. -->
          <p
            class="text-muted-foreground flex min-h-[1.125rem] w-full items-center justify-center overflow-hidden py-[3px] text-center text-xs leading-none"
            :title="blurb"
            data-testid="example-blurb"
          >
            <span :key="active" class="example-swap line-clamp-1">{{ blurb }}</span>
          </p>

          <div
            :key="active"
            class="example-swap grid w-full gap-3 sm:h-28 sm:grid-cols-3"
            data-testid="suggestion-bubbles"
          >
            <button
              v-for="suggestion in current"
              :key="suggestion.question"
              type="button"
              class="focus-visible:ring-ring/50 flex flex-col items-center justify-center gap-1.5 rounded-xl border px-4 py-3 text-center transition-colors focus-visible:ring-2 focus-visible:outline-none"
              :class="bubbleSelected(suggestion)
                ? 'font-medium'
                : 'border-border bg-background hover:bg-muted'"
              :style="bubbleStyle(suggestion)"
              :aria-pressed="bubbleSelected(suggestion)"
              :title="pairTip(suggestion)"
              data-testid="suggestion-bubble"
              @click="stage(suggestion)"
            >
              <!-- The clamp lives on this span, inside the button's padding: on the button it
                   would clip against the border and eat the padding a long question needs. -->
              <span class="line-clamp-4 text-sm leading-snug text-balance">{{ suggestion.question }}</span>
              <!-- The pair, because the question no longer names it. Author and year only: two
                   full titles cannot share a card with a question, and they are in the tooltip. -->
              <span
                v-if="caption(suggestion) !== ''"
                class="line-clamp-1 text-[0.7rem] leading-none tracking-wide"
                :class="bubbleSelected(suggestion) ? '' : 'text-muted-foreground'"
                data-testid="suggestion-caption"
              >
                {{ caption(suggestion) }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- The prompt belongs here, under the examples, not pinned to the bottom of the screen:
         on a new chat the reader has just been given three ways in, and the box to type a
         fourth is the next thing they want. The view supplies the control; the copy and the
         rule are the screen's. No margin: the panel's own gap sits above and below it, so
         the two spaces the rule divides are equal. -->
    <div class="feathered-rule h-px w-full max-w-2xl" aria-hidden="true" data-testid="rule-prompt" />

    <p class="font-display text-m tracking-[0.14em] text-center uppercase">
      What do you want to learn about?
    </p>

    <div class="w-full max-w-2xl" data-testid="prompt-area">
      <slot name="prompt" />
    </div>
  </div>
</template>
