<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { PromptInputMessage } from './types'
import { InputGroup } from '@/components/ui/input-group'
import { cn } from '@/lib/utils'
import { getCurrentInstance, inject, onMounted, onUnmounted, ref, watch } from 'vue'
import { usePromptInputProvider } from './context'
import { PROMPT_INPUT_KEY } from './types'

const props = defineProps<{
  class?: HTMLAttributes['class']
  /**
   * groupClass styles the bordered box the field sits in. A composer with a band
   * above it is one box with a header, so that band's neighbour drops its top
   * rounding and the two edges meet instead of leaving a notch.
   */
  groupClass?: HTMLAttributes['class']
  accept?: string
  multiple?: boolean
  globalDrop?: boolean
  maxFiles?: number
  maxFileSize?: number
  initialInput?: string
  /**
   * draft puts text back in the composer when the parent owns it.
   *
   * A research request that the server refuses stores nothing, so the composer
   * had already cleared itself and the reader's question was gone. The parent
   * sends the text it wants restored; the composer adopts it. It is an object
   * with a sequence number rather than a plain string, so restoring the same
   * text twice still triggers the watcher.
   */
  draft?: { text: string; seq: number }
}>()

const emit = defineEmits<{
  (e: 'submit', payload: PromptInputMessage): void
  (e: 'error', payload: { code: string, message: string }): void
}>()

const instance = getCurrentInstance()
const formRef = ref<HTMLFormElement | null>(null)

function getListener(name: 'onSubmit' | 'onError') {
  return instance?.vnode.props?.[name]
}

function callListener<T>(listener: unknown, payload: T) {
  if (Array.isArray(listener)) {
    return Promise.all(listener.map(fn => typeof fn === 'function' ? fn(payload) : undefined))
  }

  if (typeof listener === 'function') {
    return listener(payload)
  }
}

// --- Dual-mode context handling ---
const inheritedContext = inject(PROMPT_INPUT_KEY, null)
const localContext = inheritedContext
  ? null
  : usePromptInputProvider({
      initialInput: props.initialInput,
      maxFiles: props.maxFiles,
      maxFileSize: props.maxFileSize,
      accept: props.accept,
      onSubmit: (msg) => {
        const listener = getListener('onSubmit')
        if (listener)
          return callListener(listener, msg)

        emit('submit', msg)
      },
      onError: (err) => {
        const listener = getListener('onError')
        if (listener) {
          void Promise.resolve(callListener(listener, err)).catch((error) => {
            console.error('PromptInput onError listener failed:', error)
          })
          return
        }

        emit('error', err)
      },
    })

const context = inheritedContext || localContext

if (!context) {
  throw new Error('PromptInput context is missing.')
}

const { fileInputRef, addFiles, submitForm, setTextInput } = context

// A failed research request puts its question back. Watched rather than read once, because
// the failure arrives after the composer has already cleared.
//
// `immediate` is not optional: a refused first question takes the start screen away, so the
// composer that received the failure unmounts and a different one mounts in the dock. A
// non-immediate watcher only fires on a change, so that new instance started empty and the
// reader's words were lost anyway. The sequence number makes each restore apply once, so
// remounting cannot resurrect an older draft over what the reader has since typed.
let appliedDraft = 0
watch(
  () => props.draft,
  (draft) => {
    if (draft && draft.text !== '' && draft.seq > appliedDraft) {
      appliedDraft = draft.seq
      setTextInput(draft.text)
    }
  },
  { immediate: true },
)

function handleDragOver(e: DragEvent) {
  if (e.dataTransfer?.types?.includes('Files')) {
    e.preventDefault()
  }
}

function handleDrop(e: DragEvent) {
  if (e.dataTransfer?.types?.includes('Files')) {
    e.preventDefault()
  }
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    addFiles(e.dataTransfer.files)
  }
}

onMounted(() => {
  if (props.globalDrop) {
    document.addEventListener('dragover', handleDragOver)
    document.addEventListener('drop', handleDrop)
  }
})

onUnmounted(() => {
  if (props.globalDrop) {
    document.removeEventListener('dragover', handleDragOver)
    document.removeEventListener('drop', handleDrop)
  }
})

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files) {
    addFiles(input.files)
  }
  input.value = ''
}

function onSubmit(e: Event) {
  e.preventDefault()
  submitForm()
}
</script>

<template>
  <div>
    <input
      ref="fileInputRef"
      type="file"
      class="hidden"
      :accept="accept"
      :multiple="multiple"
      @change="onFileChange"
    >
    <form
      ref="formRef"
      :class="cn('w-full', props.class)"
      @submit="onSubmit"
      @dragover.prevent="handleDragOver"
      @drop.prevent.stop="handleDrop"
    >
      <InputGroup class="overflow-hidden" :class="props.groupClass">
        <slot />
      </InputGroup>
    </form>
  </div>
</template>
