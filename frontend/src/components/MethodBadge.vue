<script setup lang="ts">
import { methodLabel } from '@/lib/method-label'

/** MethodBadge is the method as a chip beside a dock's title, for both strips: two
 * copies of this markup drifted apart once already. */
const props = defineProps<{
  /** name is the method slug, from the strip's own shown method rather than a copy. */
  name: string
  /** testid is the strip's name for the chip, which its tests read. */
  testid: string
}>()
</script>

<template>
  <!-- Before the methods load there is no method to name, and an empty pill would
       read as one the reader had chosen. -->
  <span
    v-if="props.name.trim() !== ''"
    class="border-border bg-background font-display inline-flex items-center rounded-full border px-2 py-0.5 text-[0.65rem] tracking-[0.12em] uppercase"
    :data-testid="testid"
  >
    {{ methodLabel(props.name) }}
  </span>
</template>
