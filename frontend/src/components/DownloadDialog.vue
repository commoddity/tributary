<script setup lang="ts">
/**
 * Confirms a file download before it starts.
 *
 * A single click that silently writes an EPUB to disk is the wrong default:
 * the reader cannot tell a preview from a transfer, and on a metered or shared
 * connection the size is the thing they would have wanted to know first. The
 * dialog states what is about to happen, and does nothing until asked.
 */
import { computed } from 'vue'

import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'

const props = defineProps<{
  open: boolean
  title: string
  authors?: string
  url: string
  /** Known file size in bytes; omitted when the server did not report one. */
  bytes?: number
}>()

const emit = defineEmits<{ 'update:open': [value: boolean]; confirm: [] }>()

/** fileFormat names the container from the URL, falling back to the generic. */
const fileFormat = computed(() => {
  const path = props.url.split(/[?#]/)[0] ?? ''
  const match = /\.([a-z0-9]+)$/i.exec(path)
  return match ? match[1]!.toUpperCase() : 'File'
})

/** fileSize renders bytes the way a download manager would, or nothing. */
const fileSize = computed(() => {
  const b = props.bytes
  if (b === undefined || !Number.isFinite(b) || b <= 0) return ''
  if (b < 1024) return `${b} bytes`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(0)} KB`
  return `${(b / (1024 * 1024)).toFixed(1)} MB`
})

const facts = computed(() => {
  const out: { label: string; value: string }[] = []
  if (props.authors) out.push({ label: 'Author', value: props.authors })
  out.push({ label: 'Format', value: fileFormat.value })
  if (fileSize.value) out.push({ label: 'Size', value: fileSize.value })
  out.push({ label: 'Host', value: hostOf(props.url) })
  return out
})

function hostOf(url: string): string {
  try {
    return new URL(url, window.location.origin).host
  } catch {
    return ''
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Download this book?</DialogTitle>
        <DialogDescription>
          The file will be saved to your device. Nothing else on this page changes.
        </DialogDescription>
      </DialogHeader>

      <p v-if="title" class="text-sm leading-snug font-semibold">{{ title }}</p>

      <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-xs">
        <template v-for="fact in facts" :key="fact.label">
          <dt class="text-muted-foreground">{{ fact.label }}</dt>
          <dd class="truncate">{{ fact.value }}</dd>
        </template>
      </dl>

      <p v-if="!fileSize" class="text-muted-foreground text-xs">
        The file size is not reported by the source before the download starts.
      </p>

      <DialogFooter>
        <button
          type="button"
          class="hover:bg-muted rounded-md border px-3 py-1.5 text-sm"
          @click="emit('update:open', false)"
        >
          Cancel
        </button>
        <button
          type="button"
          class="bg-primary text-primary-foreground hover:bg-primary/90 rounded-md px-3 py-1.5 text-sm font-medium"
          @click="emit('confirm')"
        >
          Download
        </button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
