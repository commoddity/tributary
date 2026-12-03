<script setup lang="ts">
defineProps<{
  kinds: { kind: string; count: number }[]
  sources: { id: string; name: string; count: number }[]
  selectedKinds: string[]
  selectedSources: string[]
}>()

const emit = defineEmits<{
  toggleKind: [kind: string]
  toggleSource: [id: string]
}>()

function sourceLabel(source: { id: string; name: string }) {
  const name = source.name.trim()
  return name === '' ? source.id : name
}

function pressed(selected: boolean) {
  return selected ? 'true' : 'false'
}
</script>

<template>
  <div class="flex flex-wrap gap-2">
    <div role="group" aria-label="Kind">
      <button
        v-for="item in kinds"
        :key="item.kind"
        type="button"
        :aria-pressed="pressed(selectedKinds.includes(item.kind))"
        @click="emit('toggleKind', item.kind)"
      >
        {{ item.kind }}
      </button>
    </div>
    <div role="group" aria-label="Source">
      <button
        v-for="item in sources"
        :key="item.id"
        type="button"
        :aria-pressed="pressed(selectedSources.includes(item.id))"
        @click="emit('toggleSource', item.id)"
      >
        {{ sourceLabel(item) }}
      </button>
    </div>
  </div>
</template>
