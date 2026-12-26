<script setup lang="ts">
import { computed, ref } from 'vue'
import { BugIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import { useToast } from '@/composables/useToast'
import { downloadDebugBundle } from '@/lib/debug-export'
import { noticeFor } from '@/lib/errors'

const props = defineProps<{ conversationId: string }>()

const { show } = useToast()
const busy = ref(false)

const disabledReason = computed(() =>
  props.conversationId === ''
    ? 'Open a thread first: the debug bundle is exported per conversation.'
    : '',
)

async function download() {
  if (props.conversationId === '' || busy.value) {
    return
  }
  busy.value = true
  try {
    await downloadDebugBundle(props.conversationId)
  } catch (err) {
    show(noticeFor(err, 'The debug bundle could not be downloaded.'))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Button
    type="button"
    variant="ghost"
    size="sm"
    class="flex h-full w-full items-center justify-center gap-1.5 rounded-full border-transparent bg-transparent px-3 text-stop hover:bg-stop/15 hover:text-stop"
    :disabled="conversationId === '' || busy"
    :title="disabledReason || 'Download every prompt, query and passage this thread saw'"
    data-testid="debug-export"
    @click="download"
  >
    <BugIcon aria-hidden="true" class="size-3.5" />
    DEBUG
  </Button>
</template>
