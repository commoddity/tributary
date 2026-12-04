<script setup lang="ts">
import { computed, provide } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import { MessageResponse } from '@/components/ai-elements/message'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { citationReference } from '@/lib/citation-display'

const props = defineProps<{
  content: string
  citations: CitationPayload[]
}>()

const emit = defineEmits<{ open: [citation: CitationPayload] }>()

const linked = computed(() => linkCitationMarkers(props.content))

const context: CitationContext = {
  citations: props.citations,
  open: (citation) => emit('open', citation),
}

provide(citationContextKey, context)

/**
 * One line per citation in the reference list, Wikipedia-style: publication,
 * title, date, then the address.
 *
 * The provider slug is never part of it. A source that resolved to no name falls
 * back to its title so the row still identifies something.
 */
const references = computed(() =>
  props.citations.map((citation) => ({
    citation,
    ...citationReference(citation),
  })),
)
</script>

<template>
  <div class="min-w-0">
    <MessageResponse :content="linked" />
  </div>
  <Collapsible v-if="citations.length > 0" class="mt-3">
    <CollapsibleTrigger
      class="text-muted-foreground hover:text-foreground flex items-center gap-1 text-xs data-[state=open]:[&>svg]:rotate-180"
    >
      Sources ({{ citations.length }})
      <ChevronDownIcon aria-hidden="true" class="size-3.5 transition-transform" />
    </CollapsibleTrigger>
    <CollapsibleContent>
      <ol class="mt-1 flex flex-col gap-1.5">
        <li
          v-for="(ref, index) in references"
          :key="`${ref.citation.n}-${index}`"
          class="flex gap-2 px-2 text-sm"
        >
          <span class="text-muted-foreground shrink-0 tabular-nums">{{ ref.citation.n }}.</span>
          <button
            type="button"
            class="hover:bg-muted min-w-0 flex-1 rounded-md px-1 py-0.5 text-left"
            :title="ref.citation.quote"
            @click="emit('open', ref.citation)"
          >
            <span v-if="ref.byline" class="text-muted-foreground">{{ ref.byline }}.</span>
            <span v-if="ref.title" class="italic"> “{{ ref.title }}”</span>
            <span v-if="ref.publication" class="text-muted-foreground">, {{ ref.publication }}</span>
            <span v-if="ref.date" class="text-muted-foreground">, {{ ref.date }}</span>
            <span v-if="ref.url" class="text-muted-foreground break-all">. {{ ref.url }}</span>
          </button>
        </li>
      </ol>
    </CollapsibleContent>
  </Collapsible>
</template>
