<script setup lang="ts">
import { computed } from 'vue'

import { methodLabel, methodTint, orderMethods } from '@/lib/method-label'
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
  if (name === '' || props.disabled === true) return
  emit('update:modelValue', name)
}

/** descriptionOf is the sentence an option carries, falling back to when_to_use. */
function descriptionOf(method: ResearchMethod): string {
  const description = (method.description ?? '').trim()
  return description !== '' ? description : (method.when_to_use ?? '').trim()
}

/** segmentStyle tints a chosen segment in its own hue and leaves the rest on the
 * surface: the identity is the point, and a filled row would read as three actions taken
 * rather than one chosen. */
function segmentStyle(name: string, isChosen: boolean) {
  const tint = methodTint(name)
  if (tint === undefined) return undefined
  return isChosen ? tint : { color: tint.color }
}
</script>

<template>
  <div class="flex w-full flex-col gap-1.5" data-testid="method-picker">
    <span class="text-xs font-medium">Method</span>
    <div
      class="divide-border border-border bg-background flex divide-x overflow-hidden rounded-full border"
      role="radiogroup"
      aria-label="Research method"
      data-testid="method-picker-choices"
    >
      <button
        v-for="choice in choices"
        :key="choice.name"
        type="button"
        role="radio"
        :aria-checked="modelValue === choice.name"
        :disabled="disabled"
        class="min-w-0 flex-1 px-3 py-1.5 text-xs whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-40"
        :class="modelValue === choice.name ? 'font-medium' : 'hover:bg-muted'"
        :style="segmentStyle(choice.name, modelValue === choice.name)"
        :data-testid="`method-choice-${choice.name}`"
        @click="pick(choice.name)"
      >
        {{ methodLabel(choice.name) }}
      </button>
    </div>
    <!-- The sentence the dropdown carried inside its options, now under the control: a
         segment has no room for prose, and the reader still needs to know what the
         chosen method does. Clamped to one line so the panel's height cannot vary. -->
    <p
      v-if="chosen"
      class="text-muted-foreground line-clamp-1 min-h-[1.125rem] text-xs"
      :title="descriptionOf(chosen)"
      data-testid="method-description"
    >
      {{ descriptionOf(chosen) }}
    </p>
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
