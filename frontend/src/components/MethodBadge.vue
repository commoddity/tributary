<script setup lang="ts">
import { computed } from 'vue'

import { METHOD_HUES, methodLabel, methodTint } from '@/lib/method-label'

/** MethodBadge is the method as a chip beside a dock's title, for both strips: two
 * copies of this markup drifted apart once already. */
const props = defineProps<{
  /** name is the method slug, from the strip's own shown method rather than a copy. */
  name: string
  /** testid is the strip's name for the chip, which its tests read. */
  testid: string
}>()

/**
 * identity is the method's own hue, so a reader learns the colour once and reads it on
 * both strips. An unknown method falls back to the neutral chip rather than a fourth hue.
 */
const identity = computed(() => METHOD_HUES[props.name] ?? '')

const tint = computed(() => methodTint(props.name))
</script>

<template>
  <!-- Before the methods load there is no method to name, and an empty pill would
       read as one the reader had chosen. -->
  <span
    v-if="props.name.trim() !== ''"
    class="border-border bg-background font-display inline-flex items-center rounded-full border px-3 py-1.5 text-[0.65rem] leading-none tracking-[0.12em] uppercase"
    :style="tint"
    :data-method="identity"
    :data-testid="testid"
  >
    {{ methodLabel(props.name) }}
  </span>
</template>
