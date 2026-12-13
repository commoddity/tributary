<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDownIcon } from '@lucide/vue'

import MethodPicker from '@/components/MethodPicker.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { methodLabel } from '@/lib/method-label'
import type { ResearchMethod, SourceOption } from '@/lib/research'

type KindCount = { kind: string; count: number }

const props = defineProps<{
  methods: ResearchMethod[]
  kinds: KindCount[]
  method: string
  selectedKinds: string[]
  includeNews: boolean
  works: string[]
  sourceResults?: SourceOption[]
  sourceSearching?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:method', name: string): void
  (e: 'update:selectedKinds', kinds: string[]): void
  (e: 'update:includeNews', value: boolean): void
  (e: 'update:works', works: string[]): void
  (e: 'blocked', reason: string): void
  (e: 'searchSources', query: string): void
}>()

/** open is whether the body is expanded. Collapsed is the ordinary path: defaults run. */
const open = ref(false)

/** offerable is what the library actually holds, minus the catch-all kind. */
const offerable = computed(() => props.kinds.filter((k) => k.kind !== 'other' && k.count > 0))

const chosen = computed(() => props.methods.find((m) => m.name === props.method))

/** worksMode decides the wording of the works control and whether it is required. */
const worksMode = computed(() => chosen.value?.works_mode ?? '')

const needsTwoWorks = computed(() => worksMode.value === 'filter' && props.works.length < 2)
const noKinds = computed(() => offerable.value.length > 0 && props.selectedKinds.length === 0)

/** blocked is the sentence that explains a disabled submit, or empty when it can submit. */
const blocked = computed(() => {
  if (noKinds.value) return 'Choose at least one kind of work to search.'
  if (needsTwoWorks.value) return 'Compare sources needs at least two works to compare.'
  return ''
})

/** summary is the collapsed line: departures from the default, or the default itself. */
const summary = computed(() => {
  const parts: string[] = [methodLabel(props.method)]
  const held = offerable.value.filter((k) => props.selectedKinds.includes(k.kind)).map((k) => k.kind)
  if (offerable.value.length > 0 && held.length !== offerable.value.length) {
    parts.push(held.length === 1 ? `${held[0]} only` : held.join(', '))
  }
  if (!props.includeNews) parts.push('news outlets excluded')
  if (props.works.length > 0) parts.push(`${props.works.length} works`)
  return parts.join(' · ')
})

function toggleKind(kind: string) {
  const next = props.selectedKinds.includes(kind)
    ? props.selectedKinds.filter((k) => k !== kind)
    : [...props.selectedKinds, kind]
  emit('update:selectedKinds', next)
}

function toggleKindOn(kind: string): boolean {
  return props.selectedKinds.includes(kind)
}

/** sourceQuery is what the reader typed; the parent runs the search, as the plan editor does. */
const sourceQuery = ref('')

function searchWorks() {
  const query = sourceQuery.value.trim()
  if (query !== '') emit('searchSources', query)
}

function addWork(title: string) {
  if (props.works.includes(title)) return
  emit('update:works', [...props.works, title])
}

/** selectable are the hits the reader has not already chosen. */
const selectable = computed(() => (props.sourceResults ?? []).filter((s) => !props.works.includes(s.title)))

watch(
  blocked,
  (reason) => emit('blocked', reason),
  { immediate: true },
)
</script>

