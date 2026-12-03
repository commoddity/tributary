<script setup lang="ts">
import type { ChatRole } from '@/components/ai-elements/local-ai'
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

interface Props {
  from: ChatRole
  class?: HTMLAttributes['class']
}

const props = defineProps<Props>()
</script>

<template>
  <div
    :class="
      cn(
        'group flex w-full gap-2',
        props.from === 'user' ? 'is-user ml-auto max-w-[80%] justify-end' : 'is-assistant',
        props.class,
      )
    "
    v-bind="$attrs"
  >
    <slot />
  </div>
</template>
