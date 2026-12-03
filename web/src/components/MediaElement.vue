<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  kind: 'audio' | 'video'
  src: string
  startSec: number
}>()

const media = ref<HTMLMediaElement | null>(null)
const metadataReady = ref(false)
const pendingSec = ref<number | null>(null)

watch(
  () => props.src,
  () => {
    metadataReady.value = false
    pendingSec.value = null
  },
)

function applyTime(seconds: number) {
  if (!metadataReady.value || media.value === null) {
    return
  }
  media.value.currentTime = seconds
}

function onLoadedMetadata() {
  metadataReady.value = true
  const seconds = pendingSec.value ?? props.startSec
  pendingSec.value = null
  applyTime(seconds)
}

watch(
  () => props.startSec,
  (seconds) => {
    if (metadataReady.value) {
      applyTime(seconds)
    }
  },
)

function seek(seconds: number) {
  if (!metadataReady.value) {
    pendingSec.value = seconds
    return
  }
  applyTime(seconds)
}

defineExpose({ seek })
</script>

<template>
  <audio
    v-if="kind === 'audio'"
    ref="media"
    controls
    :src="src"
    @loadedmetadata="onLoadedMetadata"
  />
  <video
    v-else
    ref="media"
    controls
    playsinline
    :src="src"
    @loadedmetadata="onLoadedMetadata"
  />
</template>
