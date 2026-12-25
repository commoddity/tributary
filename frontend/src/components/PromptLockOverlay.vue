<script setup lang="ts">
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
</script>

<template>
  <TooltipProvider :ignore-non-keyboard-focus="true">
    <Tooltip>
      <TooltipTrigger as-child>
        <div
          class="absolute inset-0 z-20 cursor-not-allowed rounded-lg"
          role="presentation"
          data-testid="prompt-lock-overlay"
          @click.prevent
          @mousedown.prevent
        ></div>
      </TooltipTrigger>
      <TooltipContent side="top" data-testid="prompt-lock-tip">
        You must save changes before proceeding.
      </TooltipContent>
    </Tooltip>
  </TooltipProvider>
</template>
