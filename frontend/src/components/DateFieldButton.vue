<script setup lang="ts">
import { computed, ref } from 'vue'
import type { CalendarDate } from '@internationalized/date'

import { Calendar } from '@/components/ui/calendar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

/**
 * DateFieldButton is one end of a period. The calendar opens in a popover, because
 * two inline calendars side by side push every control below them down the panel.
 */
const props = defineProps<{
  label: string
  /** value is the day currently chosen, or null before the reader answers. */
  value: CalendarDate | null
  disabled?: boolean
  testid?: string
}>()

const emit = defineEmits<{
  (e: 'update:value', value: CalendarDate | null): void
}>()

const open = ref(false)

const MONTHS = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
]

/** shown is the chosen day in words, because a raw ISO string reads as data not a date. */
const shown = computed(() => {
  const value = props.value
  if (value === null) return 'Choose a date'
  return `${value.day} ${MONTHS[value.month - 1]} ${value.year}`
})

function pick(value: unknown) {
  const day = value as CalendarDate | null
  emit('update:value', day)
  if (day !== null) open.value = false
}

function clear() {
  emit('update:value', null)
  open.value = false
}
</script>

<template>
  <div class="flex flex-col gap-1">
    <span class="text-muted-foreground text-[0.7rem] uppercase tracking-wide">{{ label }}</span>
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <button
          type="button"
          :disabled="disabled"
          :data-testid="testid"
          :data-empty="value === null"
          class="border-input hover:bg-accent focus-visible:border-ring w-full rounded-md border bg-transparent px-2 py-1.5 text-left text-xs disabled:cursor-not-allowed disabled:opacity-50"
        >
          {{ shown }}
        </button>
      </PopoverTrigger>
      <PopoverContent class="w-auto p-0" align="start">
        <Calendar
          :model-value="value"
          :disabled="disabled"
          @update:model-value="pick($event)"
        />
        <div class="border-border flex justify-end border-t p-1.5">
          <button
            type="button"
            class="text-muted-foreground hover:text-foreground rounded-md px-2 py-0.5 text-xs"
            :data-testid="testid ? `${testid}-clear` : undefined"
            @click="clear"
          >
            Clear
          </button>
        </div>
      </PopoverContent>
    </Popover>
  </div>
</template>
