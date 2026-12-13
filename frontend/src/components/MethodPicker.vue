<script setup lang="ts">
import { computed } from 'vue'

import { methodLabel, orderMethods } from '@/lib/method-label'
import type { ResearchMethod } from '@/lib/research'

const props = defineProps<{
  methods: ResearchMethod[]
  modelValue: string
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', name: string): void
}>()

/** choices puts the shipped methods in reading order rather than alphabetical. */
const choices = computed(() => orderMethods(props.methods))

/** chosen is the method the field currently names, or undefined before the list loads. */
const chosen = computed(() => props.methods.find((m) => m.name === props.modelValue))

/** pick refuses an empty value: there is no such method, and the server has a default. */
function pick(name: string) {
  if (name === '') return
  emit('update:modelValue', name)
}

/** descriptionOf is the sentence an option carries, falling back to when_to_use. */
function descriptionOf(method: ResearchMethod): string {
  const description = (method.description ?? '').trim()
  return description !== '' ? description : (method.when_to_use ?? '').trim()
}
</script>

<template>
  <div class="flex w-full flex-col gap-1.5" data-testid="method-picker">
    <label class="text-xs font-medium" for="method-picker-select">Method</label>
    <select
      id="method-picker-select"
      class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent px-2 py-1.5 text-sm"
      :value="modelValue"
      :disabled="disabled"
      @change="pick(($event.target as HTMLSelectElement).value)"
    >
      <option v-for="choice in choices" :key="choice.name" :value="choice.name">
        {{ methodLabel(choice.name) }} — {{ descriptionOf(choice) }}
      </option>
    </select>
    <!-- The requirement is the sentence the server declares, printed as text. The
         client holds no rule of its own: a method that requires nothing shows nothing. -->
    <p
      v-if="chosen?.requirement"
      class="text-muted-foreground text-xs italic"
      data-testid="method-requirement"
    >
      {{ chosen.requirement }}
    </p>
  </div>
</template>
