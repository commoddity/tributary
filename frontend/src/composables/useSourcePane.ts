import { computed, ref } from 'vue'

import { parseReaderLocation } from '@/lib/reader-url'
import { readSavedReaderHref, saveReaderHref } from '@/composables/useReaderTab'

const href = ref<string | null>(readSavedReaderHref())
const location = computed(() => (href.value === null ? null : parseReaderLocation(href.value)))

export function useSourcePane() {
  function open(next: string) {
    href.value = next
    saveReaderHref(next)
  }

  function close() {
    href.value = null
    saveReaderHref(null)
  }

  return { href, location, open, close }
}
