<script setup lang="ts">
import { ref } from 'vue'
import { BookOpenIcon, FileDownIcon, PrinterIcon } from '@lucide/vue'

import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { compileExportURL, downloadExport, type ExportKind } from '@/lib/export'

const props = withDefaults(defineProps<{
  /** jobId is the newest finished report's job, whose thread the export combines. */
  jobId: string
  /** right is the rail's inset from the viewport, tracking the open source panel. */
  right?: string
}>(), {
  right: '0.5rem',
})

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
    class="fixed top-1/2 z-30 hidden -translate-y-1/2 flex-col items-center gap-1 rounded-full border bg-background/85 p-1 shadow-sm backdrop-blur transition-[right] duration-500 ease-in-out motion-reduce:transition-none lg:flex"
    :style="{ right: props.right }"
    aria-label="Export the thread"
    data-testid="export-rail"
  >
    <TooltipProvider :ignore-non-keyboard-focus="true">
      <Tooltip v-for="button in buttons" :key="button.kind">
        <TooltipTrigger as-child>
          <button
            type="button"
            class="hover:bg-muted text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 inline-flex size-9 items-center justify-center rounded-full focus-visible:ring-2 focus-visible:outline-none disabled:opacity-40"
            :aria-label="button.label"
            :disabled="busy"
            :data-export="button.kind"
            @click="exportKind(button.kind)"
          >
            <component :is="button.icon" aria-hidden="true" class="size-4" />
          </button>
        </TooltipTrigger>
        <TooltipContent side="left" class="max-w-64">
          <p class="leading-snug font-medium">{{ button.label }}</p>
          <p class="text-background/70 text-xs leading-snug">{{ button.hint }}</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  </aside>
</template>
