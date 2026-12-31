import { computed, onMounted, onUnmounted, ref, watch, type Ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { resetFlavourHistory } from '@/lib/research-flavour'
import { navigatorTurns } from '@/lib/navigator-turns'
import { runningResearchState } from '@/lib/plan-diff'
import { useResearchFlow } from '@/composables/useResearchFlow'
import { useResearchLifecycle } from '@/composables/useResearchLifecycle'
import { useResearchActions } from '@/composables/useResearchActions'
import { useChatConversations } from '@/composables/useChatConversations'
import { useChatSubmit } from '@/composables/useChatSubmit'
import { useChatTranscriptView } from '@/composables/useChatTranscriptView'
import { useChatTranscriptState } from '@/composables/useChatTranscriptState'
import { useChatTranscriptScroll, type TranscriptControl } from '@/composables/useChatTranscriptScroll'
import { useResearchRun } from '@/composables/useResearchRun'
import { useFollowUpContinue } from '@/composables/useFollowUpContinue'
import { useResearchScope } from '@/composables/useResearchScope'
import { useChatComposer } from '@/composables/useChatComposer'
import { useChatDataLoaders } from '@/composables/useChatDataLoaders'
import { useChatPlanLifecycle } from '@/composables/useChatPlanLifecycle'
import { useChatConversationRoute } from '@/composables/useChatConversationRoute'
import { useTurnReveal } from '@/composables/useTurnReveal'
import {
  planSpent as planSpentPure,
  planStopped as planStoppedPure,
} from '@/lib/plan-lifecycle'
import { useConversation } from '@/composables/useConversation'
import { setReaderTab } from '@/composables/useReaderTab'
import { actionClass, actionPill, useChatPanelLayout, useRaiseToast } from '@/composables/useChatPanelLayout'
import { useSourcePane } from '@/composables/useSourcePane'
import { useToast } from '@/composables/useToast'

import { type ResearchTurnPayload } from '@/lib/api'



export type ChatViewProps = {
  subject?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
}

export function useChatView(props: ChatViewProps) {
  const route = useRoute()
  const router = useRouter()
  const {
    messages,
    conversationId,
    streaming,
    conversations,
    listLoading,
    listError,
    loadError,
    refreshConversations,
    loadConversation,
    stop,
    newConversation,
    archiveConversation,
    removeConversation,
  } = useConversation()
  const { location, open } = useSourcePane()

  const {
    leftWidth,
    leftCollapsed,
    rightWidth,
    rightCollapsed,
    setWidth,
    sourceOpen,
    toggleSourcePanel,
    collapseSidePanels,
    sideWidth,
  } = useChatPanelLayout()

  const panelOpen = ref(false)
  const isAdmin = computed(() => (props.permissions ?? []).includes('admin:manage'))
  const routeConversationId = computed(() =>
    typeof conversationId.value === 'string' && conversationId.value !== ''
      ? conversationId.value
      : typeof route.query.conversation_id === 'string'
        ? route.query.conversation_id
        : '',
  )

  /** True while a clarification streams; the panel disables itself meanwhile. */
  const clarifying = ref(false)
  let clarifyAbort: AbortController | null = null
  /** liveJobId is the job this page is actively following; loaded historical threads leave it empty. */
  const liveJobId = ref('')
  const planningStatusLines = ref<string[]>([])
  const planningStatusPending = ref(false)
  const submittedMethod = ref('')
  let isLoadingThread = () => false
  const {
    planFinishing,
    revealProgress,
    startPlanFinishing,
    clearPlanFinishing,
    transcriptAtTop,
    transcriptAtBottom,
    transcriptAtHead,
    reportFinishing,
    clearReportFinishing,
    startReportFinishing,
    noteReportFlowSettled,
    revealBarVisible,
    turnRevealKeys,
    suppressExistingTurnReveals,
    shouldRevealTurn,
    onRevealTick,
    onRevealProgress,
    onTranscriptUnlock,
    onRevealDone,
    onTranscriptEdge,
    transcriptRef,
  } = useTurnReveal({
    messages,
    isLoadingThread: () => isLoadingThread(),
    planSpent: (payload) => planSpent(payload),
    planStopped: (payload) => planStopped(payload),
  })

  const {
    researchJobId,
    researchStatus,
    researchState,
    researchReviewRounds,
    researchStartedAt,
    researchTotal,
    researchFinished,
    researchDoneSubs,
    researchStatusError,
    researchCurrent,
    researchFacts,
    researchQuestion,
    startedQuestions,
    flowPassages,
    jobFacts,
    jobScopes,
    researchCheckpoint,
    researchCoverage,
    openJobState,
    planKnown,
    researchJobToCancel,
    runningQuestions,
    runningPlan,
    runningRevision,
    enterRunningResearch,
    applyStatusEvent,
    applyProgressEvent,
  } = useResearchRun({
    messages,
    liveJobId,
    onReload: async () => {
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
    },
    onPlanFinishingStart: startPlanFinishing,
    onPlanFinishingClear: clearPlanFinishing,
    onReportFinishingStart: startReportFinishing,
    onReportFinishingClear: clearReportFinishing,
    onEnterRunning: (jobId) => {
      streaming.value = true
      clearReportFinishing()
      resetFlavourHistory(jobId)
    },
  })



  const { show: showToast } = useToast()

  const {
    activePlan,
    visibleMessages,
    pinnedQuestionMessage,
    pinnedQuestion,
    pinnedQuestionMethod,
    newestTurnHead,
    turnSignature,
    isActivePlan,
  } = useChatTranscriptState({
    messages,
    researchState,
    researchStatus,
    researchJobId,
    openJobState,
    streaming,
    planKnown,
    submittedMethod,
    scopeMethod: () => scopeMethod.value,
    threadMethod: () => threadMethod.value,
  })

  const {
    onTranscriptPosition,
    onFlowCollapseStart,
    onFlowPhaseSettled: settleFlowScroll,
    onFlowPlanToggle,
    restoreScrollFor,
    setLoadingThread,
    isLoadingThread: scrollIsLoadingThread,
    markScrollPending,
    markLoadScrollPendingCleared,
    markScrollRestoring,
  } = useChatTranscriptScroll({
    conversationId,
    messages,
    researchState,
    routeConversationId,
    turnSignature,
    transcriptRef: transcriptRef as unknown as Ref<TranscriptControl | null>,
  })
  isLoadingThread = scrollIsLoadingThread

  function onFlowPhaseSettled(): void {
    settleFlowScroll()
    if (researchState.value === 'done') noteReportFlowSettled()
  }

  const questionCollapsed = ref(false)


  onMounted(() => {
    void refreshConversations()
    void loadMethods()
    void startScreenSettled()
  })


  /** journalismCount is how many documents the corpus marks as journalism; -1 means unknown. */
  const journalismCount = ref(-1)

  const {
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
    clearPlanStage,
    methodBlurbs,
    threadScope,
    threadScopeKinds,
    threadNewsMode,
    stageThreadMethod,
    saveScope,
    stagePlanExclusion,
    addPlanWorkFromCard,
    stagePlanFocusOnly,
    removePlanWorkFromCard,
    openRightBrowseFor,
    addWorkFromSidebar,
    removeWorkFromSidebar,
  } = useResearchScope({
    messages,
    activePlan,
    jobScopes,
    researchJobId,
    journalismCount,
    showToast,
    addFocusWork: (title) => addFocusWork(title),
    removeFocusWork: (title) => removeFocusWork(title),
    openSidebar: () => {
      rightCollapsed.value = false
      setReaderTab('browse')
      if (activeAddTarget.value === 'continue') continueSidebarOpen.value = true
    },
  })

  const turns = computed(() => {
    const liveId = researchJobId.value
    const liveHasReport = visibleMessages.value.some(
      (message) => message.kind === 'research_report' && message.payload?.job_id === liveId,
    )
    return navigatorTurns(
      visibleMessages.value,
      liveId !== '' && !liveHasReport
        ? { jobId: liveId, question: researchQuestion.value, method: pinnedQuestionMethod.value }
        : undefined,
    )
  })

  function scrollToTurn(jobId: string, phase: 'plan' | 'report') {
    const ids =
      phase === 'report'
        ? [`phase-${jobId}-report`]
        : [`phase-${jobId}-plan`, `phase-${jobId}-reading`, `phase-${jobId}-start`]
    const control = transcriptRef.value
    for (const id of ids) {
      if (control?.scrollToAnchor(id)) return
    }
    document.getElementById(ids[0]!)?.scrollIntoView({ block: 'start', behavior: 'smooth' })
  }

  const {
    suggestions,
    startReady,
    corpusCounts,
    loadMethods,
    loadSuggestions,
    startScreenSettled,
    stopSuggestionPoll,
    openSource,
    openSourceFullscreen,
    openBrowsedDocument,
  } = useChatDataLoaders({
    researchMethods,
    scopeMethod,
    scopeKinds,
    scopeKindsOn,
    scopeNewsMode,
    journalismCount,
    setRightCollapsed: (collapsed) => {
      rightCollapsed.value = collapsed
    },
    openSourceHref: open,
  })

  onUnmounted(() => {
    stopSuggestionPoll()
  })

  const {
    stagedPulse,
    stagedText,
    composerText,
    confirmSwitchMethod,
    composerDraft,
    startPromptHeight,
    dockPromptHeight,
    restoreComposer,
    chooseExampleMethod,
    resolveExampleMethod,
    onComposerInput,
    stageExample,
    clearStaged,
  } = useChatComposer({
    researchMethods,
    scopeMethod,
    scopeWorks,
    scopeFocusOnly,
    scopeAllTime,
    scopeFrom,
    scopeTo,
    hasMessages: () => messages.value.length > 0,
  })


  const sourcesOpen = ref(false)



  const raise = useRaiseToast(showToast)

  function planSpent(payload: ResearchTurnPayload): boolean {
    return planSpentPure(messages.value, payload)
  }

  function planStopped(payload: ResearchTurnPayload): boolean {
    return planStoppedPure(messages.value, planKnown, payload)
  }


  const {
    showResearchStatus,
    researchNarrationLive,
    hideScopeStrip,
    narration,
    flowStackVisible,
    flowQuestions,
    flowRevision,
    flowSubQuestionTotal,
    flowFinished,
    narrationDetailRaw,
    narrationFlavour,
    usableFlavourLines,
  } = useResearchFlow({
    researchStatus,
    researchState,
    researchJobId,
    liveJobId,
    researchStatusError,
    researchCurrent,
    researchFinished,
    researchTotal,
    researchQuestion,
    researchFacts,
    researchReviewRounds,
    runningQuestions,
    runningPlan,
    runningRevision,
    openJobState,
    planFinishing,
    pinnedQuestionMethod,
    planningStatusLines,
    planningStatusPending,
    runningResearchState,
  })

  const {
    followUpAction,
    aims,
    focusWorks,
    focusOnly,
    continueSidebarOpen,
    editedQuestions,
    dismissedQuestions,
    editOpenQuestion,
    latestReportJobId,
    followUpReport,
    latestReportMethod,
    isSimpleRetrievalReport,
    stillOpen,
    reportGaps,
    reportCitations,
    questionText,
    addFocusWork,
    removeFocusWork,
    openContinueFromReport,
    continueTarget,
    saveAndCloseContinue,
    continueDockDisabled,
    addTarget,
    dockContext,
  } = useFollowUpContinue({
    messages,
    hidden: () => hideScopeStrip.value,
    activePlan,
    dockOpen,
    sourceOpen,
    closeSource: () => {
      rightCollapsed.value = true
    },
    raise: (message) => showToast({ message }),
  })

  watch(hideScopeStrip, (hidden) => {
    if (hidden) dockOpen.value = false
  })

  const { sidebarRelevanceQuery, addedTitles, excludedTitles } = useChatTranscriptView({
    activePlan,
    pinnedQuestion,
    followUpReport,
    composerText,
    addTarget,
    focusWorks,
    scopeDraftWorks,
    planStagedPendingAdded,
    planStagedExcluded,
  })


  watch(
    addTarget,
    (target) => {
      activeAddTarget.value = target
    },
    { immediate: true },
  )

  // The setup strip is one of the two actions the tip names, so opening it has been acted on.
  watch(dockOpen, (open) => {
    if (open) clearStaged()
  })

  const lifecycle = useResearchLifecycle({
    messages,
    conversationId,
    streaming,
    clarifying,
    dockOpen,
    liveJobId,
    clarifyAbort: () => clarifyAbort,
    stop,
    loadConversation,
    raise,
    suppressExistingTurnReveals: (keys) => suppressExistingTurnReveals(keys),
    startReportFinishing,
    startResearch: (jobId, total, checkpoint) => startResearch(jobId, total, checkpoint),
    run: {
      researchState,
      researchJobId,
      researchStatus,
      researchStatusError,
      researchCurrent,
      researchFinished,
      researchTotal,
      researchDoneSubs,
      researchFacts,
      researchReviewRounds,
      researchCheckpoint,
      researchCoverage,
      jobFacts,
      researchJobToCancel,
      applyStatusEvent,
      applyProgressEvent,
    },
  })

  const {
    confirmCancelResearch,
    requestStop,
    resumeChoiceOpen,
    resumeChoiceDescription,
    openResumeChoice,
    resolveResumeChoice,
    cancelRunningResearch,
    resumeStoppedResearch,
    openPlanDockFor,
    followResearch,
  } = lifecycle

  const { planLocked, settlePlans } = useChatPlanLifecycle({
    messages,
    researchState,
    researchStatus,
    researchJobId,
    openJobState,
    streaming,
    planKnown,
    jobFacts,
    jobScopes,
    liveJobId,
    researchCheckpoint,
    researchCoverage,
    followResearch: () => followResearch,
  })

  const {
    askClarification,
    askResearch,
    startResearch,
    submitPlanResearch,
    applyPlanChange,
    stopPostHarvest,
  } = useResearchActions({
    messages,
    conversationId,
    streaming,
    clarifying,
    planningStatusLines,
    planningStatusPending,
    submittedMethod,
    liveJobId,
    activePlan,
    researchMethods,
    scopeMethod,
    scopeKindsOn,
    scopeNewsMode,
    scopeAllTime,
    scopeFrom,
    scopeTo,
    scopeWorks,
    scopeFocusOnly,
    journalismCount,
    stagedAdded,
    stagedRemoved,
    planStagedExcluded,
    latestReportJobId,
    usableFlavourLines,
    run: {
      researchState,
      researchJobId,
      researchStatus,
      researchStatusError,
      researchFinished,
      researchTotal,
      researchDoneSubs,
      researchFacts,
      researchReviewRounds,
      researchCheckpoint,
      researchCoverage,
      researchStartedAt,
      researchQuestion,
      startedQuestions,
      enterRunningResearch,
    },
    router,
    loadConversation,
    refreshConversations,
    collapseSidePanels,
    raise,
    restoreComposer,
    clearPlanStage,
    startPlanFinishing,
    turnRevealKeys,
    suppressExistingTurnReveals: (keys) => suppressExistingTurnReveals(keys),
    openResumeChoice,
    followResearch,
    setLoadingThread,
    setClarifyAbort: (controller) => {
      clarifyAbort = controller
    },
  })

  const {
    startPlaceholder,
    firstTurnRequirement,
    startScopeLine,
    composerHint,
    threadMethod,
    threadWorks,
    composerLocked,
    onSubmit,
    conversationSources,
    submitting,
    researchRunning,
    submitTone,
    submitLabel,
    clarifyTooltip,
    answerError,
  } = useChatSubmit({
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
  })

  watch(
    () => [conversationId.value, messages.value.length] as const,
    () => {
      void settlePlans()
    },
    { immediate: true },
  )

  useChatConversationRoute({
    conversationId,
    routeConversationId: computed(() =>
      typeof route.query.conversation_id === 'string' ? route.query.conversation_id : undefined,
    ),
    streaming,
    messages,
    liveJobId,
    researchJobId,
    researchState,
    submittedMethod,
    researchReviewRounds,
    researchStartedAt,
    clearReportFinishing,
    suppressExistingTurnReveals,
    setLoadingThread,
    markScrollPending,
    markScrollRestoring,
    restoreScrollFor,
    markLoadScrollPendingCleared,
    loadConversation,
  })

  const { phaseWord, chooseConversation, startNew, toggleArchive, removeChat } = useChatConversations({
    conversationId,
    streaming,
    routeConversationId: computed(() =>
      typeof route.query.conversation_id === 'string' ? route.query.conversation_id : undefined,
    ),
    router,
    newConversation,
    archiveConversation,
    removeConversation,
    refreshConversations,
    loadSuggestions,
    raise,
  })

  return {
    actionClass,
    actionPill,
    activePlan,
    addPlanWorkFromCard,
    addTarget,
    addWorkFromSidebar,
    addedTitles,
    isAdmin,
    aims,
    answerError,
    applyPlanChange,
    cancelRunningResearch,
    chooseConversation,
    chooseExampleMethod,
    clarifyTooltip,
    clarifying,
    clearStaged,
    composerDraft,
    composerHint,
    composerLocked,
    confirmCancelResearch,
    confirmSwitchMethod,
    continueDockDisabled,
    continueSidebarOpen,
    editedQuestions,
    dismissedQuestions,
    editOpenQuestion,
    conversationId,
    conversationSources,
    conversations,
    corpusCounts,
    dockContext,
    dockOpen,
    dockPromptHeight,
    excludedTitles,
    firstTurnRequirement,
    flowFinished,
    flowPassages,
    flowQuestions,
    flowRevision,
    flowStackVisible,
    flowSubQuestionTotal,
    focusOnly,
    focusWorks,
    followUpAction,
    followUpReport,
    isActivePlan,
    isSimpleRetrievalReport,
    journalismCount,
    latestReportJobId,
    latestReportMethod,
    leftCollapsed,
    leftWidth,
    listError,
    listLoading,
    loadError,
    location,
    messages,
    methodBlurbs,
    narration,
    narrationDetailRaw,
    narrationFlavour,
    newestTurnHead,
    onComposerInput,
    onFlowCollapseStart,
    onFlowPhaseSettled,
    onFlowPlanToggle,
    onRevealDone,
    onRevealProgress,
    onRevealTick,
    onSubmit,
    onTranscriptEdge,
    onTranscriptPosition,
    onTranscriptUnlock,
    openBrowsedDocument,
    openContinueFromReport,
    continueTarget,
    openPlanDockFor,
    openRightBrowseFor,
    openSource,
    openSourceFullscreen,
    phaseWord,
    pinnedQuestion,
    pinnedQuestionMessage,
    pinnedQuestionMethod,
    planFinishing,
    planLocked,
    planSpent,
    planStagedExcluded,
    planStagedFocusOnly,
    planStagedKinds,
    planStagedMethod,
    planStagedPendingAdded,
    planStagedPendingRemoved,
    planStagedRemoved,
    planStagedSources,
    planStopped,
    questionCollapsed,
    removeChat,
    removeFocusWork,
    removePlanWorkFromCard,
    removeWorkFromSidebar,
    reportCitations,
    reportFinishing,
    reportGaps,
    researchCurrent,
    researchCheckpoint,
    researchCoverage,
    researchFacts,
    researchFinished,
    researchJobId,
    researchMethods,
    researchNarrationLive,
    researchQuestion,
    researchRunning,
    researchStartedAt,
    researchState,
    researchStatus,
    researchStatusError,
    researchTotal,
    resolveExampleMethod,
    resolveResumeChoice,
    resumeChoiceDescription,
    resumeChoiceOpen,
    resumeStoppedResearch,
    revealBarVisible,
    revealProgress,
    rightWidth,
    routeConversationId,
    runningPlan,
    runningQuestions,
    runningRevision,
    saveAndCloseContinue,
    saveScope,
    scopeAllTime,
    scopeFocusOnly,
    scopeFrom,
    scopeKinds,
    scopeKindsOn,
    scopeMethod,
    scopeNewsMode,
    scopeDraftWorks,
    scopeDraftWorkKinds,
    scopeTo,
    scopeWorkKinds,
    scopeWorks,
    setWidth,
    shouldRevealTurn,
    showResearchStatus,
    sideWidth,
    sidebarRelevanceQuery,
    sourceOpen,
    sourcesOpen,
    stageExample,
    stagePlanExclusion,
    stagePlanFocusOnly,
    stageThreadMethod,
    stagedPulse,
    stagedText,
    composerText,
    startNew,
    startPlaceholder,
    startPromptHeight,
    startReady,
    startScopeLine,
    stillOpen,
    streaming,
    submitLabel,
    submitPlanResearch,
    stopPostHarvest,
    submitTone,
    submitting,
    suggestions,
    threadMethod,
    threadNewsMode,
    threadScope,
    threadScopeKinds,
    threadWorks,
    toggleArchive,
    toggleSourcePanel,
    transcriptAtBottom,
    transcriptAtHead,
    transcriptAtTop,
    raise,
    transcriptRef,
    turns,
    scrollToTurn,
    panelOpen,
    visibleMessages,
  }
}
