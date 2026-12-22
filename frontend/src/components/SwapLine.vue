<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { cn } from '@/lib/utils'

const props = withDefaults(defineProps<{
  text: string
  class?: string
  title?: string
  testId?: string
}>(), {
  class: '',
  title: undefined,
  testId: undefined,
})

const box = ref<HTMLElement | null>(null)
const height = ref<number | null>(null)
let settle: ReturnType<typeof setTimeout> | undefined

const boxStyle = () => (height.value === null ? undefined : { height: `${height.value}px` })

function rest() {
  clearTimeout(settle)
  height.value = null
}

function onBeforeLeave() {
  if (box.value) {
    height.value = box.value.getBoundingClientRect().height
  }
}

function onEnter(el: Element) {
  const target = (el as HTMLElement).offsetHeight
  const from = height.value ?? box.value?.getBoundingClientRect().height ?? 0
  if (Math.abs(target - from) < 0.5) {
    rest()
    return
  }
  height.value = from
  const grow = () => {
    height.value = target
    clearTimeout(settle)
    settle = setTimeout(rest, 340)
  }
  if (typeof requestAnimationFrame === 'function') {
    requestAnimationFrame(grow)
  } else {
    grow()
  }
}

function onAfterLeave() {
  if (props.text === '') {
    rest()
  }
}

onBeforeUnmount(() => clearTimeout(settle))
</script>

<template>
  <div
    ref="box"
    class="relative w-full overflow-hidden transition-[height] duration-300 ease-out motion-reduce:transition-none"
    :style="boxStyle()"
    :data-testid="testId ? `${testId}-box` : undefined"
  >
    <Transition
      mode="out-in"
      enter-active-class="swap-line-enter"
      leave-active-class="swap-line-leave"
      @before-leave="onBeforeLeave"
      @enter="onEnter"
      @after-leave="onAfterLeave"
    >
      <p
        v-if="text !== ''"
        :key="text"
        :class="cn('w-full break-words', props.class)"
        :title="title"
        :data-testid="testId"
      >
        {{ text }}
      </p>
    </Transition>
  </div>
</template>
