import { computed, ref, watch, type Ref } from 'vue'

export function planTitleKey(title: string): string {
  return title.trim().toLowerCase()
}

export function planStageHas(titles: string[], title: string): boolean {
  const key = planTitleKey(title)
  return key !== '' && titles.some((item) => planTitleKey(item) === key)
}

export function usePlanStage(options: {
  activeJobId: Ref<string>
  stagedAdded: Ref<string[]>
  stagedRemoved: Ref<string[]>
}) {
  const { activeJobId, stagedAdded, stagedRemoved } = options

/** planStagedSources are focus works staged for the active plan modification. */
const planStagedSources = ref<string[]>([])
const planStagedRemoved = ref<string[]>([])
const planStagedExcluded = ref<string[]>([])
const planStagedFocusOnly = ref<boolean | null>(null)
const planStagedKinds = ref<Record<string, string>>({})


function planStageKey(jobId: string): string {
  return `tributary.plan_staged.${jobId}`
}

const planStagedPendingAdded = computed(() => {
  const merged: string[] = []
  for (const title of [...planStagedSources.value, ...stagedAdded.value]) {
    if (!planStageHas(merged, title)) merged.push(title)
  }
  return merged
})

const planStagedPendingRemoved = computed(() => {
  const merged: string[] = []
  for (const title of [...planStagedRemoved.value, ...stagedRemoved.value]) {
    if (!planStageHas(merged, title)) merged.push(title)
  }
  return merged
})

function loadPlanStage(jobId: string): void {
  planStagedSources.value = []
  planStagedRemoved.value = []
  planStagedExcluded.value = []
  planStagedFocusOnly.value = null
  planStagedKinds.value = {}
  if (jobId === '') return
  try {
    const raw = localStorage.getItem(planStageKey(jobId))
    if (!raw) return
    const parsed = JSON.parse(raw) as {
      added?: unknown
      removed?: unknown
      excluded?: unknown
      focusOnly?: unknown
      kinds?: unknown
    }
    planStagedSources.value = Array.isArray(parsed.added)
      ? parsed.added.filter((item): item is string => typeof item === 'string' && item.trim() !== '')
      : []
    planStagedRemoved.value = Array.isArray(parsed.removed)
      ? parsed.removed.filter((item): item is string => typeof item === 'string' && item.trim() !== '')
      : []
    planStagedExcluded.value = Array.isArray(parsed.excluded)
      ? parsed.excluded.filter((item): item is string => typeof item === 'string' && item.trim() !== '')
      : []
    planStagedFocusOnly.value = typeof parsed.focusOnly === 'boolean' ? parsed.focusOnly : null
    planStagedKinds.value =
      parsed.kinds && typeof parsed.kinds === 'object'
        ? Object.fromEntries(
            Object.entries(parsed.kinds as Record<string, unknown>).filter(
              (entry): entry is [string, string] => typeof entry[1] === 'string' && entry[1] !== '',
            ),
          )
        : {}
  } catch {
    // Storage may be unavailable or malformed; the in-memory stage still works.
  }
}

function persistPlanStage(jobId: string): void {
  if (jobId === '') return
  try {
    const key = planStageKey(jobId)
    const added = planStagedSources.value.filter((title) => planTitleKey(title) !== '')
    const removed = planStagedRemoved.value.filter((title) => planTitleKey(title) !== '')
    const excluded = planStagedExcluded.value.filter((title) => planTitleKey(title) !== '')
    const focusOnly = planStagedFocusOnly.value
    const kinds: Record<string, string> = {}
    for (const title of added) {
      const kind = planStagedKinds.value[planTitleKey(title)]
      if (kind) kinds[planTitleKey(title)] = kind
    }
    if (
      added.length === 0 &&
      removed.length === 0 &&
      excluded.length === 0 &&
      focusOnly === null &&
      Object.keys(kinds).length === 0
    ) {
      localStorage.removeItem(key)
      return
    }
    localStorage.setItem(key, JSON.stringify({ added, removed, excluded, focusOnly, kinds }))
  } catch {
    // Storage may be unavailable or full; the stage still holds for this visit.
  }
}

function clearPlanStage(jobId: string): void {
  planStagedSources.value = []
  planStagedRemoved.value = []
  planStagedExcluded.value = []
  planStagedFocusOnly.value = null
  planStagedKinds.value = {}
  if (jobId === '') return
  try {
    localStorage.removeItem(planStageKey(jobId))
  } catch {
    // Storage may be unavailable; the in-memory stage is already cleared.
  }
}

watch(
  activeJobId,
  (jobId) => {
    loadPlanStage(jobId)
  },
  { immediate: true },
)

watch(
  [planStagedSources, planStagedRemoved, planStagedExcluded, planStagedFocusOnly, planStagedKinds],
  () => {
    persistPlanStage(activeJobId.value)
  },
  { deep: true },
)

  return {
    planStagedSources,
    planStagedRemoved,
    planStagedExcluded,
    planStagedFocusOnly,
    planStagedKinds,
    planStagedPendingAdded,
    planStagedPendingRemoved,
    loadPlanStage,
    persistPlanStage,
    clearPlanStage,
  }
}
