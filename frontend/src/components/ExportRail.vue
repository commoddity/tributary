<script setup lang="ts">
import { ref } from 'vue'
import { BookOpenIcon, FileDownIcon, PrinterIcon } from '@lucide/vue'

import { compileExportURL, downloadExport, type ExportKind } from '@/lib/export'

const props = defineProps<{
  /** jobId is the newest finished report's job, whose thread the export combines. */
  jobId: string
}>()

const emit = defineEmits<{
  failed: [message: string]
}>()

const busy = ref(false)

const buttons: { kind: ExportKind; label: string; hint: string; icon: typeof PrinterIcon }[] = [
  { kind: 'html', label: 'Print or save as PDF', hint: 'Opens the print view of every report in this thread', icon: PrinterIcon },
  { kind: 'epub', label: 'Download as EPUB', hint: 'Every report in this thread as one e-reader book', icon: BookOpenIcon },
  { kind: 'markdown', label: 'Download as Markdown', hint: 'Every report in this thread as one Markdown file', icon: FileDownIcon },
]

async function exportKind(kind: ExportKind) {
  if (props.jobId === '' || busy.value) return
  busy.value = true
  try {
    await downloadExport(compileExportURL(props.jobId, kind), kind)
  } catch (err) {
    emit('failed', err instanceof Error ? err.message : 'The thread could not be exported.')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <aside
    v-if="jobId !== ''"
    class="sticky top-0 hidden shrink-0 flex-col items-center gap-1 self-start rounded-full border bg-background/85 p-1 shadow-sm backdrop-blur lg:flex"
    aria-label="Export the thread"
    data-testid="export-rail"
  >
    <button
      v-for="button in buttons"
      :key="button.kind"
      type="button"
      class="hover:bg-muted text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 inline-flex size-9 items-center justify-center rounded-full focus-visible:ring-2 focus-visible:outline-none disabled:opacity-40"
      :aria-label="button.label"
      :title="`${button.label} — ${button.hint}`"
      :disabled="busy"
      :data-export="button.kind"
      @click="exportKind(button.kind)"
    >
      <component :is="button.icon" aria-hidden="true" class="size-4" />
    </button>
  </aside>
</template>
