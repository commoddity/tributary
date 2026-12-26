<script setup lang="ts">
import { StarIcon } from '@lucide/vue'

withDefaults(
  defineProps<{
    active?: boolean
    label?: string
    testid?: string
    compact?: boolean
  }>(),
  { active: false, label: undefined, testid: undefined, compact: false },
)

const emit = defineEmits<{ click: [] }>()
</script>

<template>
  <button
    type="button"
    class="hover:bg-muted inline-flex shrink-0 items-center gap-1 rounded-md border px-2 py-1 text-xs font-medium disabled:opacity-40"
    :class="active ? 'border-amber-400/60 text-amber-700 dark:text-amber-300' : ''"
    :aria-label="label ?? (active ? 'Remove from favourites' : 'Save to favourites')"
    :aria-pressed="active"
    :data-testid="testid"
    @click="emit('click')"
  >
    <StarIcon
      aria-hidden="true"
      class="size-3.5"
      :class="active ? 'fill-amber-400 text-amber-500' : ''"
    />
    <span v-if="!compact">{{ active ? 'Favourited' : 'Favourite' }}</span>
  </button>
</template>
