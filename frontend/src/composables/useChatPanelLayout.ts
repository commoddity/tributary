import { computed } from 'vue'

import { noticeFor } from '@/lib/errors'
import { usePanelLayout, type PanelSide } from '@/composables/usePanelLayout'

export const actionPill = 'inline-flex shrink-0 items-center whitespace-nowrap px-3 text-sm transition-colors'

export function actionClass(selected: boolean): string {
  return selected
    ? 'bg-primary text-primary-foreground hover:bg-primary/90'
    : 'text-muted-foreground hover:bg-muted hover:text-foreground'
}

export function useChatPanelLayout() {
  const { leftWidth, leftCollapsed, rightWidth, rightCollapsed, setWidth } = usePanelLayout()

  const sourceOpen = computed(() => !rightCollapsed.value)

  function toggleSourcePanel() {
    rightCollapsed.value = !rightCollapsed.value
  }

  function collapseSidePanels(): void {
    leftCollapsed.value = true
    rightCollapsed.value = true
  }

  function sideWidth(side: PanelSide) {
    return side === 'left' ? leftWidth.value : rightWidth.value
  }

  return {
    leftWidth,
    leftCollapsed,
    rightWidth,
    rightCollapsed,
    setWidth,
    sourceOpen,
    toggleSourcePanel,
    collapseSidePanels,
    sideWidth,
  }
}

export function useRaiseToast(showToast: (notice: { message: string; detail?: string }) => void) {
  return function raise(err: unknown, fallback: string) {
    const notice = noticeFor(err, fallback)
    showToast({ message: notice.message, detail: notice.detail })
  }
}
