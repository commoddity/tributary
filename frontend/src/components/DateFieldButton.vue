<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { CalendarDate } from '@internationalized/date'
import type { DateValue } from 'reka-ui'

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

/** firstYear is as far back as the picker offers. The library's own holdings begin in the
 * nineteenth century, and a reader dating a period should not have to page to them. */
const firstYear = 1700

const lastYear = new Date().getFullYear() + 1

const years = Array.from({ length: lastYear - firstYear + 1 }, (_, i) => lastYear - i)

/** placeholder is the month the grid shows, so a month or year pick moves the grid without
 * choosing a date. Typed as DateValue because that is what the calendar hands back. */
const placeholder = shallowRef<DateValue>(props.value ?? today())

function today(): CalendarDate {
  const now = new Date()
  return new CalendarDate(now.getFullYear(), now.getMonth() + 1, 1)
}

function onPlaceholder(value: DateValue) {
  placeholder.value = value
}

watch(
  () => props.value,
  (value) => {
    if (value !== null) placeholder.value = value
  },
)

/** shown is the chosen day in words, because a raw ISO string reads as data not a date. */
const shown = computed(() => {
  const value = props.value
  if (value === null) return 'Choose a date'
  return `${value.day} ${MONTHS[value.month - 1]} ${value.year}`
})

function setMonth(month: number) {
  placeholder.value = new CalendarDate(placeholder.value.year, month, 1)
}

function setYear(year: number) {
  const month = Math.min(placeholder.value.month, 12)
  placeholder.value = new CalendarDate(year, month, 1)
}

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
        <!-- The month and year selects sit above the grid: paging a month at a time is
             unusable for a period in the last century, which is most of what this library
             holds. They write the calendar's placeholder rather than a date, so the grid
             moves without choosing anything. -->
        <div class="border-border flex items-center gap-1.5 border-b p-2">
          <select
            class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent px-1.5 py-1 text-xs"
            :value="placeholder.month"
            :disabled="disabled"
            :data-testid="testid ? `${testid}-month` : undefined"
            aria-label="Month"
            @change="setMonth(Number(($event.target as HTMLSelectElement).value))"
          >
            <option v-for="(month, index) in MONTHS" :key="month" :value="index + 1">
              {{ month }}
            </option>
          </select>
          <select
            class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent px-1.5 py-1 text-xs"
            :value="placeholder.year"
            :disabled="disabled"
            :data-testid="testid ? `${testid}-year` : undefined"
            aria-label="Year"
            @change="setYear(Number(($event.target as HTMLSelectElement).value))"
          >
            <option v-for="year in years" :key="year" :value="year">{{ year }}</option>
          </select>
        </div>
        <Calendar
          :placeholder="placeholder"
          :model-value="value"
          :disabled="disabled"
          @update:placeholder="onPlaceholder"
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
