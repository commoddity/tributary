<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import { youtubeNocookieEmbed } from '@/lib/youtube'

const TARGET = 'https://www.youtube-nocookie.com'

const props = defineProps<{
  videoId: string
  startSec: number
}>()

const frame = ref<HTMLIFrameElement | null>(null)
const reload = ref(0)
const accepted = ref(false)
const requestedSec = ref(props.startSec)
const srcStart = ref(props.startSec)

let listenTimer: ReturnType<typeof setInterval> | undefined
let replyTimer: ReturnType<typeof setTimeout> | undefined

const src = computed(() => youtubeNocookieEmbed(
  `https://www.youtube.com/watch?v=${props.videoId}`,
  { start_ms: srcStart.value * 1000 },
))

function post(payload: string) {
  const target = frame.value?.contentWindow
  if (!target) {
    return
  }
  target.postMessage(payload, TARGET)
}

function clearTimers() {
  if (listenTimer !== undefined) {
    clearInterval(listenTimer)
    listenTimer = undefined
  }
  if (replyTimer !== undefined) {
    clearTimeout(replyTimer)
    replyTimer = undefined
  }
}

function postListening() {
  post(JSON.stringify({ event: 'listening', id: 1, channel: 'widget' }))
}

function postSeek(seconds: number) {
  post(JSON.stringify({
    event: 'command',
    func: 'seekTo',
    args: [seconds, true],
    id: 1,
    channel: 'widget',
  }))
}

function arm() {
  clearTimers()
  postListening()
  listenTimer = setInterval(postListening, 250)
  replyTimer = setTimeout(() => {
    if (accepted.value || reload.value > 0) {
      return
    }
    srcStart.value = requestedSec.value
    reload.value = 1
  }, 2000)
}

function onLoad() {
  if (reload.value > 0) {
    return
  }
  arm()
}

function isReply(data: unknown): boolean {
  let payload: { event?: unknown, id?: unknown }
  if (typeof data === 'string') {
    try {
      payload = JSON.parse(data) as { event?: unknown, id?: unknown }
    } catch {
      return false
    }
  } else if (data && typeof data === 'object') {
    payload = data as { event?: unknown, id?: unknown }
  } else {
    return false
  }
  if (payload.id !== 1) {
    return false
  }
  return payload.event === 'initialDelivery'
    || payload.event === 'alreadyInitialized'
    || payload.event === 'onReady'
}

function onMessage(event: MessageEvent) {
  if (event.origin !== TARGET || !isReply(event.data)) {
    return
  }
  accepted.value = true
  clearTimers()
  postSeek(requestedSec.value)
}

watch(
  () => props.startSec,
  (seconds) => {
    requestedSec.value = seconds
    if (accepted.value) {
      postSeek(seconds)
    }
  },
)

function seek(seconds: number) {
  requestedSec.value = seconds
  if (accepted.value) {
    postSeek(seconds)
  }
}

defineExpose({ seek })

window.addEventListener('message', onMessage)
onBeforeUnmount(() => {
  window.removeEventListener('message', onMessage)
  clearTimers()
})
</script>

<template>
  <iframe
    ref="frame"
    :key="reload"
    :src="src"
    :data-reload="reload"
    title="Video"
    allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
    referrerpolicy="strict-origin-when-cross-origin"
    @load="onLoad"
  />
</template>
