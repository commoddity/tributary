<script setup lang="ts">
// import type { InputGroupButtonVariants } from '@/components/ui/input-group'
import type { ChatStatus } from '@/components/ai-elements/local-ai'
import type { HTMLAttributes } from 'vue'
import { CornerDownLeftIcon, Loader2Icon, SquareIcon, XIcon } from '@lucide/vue'
import { InputGroupButton } from '@/components/ui/input-group'
import { cn } from '@/lib/utils'
import { computed } from 'vue'

type InputGroupButtonProps = InstanceType<typeof InputGroupButton>['$props']

interface Props extends /* @vue-ignore */ InputGroupButtonProps {
  class?: HTMLAttributes['class']
  status?: ChatStatus
  variant?: InputGroupButtonProps['variant']
  size?: InputGroupButtonProps['size']
  /**
   * label puts visible words beside the icon.
   *
   * Absent in the dock by default: the composer's action is chosen by the segmented
   * control beside it, so a bare enter mark was enough. A labelled variant exists because
   * an icon-only button reads as decoration next to two labelled ones.
   */
  label?: string
  /** pinLabel holds the words to one width, so the icon does not slide as the label
   * changes between the armed actions ("Ask", "Clarify", "Research"). A label that cannot
   * change while it is shown, such as "Stop" for the whole of a run, wants its own width
   * instead, or the button carries empty space beside a short word. */
  pinLabel?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'default',
  size: 'icon-sm',
  pinLabel: true,
})

const icon = computed(() => {
  if (props.status === 'submitted') {
    return Loader2Icon
  }
  else if (props.status === 'streaming') {
    return SquareIcon
  }
  else if (props.status === 'error') {
    return XIcon
  }
  return CornerDownLeftIcon
})

function onClick(event: MouseEvent) {
  if (props.status !== 'streaming') {
    return
  }
  event.preventDefault()
  const form = (event.currentTarget as HTMLElement | null)?.closest('form')
  form?.requestSubmit()
}

const iconClass = computed(() => {
  if (props.status === 'submitted') {
    return 'size-4 animate-spin'
  }
  return 'size-4'
})

const { status, size, variant, pinLabel: _pinned, class: _cls, ...restProps } = props
</script>

<template>
  <InputGroupButton
    :aria-label="props.status === 'streaming' ? 'Stop' : (props.label ?? 'Submit')"
    @click="onClick"
    :class="cn(props.class)"
    :size="size"
    :variant="variant"
    type="submit"
    v-bind="restProps"
  >
    <slot>
      <!-- A fixed slot for the words. The label changes with the armed action ("Clarify",
           "Research"), and at the button's natural width the icon slid sideways as the
           word changed length. Pinning the text means only the letters change.
           `:key` replaces the node on a label change, which restarts the fade; the width
           is fixed above, so the new word arrives without the button moving.
           Unpinned for a label that cannot change while it is shown: a fixed slot beside a
           short word left the button wide with nothing in it. -->
      <span
        v-if="props.label"
        :key="props.label"
        class="font-display action-label-fade inline-block text-center"
        :class="props.pinLabel ? 'w-[4.75rem]' : ''"
      >{{ props.label }}</span>
      <component :is="icon" :class="iconClass" />
    </slot>
  </InputGroupButton>
</template>
