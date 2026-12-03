<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { BookIcon } from '@lucide/vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  title: string
  detail?: string
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <div :class="cn('flex items-center gap-2', props.class)">
    <slot>
      <BookIcon class="h-4 w-4" />
      <span class="block font-medium">{{ props.title }}</span>
      <span v-if="props.detail">{{ props.detail }}</span>
    </slot>
  </div>
</template>
