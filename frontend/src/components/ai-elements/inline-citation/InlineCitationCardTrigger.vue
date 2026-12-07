<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Button } from '@/components/ui/button'
import { HoverCardTrigger } from '@/components/ui/hover-card'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  label: string
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <HoverCardTrigger as-child>
    <Button
      type="button"
      variant="secondary"
      size="xs"
      :class="props.class"
      v-bind="$attrs"
    >
      {{ label }}
    </Button>
  </HoverCardTrigger>
</template>
