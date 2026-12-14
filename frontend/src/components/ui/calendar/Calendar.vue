<script setup lang="ts">
import type { CalendarRootEmits, CalendarRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import {
  CalendarCell,
  CalendarCellTrigger,
  CalendarGrid,
  CalendarGridBody,
  CalendarGridHead,
  CalendarGridRow,
  CalendarHeadCell,
  CalendarHeader,
  CalendarHeading,
  CalendarNext,
  CalendarPrev,
  CalendarRoot,
  useForwardPropsEmits,
} from 'reka-ui'

/**
 * Calendar is reka-ui's grid with this app's tokens. `locale` and `weekStartsOn` are
 * left to the component: a reader's own locale decides the first weekday, and pinning
 * Sunday would draw the wrong week for most of them.
 */
const props = defineProps<CalendarRootProps & { class?: HTMLAttributes['class'] }>()
const emits = defineEmits<CalendarRootEmits>()

const delegatedProps = reactiveOmit(props, 'class')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <CalendarRoot
    v-slot="{ grid, weekDays }"
    data-slot="calendar"
    v-bind="forwarded"
    :class="cn('p-2', props.class)"
  >
    <CalendarHeader class="flex items-center justify-between pb-2">
      <CalendarPrev
        class="border-input hover:bg-accent inline-flex size-7 items-center justify-center rounded-md border text-sm"
        aria-label="Previous month"
      >
        ‹
      </CalendarPrev>
      <CalendarHeading class="text-xs font-medium" />
      <CalendarNext
        class="border-input hover:bg-accent inline-flex size-7 items-center justify-center rounded-md border text-sm"
        aria-label="Next month"
      >
        ›
      </CalendarNext>
    </CalendarHeader>
    <CalendarGrid v-for="month in grid" :key="month.value.toString()" class="w-full border-collapse">
      <CalendarGridHead>
        <CalendarGridRow>
          <CalendarHeadCell
            v-for="day in weekDays"
            :key="day"
            class="text-muted-foreground w-7 pb-1 text-[0.7rem] font-normal"
          >
            {{ day }}
          </CalendarHeadCell>
        </CalendarGridRow>
      </CalendarGridHead>
      <CalendarGridBody>
        <CalendarGridRow v-for="(week, index) in month.rows" :key="index">
          <CalendarCell v-for="day in week" :key="day.toString()" :date="day">
            <CalendarCellTrigger
              :day="day"
              :month="month.value"
              class="hover:bg-accent data-[selected]:bg-foreground data-[selected]:text-background data-[outside-view]:text-muted-foreground/50 inline-flex size-7 items-center justify-center rounded-md text-xs"
            />
          </CalendarCell>
        </CalendarGridRow>
      </CalendarGridBody>
    </CalendarGrid>
  </CalendarRoot>
</template>
