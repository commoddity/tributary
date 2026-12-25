import { computed, ref, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import type { ResearchTurnPayload } from '@/lib/api'
import type { ResearchMethod, ResearchPlan } from '@/lib/research'
import { PLAN_MAX_SOURCES } from '@/lib/research'
import { newsModeOf, type NewsMode } from '@/lib/scope-summary'
import { planStageHas, planTitleKey, usePlanStage } from '@/composables/usePlanStage'
import { planSourceCount, reducePlanStage, type PlanStageSnapshot } from '@/lib/plan-diff'

export type ScopeChoice = {
  method: string
  selectedKinds: string[]
  newsMode: NewsMode
  works: string[]
  workKinds: Record<string, string>
  focusOnly: boolean
  allTime?: boolean
  publishedAfter?: string
  publishedBefore?: string
}

export function useResearchScope(deps: {
  messages: Ref<ChatMessage[]>
  activePlan: Ref<ChatMessage | null>
  jobScopes: Ref<Record<string, ResearchTurnPayload['scope']>>
  researchJobId: Ref<string>
  journalismCount: Ref<number>
  showToast: (toast: { message: string; detail?: string }) => void
  addFocusWork: (title: string) => void
  removeFocusWork: (title: string) => void
  openSidebar: () => void
}) {
  const {
    messages,
    activePlan,
    jobScopes,
    researchJobId,
    journalismCount,
    showToast,
    addFocusWork,
    removeFocusWork,
    openSidebar,
  } = deps

  const researchMethods = ref<ResearchMethod[]>([])
  const scopeMethod = ref('')
  const scopeKinds = ref<{ kind: string; count: number }[]>([])
  const scopeKindsOn = ref<string[]>([])
  const scopeNewsMode = ref<NewsMode>('all')
  const scopeWorks = ref<string[]>([])
  const scopeFocusOnly = ref(false)
  const scopeAllTime = ref(true)
  const scopeFrom = ref('')
  const scopeTo = ref('')
  const scopeWorkKinds = ref<Record<string, string>>({})
  const planStagedMethod = ref('')
  const scopeDraftWorks = ref<string[]>([])
  const scopeDraftWorkKinds = ref<Record<string, string>>({})
  const dockOpen = ref(false)
  const stagedAdded = ref<string[]>([])
  const stagedRemoved = ref<string[]>([])
  const activeAddTarget = ref<'setup' | 'plan' | 'continue' | ''>('')

  const activePlanJobId = computed(() => activePlan.value?.payload?.job_id ?? '')
  const {
    planStagedSources,
    planStagedRemoved,
    planStagedExcluded,
    planStagedFocusOnly,
    planStagedKinds,
    planStagedPendingAdded,
    planStagedPendingRemoved,
    persistPlanStage,
    clearPlanStage,
  } = usePlanStage({
    activeJobId: activePlanJobId,
    stagedAdded,
    stagedRemoved,
  })

  const methodBlurbs = computed<Record<string, string>>(() => {
    const out: Record<string, string> = {}
    for (const method of researchMethods.value) {
      const sentence = (method.description ?? '').trim() || (method.when_to_use ?? '').trim()
      if (sentence !== '') out[method.name] = sentence
    }
    return out
  })

  const threadScope = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const payload = messages.value[i]?.payload
      if (messages.value[i]?.kind === 'research_plan' && payload?.scope) {
        return payload.scope
      }
    }
    const id = researchJobId.value
    return id !== '' ? jobScopes.value[id] : undefined
  })

  const threadScopeKinds = computed(() => threadScope.value?.kinds ?? [])
  const threadNewsMode = computed(() => newsModeOf(threadScope.value ?? {}))

  function stageThreadMethod(name: string) {
    planStagedMethod.value =
      activePlan.value !== null && name !== (activePlan.value.payload?.method ?? '') ? name : ''
  }

  function saveScope(choice: ScopeChoice) {
    scopeMethod.value = choice.method
    scopeKindsOn.value = choice.selectedKinds
    scopeNewsMode.value = journalismCount.value === 0 ? 'all' : choice.newsMode
    scopeWorks.value = choice.works
    scopeFocusOnly.value = choice.focusOnly
    scopeAllTime.value = choice.allTime ?? true
    scopeFrom.value = choice.publishedAfter ?? ''
    scopeTo.value = choice.publishedBefore ?? ''
    const kept: Record<string, string> = {}
    for (const title of choice.works) {
      const kind = choice.workKinds[title]
      if (kind !== undefined) kept[title] = kind
    }
    scopeWorkKinds.value = kept
    scopeDraftWorks.value = [...choice.works]
    scopeDraftWorkKinds.value = { ...kept }
  }

  function currentPlanSourceCount(): number {
    const payload = activePlan.value?.payload
    if (!payload) return 0
    return planSourceCount({
      concepts: payload.concepts as ResearchPlan['concepts'] | undefined,
      pendingAdded: planStagedPendingAdded.value,
      pendingRemoved: planStagedPendingRemoved.value,
    })
  }

  function commitPlanStage(next: PlanStageSnapshot) {
    planStagedSources.value = next.added
    planStagedRemoved.value = next.removed
    planStagedExcluded.value = next.excluded
    planStagedFocusOnly.value = next.focusOnly
    planStagedKinds.value = next.kinds
    persistPlanStage(activePlan.value?.payload?.job_id ?? '')
  }

  function snapshotPlanStage(): PlanStageSnapshot {
    return {
      added: planStagedSources.value,
      removed: planStagedRemoved.value,
      excluded: planStagedExcluded.value,
      focusOnly: planStagedFocusOnly.value,
      kinds: planStagedKinds.value,
    }
  }

  function stagePlanAddition(title: string, kind?: string) {
    const trimmed = title.trim()
    if (trimmed === '') return
    const alreadyStaged =
      planStageHas(planStagedSources.value, trimmed) || planStageHas(stagedAdded.value, trimmed)
    if (!alreadyStaged && currentPlanSourceCount() >= PLAN_MAX_SOURCES) {
      showToast({
        message: `This plan already holds the most sources it can (${PLAN_MAX_SOURCES}).`,
        detail: 'Remove a focus work before adding another.',
      })
      return
    }
    commitPlanStage(reducePlanStage(snapshotPlanStage(), { type: 'add', title: trimmed, kind }))
  }

  function stagePlanExclusion(title: string) {
    const trimmed = title.trim()
    if (trimmed === '') return
    commitPlanStage(reducePlanStage(snapshotPlanStage(), { type: 'toggle-exclusion', title: trimmed }))
  }

  function addPlanWorkFromCard(_jobId: string, title: string) {
    stagePlanAddition(title)
    dockOpen.value = false
  }

  function stagePlanFocusOnly(value: boolean) {
    commitPlanStage(reducePlanStage(snapshotPlanStage(), { type: 'focus-only', value }))
  }

  function removePlanWorkFromCard(title: string) {
    const key = planTitleKey(title)
    const addedIdx = planStagedSources.value.findIndex((t) => planTitleKey(t) === key)
    commitPlanStage(reducePlanStage(snapshotPlanStage(), { type: 'remove', title }))
    if (addedIdx === -1) {
      dockOpen.value = true
    }
  }

  function openRightBrowseFor(target: 'setup' | 'plan' | 'continue') {
    activeAddTarget.value = target
    if (target === 'setup') {
      scopeDraftWorks.value = [...scopeWorks.value]
      scopeDraftWorkKinds.value = { ...scopeWorkKinds.value }
    }
    openSidebar()
  }

  function addWorkFromSidebar(title: string, kind?: string) {
    const trimmed = title.trim()
    if (trimmed === '') return
    if (activeAddTarget.value === 'continue') {
      addFocusWork(trimmed)
      return
    }
    if (activeAddTarget.value === 'plan') {
      stagePlanAddition(trimmed, kind)
      return
    }
    if (activeAddTarget.value === 'setup' && !scopeDraftWorks.value.includes(trimmed)) {
      scopeDraftWorks.value = [...scopeDraftWorks.value, trimmed]
      if (kind) {
        scopeDraftWorkKinds.value = { ...scopeDraftWorkKinds.value, [trimmed]: kind }
      }
    }
  }

  function removeWorkFromSidebar(title: string) {
    const trimmed = title.trim()
    if (trimmed === '') return
    if (activeAddTarget.value === 'continue') {
      removeFocusWork(trimmed)
      return
    }
    if (activeAddTarget.value === 'plan') {
      removePlanWorkFromCard(trimmed)
      return
    }
    if (activeAddTarget.value === 'setup') {
      scopeDraftWorks.value = scopeDraftWorks.value.filter((work) => work !== trimmed)
      const { [trimmed]: _gone, ...rest } = scopeDraftWorkKinds.value
      scopeDraftWorkKinds.value = rest
    }
  }

  return {
    researchMethods,
    scopeMethod,
    scopeKinds,
    scopeKindsOn,
    scopeNewsMode,
    scopeWorks,
    scopeFocusOnly,
    scopeAllTime,
    scopeFrom,
    scopeTo,
    scopeWorkKinds,
    planStagedMethod,
    scopeDraftWorks,
    scopeDraftWorkKinds,
    dockOpen,
    stagedAdded,
    stagedRemoved,
    activeAddTarget,
    planStagedSources,
    planStagedRemoved,
    planStagedExcluded,
    planStagedFocusOnly,
    planStagedKinds,
    planStagedPendingAdded,
    planStagedPendingRemoved,
    persistPlanStage,
    clearPlanStage,
    methodBlurbs,
    threadScope,
    threadScopeKinds,
    threadNewsMode,
    stageThreadMethod,
    saveScope,
    currentPlanSourceCount,
    stagePlanAddition,
    stagePlanExclusion,
    addPlanWorkFromCard,
    stagePlanFocusOnly,
    removePlanWorkFromCard,
    openRightBrowseFor,
    addWorkFromSidebar,
    removeWorkFromSidebar,
  }
}
