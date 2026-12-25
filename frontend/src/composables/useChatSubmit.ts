import { computed, type ComputedRef, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { followUpPlaceholderFor, startPlaceholderFor } from '@/composables/useChatComposer'
import { rangeProblem, dayOf } from '@/lib/date-range'
import { runningResearchState } from '@/lib/plan-diff'
import { scopeSummary } from '@/lib/scope-summary'

export type ChatSubmitDeps = {
  messages: Ref<ChatMessage[]>
  streaming: Ref<boolean>
  clarifying: Ref<boolean>
  dockOpen: Ref<boolean>
  composerText: Ref<string>
  researchState: Ref<string>
  openJobState: Ref<string>
  researchMethods: Ref<{ name: string; works_mode?: string; needs_range?: boolean; requirement?: string }[]>
  scopeMethod: Ref<string>
  scopeKinds: Ref<{ kind: string }[]>
  scopeKindsOn: Ref<string[]>
  scopeNewsMode: Ref<'all' | 'only' | 'exclude'>
  scopeWorks: Ref<string[]>
  scopeFocusOnly: Ref<boolean>
  scopeAllTime: Ref<boolean>
  scopeFrom: Ref<string>
  scopeTo: Ref<string>
  journalismCount: Ref<number>
  activePlan: Ref<ChatMessage | null>
  followUpReport: Ref<ResearchTurnPayload | null | undefined>
  planStagedMethod: Ref<string>
  latestReportJobId: Ref<string>
  latestReportMethod: Ref<string>
  focusWorks: Ref<string[]>
  focusOnly: Ref<boolean>
  followUpAction: Ref<'further' | 'clarify'>
  aims: Ref<unknown[]>
  isSimpleRetrievalReport: ComputedRef<boolean>
  clearStaged: () => void
  restoreComposer: (text: string) => void
  requestStop: () => void
  showToast: (toast: { message: string; detail?: string }) => void
  questionText: (text: string) => string
  askResearch: (text: string, followUpOf?: string, method?: string, works?: string[], focusOnly?: boolean) => unknown
  askClarification: (reportJobId: string, text: string) => unknown
  planStopped: (payload: ResearchTurnPayload) => boolean
}

export function useChatSubmit(deps: ChatSubmitDeps) {
  const {
    messages,
    streaming,
    clarifying,
    dockOpen,
    composerText,
    researchState,
    openJobState,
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
    journalismCount,
    activePlan,
    followUpReport,
    planStagedMethod,
    latestReportJobId,
    latestReportMethod,
    focusWorks,
    focusOnly,
    followUpAction,
    aims,
    isSimpleRetrievalReport,
    clearStaged,
    restoreComposer,
    requestStop,
    showToast,
    questionText,
    askResearch,
    askClarification,
    planStopped,
  } = deps

  const reportCount = computed(
    () =>
      messages.value.filter(
        (message) => message.kind === 'research_report' && message.payload?.compiled !== true,
      ).length,
  )

  const compileState = computed(() => {
    const reports = messages.value.filter((message) => message.kind === 'research_report')
    const newest = reports[reports.length - 1]
    if (!newest || newest.payload?.compiled === true) {
      return 0
    }
    return reports.filter((message) => message.payload?.compiled !== true).length
  })

  const hasStoppedPlan = computed(() =>
    messages.value.some(
      (message) =>
        message.kind === 'research_plan' && message.payload !== undefined && planStopped(message.payload),
    ),
  )

  const startPlaceholder = computed(() => startPlaceholderFor(scopeMethod.value))

  const firstTurnRequirement = computed(() => {
    if (messages.value.length > 0) return ''
    const method = researchMethods.value.find((item) => item.name === scopeMethod.value)
    if (!method) return ''
    if (method.works_mode === 'filter' && scopeWorks.value.length < 2) {
      return method.requirement ?? 'This method needs at least two works.'
    }
    if (method.needs_range === true && !scopeAllTime.value) {
      const problem = rangeProblem(dayOf(scopeFrom.value), dayOf(scopeTo.value))
      if (problem !== '') return problem
    }
    return ''
  })

  const startScopeLine = computed(() =>
    scopeSummary({
      selectedKinds: scopeKindsOn.value,
      offerableKinds: scopeKinds.value.map((item) => item.kind),
      newsMode: journalismCount.value === 0 ? 'all' : scopeNewsMode.value,
      works: scopeWorks.value,
      focusOnly: scopeFocusOnly.value,
      from: dayOf(scopeFrom.value),
      to: dayOf(scopeTo.value),
    }),
  )

  const composerHint = computed(() => {
    switch (openJobState.value) {
      case 'planning':
        return 'Drafting a plan for your question…'
      case 'harvesting':
      case 'writing':
      case 'reviewing':
        return 'Reading the corpus. Your next question can wait until this finishes.'
      case 'switching':
      case 'editing':
        return 'Applying your change to the plan…'
      default:
        break
    }
    if (reportCount.value > 0) {
      return followUpPlaceholderFor(latestReportMethod.value)
    }
    if (hasStoppedPlan.value) {
      return 'Ask the question again to start a fresh research plan.'
    }
    if (firstTurnRequirement.value !== '') {
      return firstTurnRequirement.value
    }
    return 'What would you like to know?'
  })

  const threadMethod = computed(() => {
    if (planStagedMethod.value !== '') return planStagedMethod.value
    return activePlan.value?.payload?.method ?? followUpReport.value?.method ?? ''
  })

  const threadWorks = computed(() => focusWorks.value)

  const inputTakenElsewhere = computed(() => dockOpen.value)

  const composerLocked = computed(() => {
    if (inputTakenElsewhere.value) {
      return true
    }
    if (streaming.value) {
      return true
    }
    switch (openJobState.value) {
      case 'planning':
      case 'harvesting':
      case 'writing':
      case 'reviewing':
        return true
      case 'awaiting_review':
        return activePlan.value !== null
      default:
        return false
    }
  })

  function onSubmit(payload: { text: string }) {
    clearStaged()
    restoreComposer('')
    composerText.value = ''
    if (streaming.value) {
      requestStop()
      return
    }
    if (latestReportJobId.value === '' && firstTurnRequirement.value !== '') {
      dockOpen.value = true
      showToast({ message: firstTurnRequirement.value })
      return
    }
    const report = latestReportJobId.value
    const question = questionText(payload.text)
    if (report === '') {
      void askResearch(payload.text)
      return
    }
    if (followUpAction.value === 'clarify') {
      void askClarification(report, question)
      return
    }
    void askResearch(question, report, followUpReport.value?.method ?? '', focusWorks.value, focusOnly.value)
  }

  const conversationSources = computed(() => {
    const out: CitationPayload[] = []
    for (const message of messages.value) {
      out.push(...message.citations)
    }
    return out
  })

  const submitting = computed(() => streaming.value || clarifying.value)

  const researchRunning = computed(
    () =>
      streaming.value &&
      (runningResearchState(researchState.value) || researchState.value === 'planning'),
  )

  const submitTone = computed(() =>
    submitting.value
      ? 'bg-stop text-stop-foreground hover:bg-stop/90'
      : 'bg-start text-start-foreground hover:bg-start/90',
  )

  const submitLabel = computed(() => {
    if (researchRunning.value) {
      return 'STOP'
    }
    if (submitting.value) {
      return 'Stop'
    }
    if (latestReportJobId.value === '') {
      return 'Ask'
    }
    if (isSimpleRetrievalReport.value) {
      return 'Retrieval'
    }
    return followUpAction.value === 'clarify' ? 'Clarify' : 'Research'
  })

  const clarifyTooltip = computed(() => {
    if (aims.value.length > 0) {
      return 'Clarify only restates the existing report; it cannot resolve contradictions or close open gaps. Switch to Research more.'
    }
    return 'Answers from the report and its cited works, in one model call. Creates no new research.'
  })

  function answerError(message: string): string {
    if (message === 'answer failed' || message === 'answer_failed') {
      return 'The answer failed before it finished. Trying again is the first thing to do.'
    }
    if (message === '') {
      return ''
    }
    return /^[A-Z].*[.]$/.test(message) ? message : `${message.replace(/[.]*$/, '')}.`
  }

  return {
    reportCount,
    compileState,
    hasStoppedPlan,
    startPlaceholder,
    firstTurnRequirement,
    startScopeLine,
    composerHint,
    threadMethod,
    threadWorks,
    inputTakenElsewhere,
    composerLocked,
    onSubmit,
    conversationSources,
    submitting,
    researchRunning,
    submitTone,
    submitLabel,
    clarifyTooltip,
    answerError,
  }
}