<template>
  <div class="border-border bg-muted/40 rounded-lg border" data-testid="scope-panel">
    <button
      type="button"
      class="hover:bg-muted/60 flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left"
      :aria-expanded="open"
      aria-controls="scope-panel-body"
      data-testid="scope-panel-toggle"
      @click="open = !open"
    >
      <ChevronDownIcon
        aria-hidden="true"
        class="size-4 shrink-0 transition-transform duration-200"
        :class="open ? '' : '-rotate-90'"
      />
      <span class="font-display text-xs tracking-[0.14em] uppercase">Research setup</span>
      <span v-if="!open" class="text-muted-foreground truncate text-xs" data-testid="scope-panel-summary">
        {{ summary }}
      </span>
    </button>

    <div
      class="grid transition-[grid-template-rows,opacity] duration-200 ease-out motion-reduce:transition-none"
      :class="open ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
    >
      <div class="overflow-hidden">
        <div id="scope-panel-body" class="flex flex-col gap-4 px-3 pt-1 pb-3">
          <MethodPicker
            :methods="methods"
            :model-value="method"
            @update:model-value="emit('update:method', $event)"
          />

          <div class="flex flex-col gap-1.5" data-testid="scope-kinds">
            <span class="text-xs font-medium">Kinds</span>
            <p class="text-muted-foreground text-xs">
              What this library may be cited for. Anything filed as other is never searched.
            </p>
            <div class="flex flex-wrap gap-1">
              <button
                v-for="kind in offerable"
                :key="kind.kind"
                type="button"
                class="rounded-full border px-2 py-0.5 text-xs"
                :class="toggleKindOn(kind.kind) ? 'bg-foreground text-background border-foreground' : 'border-border'"
                :aria-pressed="toggleKindOn(kind.kind)"
                data-testid="scope-kind-pill"
                @click="toggleKind(kind.kind)"
              >
                {{ kind.kind }}
              </button>
            </div>
          </div>

          <div class="flex items-start gap-2" data-testid="scope-news">
            <Switch
              id="scope-news-switch"
              aria-label="News outlets"
              :model-value="includeNews"
              @update:model-value="emit('update:includeNews', $event)"
            />
            <div class="flex flex-col gap-1">
              <label for="scope-news-switch" class="text-xs font-medium">News outlets</label>
              <p class="text-muted-foreground text-xs">
                Outlets marked as journalism, which report events. This does not separate a paper
                from an opinion piece. Off drops those documents from the library.
              </p>
            </div>
          </div>

          <div v-if="worksMode !== ''" class="flex flex-col gap-1.5" data-testid="scope-works">
            <span class="text-xs font-medium">
              {{ worksMode === 'filter' ? 'Compare these' : 'Read these too' }}
            </span>
            <p class="text-muted-foreground text-xs">
              {{
                worksMode === 'filter'
                  ? 'The works this comparison sets against each other. These and only these are searched.'
                  : 'Works to read as well as the corpus, so the report may still cite others.'
              }}
            </p>
            <ul v-if="works.length > 0" class="flex flex-wrap gap-1">
              <li
                v-for="work in works"
                :key="work"
                class="border-border bg-background flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs"
              >
                {{ work }}
                <button
                  type="button"
                  :aria-label="`Remove ${work}`"
                  @click="emit('update:works', works.filter((w) => w !== work))"
                >
                  ×
                </button>
              </li>
            </ul>
            <!-- A button, not search-as-you-type: the plan editor's source search made the
                 same choice, because a live search moves the page on every keystroke. -->
            <div class="flex items-center gap-1.5">
              <input
                v-model="sourceQuery"
                type="search"
                class="border-input focus-visible:border-ring w-full rounded-md border bg-transparent px-2 py-1.5 text-sm"
                placeholder="Search works by title…"
                aria-label="Search works by title"
                data-testid="scope-work-search"
                @keydown.enter.prevent="searchWorks"
              />
              <Button
                type="button"
                variant="outline"
                size="sm"
                :disabled="sourceQuery.trim() === '' || sourceSearching === true"
                data-testid="scope-work-search-button"
                @click="searchWorks"
              >
                Search
              </Button>
            </div>
            <p v-if="sourceSearching === true" class="text-muted-foreground text-xs">Searching…</p>
            <ul v-else-if="selectable.length > 0" class="flex flex-col gap-0.5" data-testid="scope-work-results">
              <li v-for="option in selectable" :key="option.id">
                <button
                  type="button"
                  class="hover:bg-muted flex w-full items-baseline gap-1.5 rounded px-2 py-1 text-left text-xs"
                  data-testid="scope-work-result"
                  @click="addWork(option.title)"
                >
                  <span class="truncate">{{ option.title }}</span>
                  <span v-if="option.year" class="text-muted-foreground shrink-0">{{ option.year }}</span>
                </button>
              </li>
            </ul>
          </div>

          <p v-if="blocked !== ''" class="text-destructive text-xs" role="status" data-testid="scope-panel-blocked">
            {{ blocked }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
