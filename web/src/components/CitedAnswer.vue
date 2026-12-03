<script setup lang="ts">
import { computed, provide } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import { MessageResponse } from '@/components/ai-elements/message'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { CitationPayload } from '@/lib/api'
import { citationContextKey, type CitationContext } from '@/lib/citation-context'
import { linkCitationMarkers } from '@/lib/citation-markdown'
import { citationLabel } from '@/lib/citation-markers'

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
      <ul class="mt-1 flex flex-col gap-1">
        <li v-for="(citation, index) in citations" :key="`${citation.n}-${index}`">
          <button
            type="button"
            class="hover:bg-muted w-full rounded-md px-2 py-1 text-left text-sm"
            :title="citation.quote"
            @click="emit('open', citation)"
          >
            {{ citationLabel(citation.n, citation.title) }}
            <span v-if="citation.source" class="text-muted-foreground"> {{ citation.source }}</span>
          </button>
        </li>
      </ul>
    </CollapsibleContent>
  </Collapsible>
</template>
