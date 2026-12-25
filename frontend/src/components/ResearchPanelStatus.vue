<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { planningStatusText } from '@/lib/research-narration'

const props = defineProps<{
  question: string
  status: string
  flavour: string
  state?: string
  method?: string
}>()

const TYPE_CHAR_MS = 28

const shownFlavour = ref('')
let target = ''
let typed = 0
let charTimer: ReturnType<typeof setTimeout> | undefined

function stopTyping(): void {
  if (charTimer !== undefined) clearTimeout(charTimer)
  charTimer = undefined
}

function tick(): void {
  charTimer = undefined
  if (typed < target.length) {
    typed += 1
    shownFlavour.value = target.slice(0, typed)
    if (typed < target.length) {
      charTimer = setTimeout(tick, TYPE_CHAR_MS)
    }
  }
}

function schedule(): void {
  if (charTimer === undefined && typed < target.length) {
    charTimer = setTimeout(tick, TYPE_CHAR_MS)
  }
}

/** setFlavour continues an already streaming prefix rather than restarting it. */
function setFlavour(next: string): void {
  if (target !== '' && next.startsWith(target)) {
    target = next
    schedule()
    return
  }
  stopTyping()
  target = next
  typed = 0
  shownFlavour.value = ''
  if (target === '') return
  charTimer = setTimeout(tick, TYPE_CHAR_MS)
}

watch(
  () => props.flavour,
  (line) => setFlavour(line),
  { immediate: true },
)

onBeforeUnmount(stopTyping)

const questionPresent = computed(() => props.question.trim() !== '')
const statusPresent = computed(() => props.status.trim() !== '')
const fallbackStatus = computed(() => {
  switch (props.state) {
    case 'planning':
      return planningStatusText(props.method)
    case 'harvesting':
      return 'Reading the corpus'
    case 'writing':
      return 'Writing the report'
    case 'reviewing':
      return 'Reviewing the draft'
    default:
      return 'Working on the research'
  }
})
</script>

<template>
  <div class="flex flex-col">
    <div class="border-border flex shrink-0 flex-col gap-0.5 border-b px-3 py-2">
      <span class="text-muted-foreground text-[0.65rem] tracking-[0.14em] uppercase">Working on</span>
      <div class="min-h-14">
        <p
          v-if="questionPresent"
          class="text-sm leading-snug font-medium break-words"
          data-testid="research-flow-working-on"
        >
          {{ question }}
        </p>
      </div>
    </div>
    <div class="status-section flex shrink-0 flex-col items-stretch px-3 py-2" data-testid="research-flow-status-section">
      <div class="status-row flex items-start gap-2">
        <span aria-hidden="true" class="reading-dot mt-[0.3rem] inline-block size-1.5 shrink-0 rounded-full bg-primary" />
        <div class="status-slot relative min-w-0 flex-1">
          <template v-if="statusPresent">
            <p
              aria-hidden="true"
              class="invisible status-text break-words"
              data-testid="research-flow-status-measure"
            >
              {{ status }}
            </p>
            <Transition name="fade-only">
              <span
                :key="status"
                class="status-shimmer status-text absolute inset-0 block break-words"
                data-testid="research-flow-status"
              >
                {{ status }}
              </span>
            </Transition>
          </template>
          <p
            v-else
            class="status-fallback status-text text-muted-foreground break-words"
            data-testid="research-flow-status"
            aria-live="polite"
          >
            {{ fallbackStatus }}
          </p>
        </div>
      </div>
      <div class="flavour-slot mt-1 pl-3.5">
        <p
          class="flavour-typing status-text text-muted-foreground italic break-words"
          data-testid="research-flow-flavour"
        >
          {{ shownFlavour }}
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.fade-only-enter-active,
.fade-only-leave-active {
  transition: opacity 240ms ease;
}

.fade-only-enter-from,
.fade-only-leave-to {
  opacity: 0;
}

.reading-dot {
  animation: reading-pulse 1.6s ease-in-out infinite;
}

.status-section {
  --status-line: 1.25rem;
  height: calc(4 * var(--status-line) + 1.125rem);
  overflow: hidden;
}

.status-row {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-start;
  max-height: calc(3 * var(--status-line));
  overflow: hidden;
}

.status-text {
  line-height: var(--status-line);
  text-align: left;
}

.status-slot {
  position: relative;
  max-height: calc(3 * var(--status-line));
  overflow: hidden;
}

.status-shimmer {
  background: linear-gradient(
    90deg,
    var(--foreground) 0%,
    var(--foreground) 35%,
    var(--muted-foreground) 50%,
    var(--foreground) 65%,
    var(--foreground) 100%
  );
  background-size: 220% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: status-shimmer 3s linear infinite;
}

@keyframes status-shimmer {
  0% {
    background-position: 100% 0;
  }
  100% {
    background-position: 0% 0;
  }
}

.flavour-slot {
  display: flex;
  align-items: flex-start;
  flex: 0 0 auto;
  min-height: var(--status-line);
  margin-top: 0.125rem;
  overflow: visible;
}

.flavour-typing {
  white-space: pre-wrap;
}

@keyframes reading-pulse {
  0%,
  100% {
    opacity: 0.35;
    transform: scale(0.85);
  }
  50% {
    opacity: 1;
    transform: scale(1.1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .reading-dot,
  .status-shimmer {
    animation: none;
  }

  .status-shimmer {
    background: none;
    color: inherit;
  }

  .fade-only-enter-active,
  .fade-only-leave-active {
    transition: none;
  }
}
</style>
