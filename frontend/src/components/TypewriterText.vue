<script setup lang="ts">
import { computed, toRef } from 'vue'

import { useTypewriterText } from '@/composables/useTypewriterText'

const props = withDefaults(
  defineProps<{
    text: string
    active?: boolean
  }>(),
  { active: true },
)

const emit = defineEmits<{
  done: []
}>()

const activeRef = toRef(() => props.active)
const textRef = toRef(() => props.text)

const { shown, start } = useTypewriterText(activeRef, textRef, undefined, () => emit('done'))

const display = computed(() => (props.active ? shown.value : props.text))

function begin() {
  start()
}

defineExpose({ begin })
</script>

<template>
  <span data-testid="typewriter-text">{{ display }}</span>
</template>
