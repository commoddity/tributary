import { onBeforeUnmount, watch, type Ref } from 'vue'

export function useOwnedPanel(options: {
  panelOpen: Ref<boolean>
  modalOpen: Ref<boolean>
  closePanel: () => void
}) {
  const { panelOpen, modalOpen, closePanel } = options

  let owns = false
  let releaseTimer: ReturnType<typeof setTimeout> | null = null

  function clearRelease() {
    if (releaseTimer !== null) {
      clearTimeout(releaseTimer)
      releaseTimer = null
    }
  }

  function claim() {
    clearRelease()
    owns = true
  }

  function release() {
    clearRelease()
    releaseTimer = setTimeout(() => {
      owns = false
      releaseTimer = null
    }, 0)
  }

  watch(modalOpen, (open) => {
    if (open) {
      return
    }
    clearRelease()
    if (owns && panelOpen.value) {
      closePanel()
    }
    owns = false
  })

  watch(panelOpen, (open) => {
    if (!open) {
      owns = false
    }
  })

  onBeforeUnmount(() => {
    clearRelease()
  })

  return { claim, release }
}
