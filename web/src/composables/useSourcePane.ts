import { computed, ref } from 'vue'

import { parseReaderLocation } from '@/lib/reader-url'

const href = ref<string | null>(null)
const location = computed(() => (href.value === null ? null : parseReaderLocation(href.value)))

export function useSourcePane() {
  function open(next: string) {
    href.value = next
  }

  function close() {
    href.value = null
  }

  return { href, location, open, close }
}
