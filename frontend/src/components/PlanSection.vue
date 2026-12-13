<script setup lang="ts">
import { ChevronDownIcon } from '@lucide/vue'

import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'

/**
 * PlanSection is one collapsible block of the plan editor: an Aboreto heading, a Chivo
 * note saying what the block is for, and a body that stays out of the way until asked.
 */
defineProps<{
  /** name is what the strip tells its owner when this section is opened. */
  name: string
  title: string
  /** note is the one sentence under the heading, visible while the block is shut. */
  note?: string
  /** count is a right-aligned tally, when the block holds a list. */
  count?: number
  open?: boolean
}>()

const emit = defineEmits<{ open: [name: string] }>()
</script>

<template>
  <Collapsible :open="open === true" :data-testid="`plan-section-${name}`" @update:open="emit('open', name)">
    <CollapsibleTrigger
      class="group hover:bg-muted/60 focus-visible:ring-ring/50 flex w-full items-start gap-2 rounded-md px-1 py-2 text-left focus-visible:ring-2 focus-visible:outline-none"
      :data-testid="`plan-section-${name}-trigger`"
    >
      <ChevronDownIcon
        aria-hidden="true"
        class="text-muted-foreground mt-0.5 size-4 shrink-0 transition-transform duration-200 group-data-[state=open]:rotate-180 motion-reduce:transition-none"
      />
      <span class="flex min-w-0 flex-1 flex-col">
        <span class="font-display text-xs tracking-[0.14em] uppercase">{{ title }}</span>
        <span v-if="note" class="text-muted-foreground text-xs">{{ note }}</span>
      </span>
      <span v-if="count !== undefined" class="text-muted-foreground shrink-0 text-xs tabular-nums">
        {{ count }}
      </span>
    </CollapsibleTrigger>
    <CollapsibleContent
      class="data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up overflow-hidden motion-reduce:animate-none"
    >
      <div class="flex flex-col gap-2 px-1 pt-1 pb-3">
        <slot />
      </div>
    </CollapsibleContent>
  </Collapsible>
</template>
