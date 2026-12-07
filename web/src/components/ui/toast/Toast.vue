<script setup lang="ts">
import { AlertCircleIcon, ChevronDownIcon, XIcon } from '@lucide/vue'

import { useToast } from '@/composables/useToast'

/**
 * A notification that says what happened, in a sentence, with the raw error behind
 * a disclosure.
 *
 * The technical text is redacted before it arrives: see RedactTechnical in
 * internal/research/failure.go and redact in lib/errors.ts. This component never
 * sanitises, because a component cannot know which substring is a credential.
 */
const { notice, expanded, dismiss } = useToast()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="notice"
      class="border-destructive/40 bg-background fixed right-4 bottom-4 z-50 w-full max-w-md rounded-lg border shadow-lg"
      role="alert"
      data-testid="toast"
    >
      <div class="flex items-start gap-2 p-3">
        <AlertCircleIcon class="text-destructive mt-0.5 size-4 shrink-0" aria-hidden="true" />
        <p class="min-w-0 flex-1 text-sm leading-snug" data-testid="toast-message">
          {{ notice.message }}
        </p>
        <button
          type="button"
          class="text-muted-foreground hover:text-foreground shrink-0 rounded p-0.5"
          aria-label="Dismiss"
          data-testid="toast-dismiss"
          @click="dismiss"
        >
          <XIcon class="size-3.5" aria-hidden="true" />
        </button>
      </div>

      <div v-if="notice.detail" class="border-border border-t px-3 py-2">
        <button
          type="button"
          class="text-muted-foreground hover:text-foreground flex w-full items-center gap-1 text-xs"
          :aria-expanded="expanded"
          data-testid="toast-detail-toggle"
          @click="expanded = !expanded"
        >
          <ChevronDownIcon
            aria-hidden="true"
            class="size-3.5 transition-transform"
            :class="expanded ? '' : '-rotate-90'"
          />
          Technical detail
        </button>
        <pre
          v-if="expanded"
          class="text-muted-foreground mt-2 max-h-40 overflow-auto text-[11px] leading-snug whitespace-pre-wrap"
          data-testid="toast-detail"
          >{{ notice.detail }}</pre
        >
      </div>
    </div>
  </Teleport>
</template>
