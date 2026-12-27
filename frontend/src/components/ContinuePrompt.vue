<script setup lang="ts">
import { computed } from 'vue'

import { parseContinuePrompt } from '@/lib/continue-prompt'

const props = defineProps<{
  content: string
}>()

const blocks = computed(() => parseContinuePrompt(props.content))
</script>

<template>
  <div v-if="blocks" class="flex flex-col gap-2 text-left" data-testid="continue-prompt">
    <template v-for="(block, index) in blocks" :key="index">
      <p v-if="block.kind === 'text'">{{ block.text }}</p>
      <div v-else class="flex flex-col gap-1">
        <p v-if="block.heading">{{ block.heading }}</p>
        <ul class="list-disc pl-5">
          <li v-for="item in block.items" :key="item">{{ item }}</li>
        </ul>
      </div>
    </template>
  </div>
  <template v-else>{{ content }}</template>
</template>
