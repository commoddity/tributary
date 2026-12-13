<script setup lang="ts">
import { CircleHelpIcon } from '@lucide/vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

/**
 * HelpTip is the circled question mark used wherever a control needs a sentence
 * of explanation. A button, not an icon: it must open on focus too.
 */
withDefaults(defineProps<{
  /** name is what the reader is asking about, for the button's accessible name. */
  name: string
  side?: 'top' | 'right' | 'bottom' | 'left'
}>(), {
  side: 'top',
})
</script>

<template>
  <TooltipProvider :ignore-non-keyboard-focus="true">
    <Tooltip>
      <TooltipTrigger as-child>
        <button
          type="button"
          class="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 inline-flex size-5 shrink-0 items-center justify-center rounded-full focus-visible:ring-2 focus-visible:outline-none"
          :aria-label="`About ${name}`"
        >
          <CircleHelpIcon aria-hidden="true" class="size-4" />
        </button>
      </TooltipTrigger>
      <TooltipContent :side="side" class="max-w-72">
        <slot />
      </TooltipContent>
    </Tooltip>
  </TooltipProvider>
</template>
