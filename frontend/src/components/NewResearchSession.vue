<script setup lang="ts">
/**
 * The empty state of a new chat.
 *
 * It has to answer one question in a first glance: what can I ask this library? So it says
 * what the product does in two sentences, then offers three example questions drawn from the
 * corpus's own subjects rather than two fixed prompts that would fit any corpus.
 *
 * The three are a random pick from a stored pool of fifty (see `research.Suggestions`). The
 * pool is generated in the background, so this component may be handed nothing at all: it then
 * falls back to its fixed pair, which is why those still exist.
 */
import { computed } from 'vue'

const props = defineProps<{
  /** Example questions drawn from the corpus, at most three. May be empty. */
  suggestions: string[]
  /**
   * counts is how much the library holds, for the banner under the title.
   *
   * Absent while the facets are loading, and absent for good if the request fails: the
   * banner is context, not a control, so a missing count must not hold up the screen.
   */
  counts?: { documents: number; books: number; articles: number }
}>()

/**
 * counter states the library's size in works, which is what makes the examples credible.
 *
 * Books and articles are named separately because they are the two kinds a reader asks
 * about; anything else in the corpus is counted only in the total. Two sizes, not one: a
 * library of four thousand articles and one book is a different collection from the reverse,
 * and the reader decides what to ask from that.
 */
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
  (e: 'ask', question: string): void
}>()

/** The fixed pair, shown when the pool is not written yet or the corpus is empty. */
const FALLBACK = ['What subjects are in the corpus?', 'Which documents mention a place?']

/**
 * shown is what the reader sees.
 *
 * A stored pool wins outright rather than being topped up with the fallback: three examples
 * about this corpus and one generic question would look like a mistake, and the fallback pair
 * is about the tool rather than the library.
 */
const shown = computed(() => {
  const fromPool = props.suggestions.filter((question) => question.trim() !== '')
  return fromPool.length > 0 ? fromPool : FALLBACK
})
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
      <em>Ask a question to start a new research session: a detailed plan that traces the contents of the corpus, expands the question into a detailed examination and suggests a list of sources. You have full control to customize your plan, suggest sources and refine the examination before initiating the research.</em>
    </p>
      
    <p class="text-muted-foreground max-w-2xl text-center text-sm leading-relaxed text-balance">
      The results returned by the tool remain faithful to the words of the human authors of the corpus, with each claim containing a concrete citation you can follow to its exact place in the original text. The goal is to trace arguments across a deep and wide body of work across many years, cultures and schools of thought. 
    </p>
      
    <p class="text-muted-foreground max-w-2xl text-center text-sm leading-relaxed text-balance">
      This tool is here to help you find answers to questions other intellectuals have attempted to answer and inform your position from established research. This is not a tool that invents arguments or takes the place of reasoning; the guiding philosophy is <em><strong>"the system retrieves; the human thinks"</strong></em>.
    </p>

    <div class="feathered-rule h-px w-full" aria-hidden="true" data-testid="rule-explanation" />

    <p class="font-display text-xs tracking-[0.14em] uppercase">Example questions</p>

    <!-- The hint sits in the space the gap already opened between the subheader and the
         bubbles, not above it: the margins cancel most of the column's 28px gap either
         side, so the buttons barely move.

         The two margins are deliberately unequal. Equal margins do not look equal: the
         subheader is all caps with no descenders, so its line box carries more empty
         space under the glyphs than the sentence below it does. Tuned against painted
         pixels, not box edges — -22/-19 measures 10px of clear space above the sentence
         and 10px below it, which costs 3px of height over the tightest setting. Re-measure
         if the copy or the type scale changes. -->
    <p class="text-muted-foreground mt-[-22px] mb-[-19px] max-w-3xl text-center text-[11px] leading-tight text-balance sm:text-xs sm:leading-snug">
      If you are unsure how to begin, choose an example below to familiarize
      yourself with the research flow.
    </p>

    <div class="grid w-full gap-3 sm:grid-cols-3" data-testid="suggestion-bubbles">
      <!-- One third each at the wider measure, with the text balanced so a two-line bubble
           splits evenly instead of leaving an orphan word on its own line. -->
      <button
        v-for="question in shown"
        :key="question"
        type="button"
        class="border-border bg-muted/40 hover:bg-muted focus-visible:ring-ring/50 flex min-h-20 items-center justify-center rounded-xl border px-4 py-3 text-center text-sm leading-snug text-balance transition-colors focus-visible:ring-2 focus-visible:outline-none"
        data-testid="suggestion-bubble"
        @click="emit('ask', question)"
      >
        {{ question }}
      </button>
    </div>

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
