import { computed, nextTick, onMounted, ref, watch, type Ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { resetFlavourHistory } from '@/lib/research-flavour'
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
import { useTurnReveal } from '@/composables/useTurnReveal'
import {
  planSpent as planSpentPure,
  planStopped as planStoppedPure,
} from '@/lib/plan-lifecycle'
import { useConversation } from '@/composables/useConversation'
import { setReaderTab } from '@/composables/useReaderTab'
import { usePanelLayout, type PanelSide } from '@/composables/usePanelLayout'
import { useSourcePane } from '@/composables/useSourcePane'
import { useToast } from '@/composables/useToast'
import { noticeFor } from '@/lib/errors'

import { type ResearchTurnPayload } from '@/lib/api'



export type ChatViewProps = {
  subject?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
  debugExportOn?: boolean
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
  } = usePanelLayout()

  const sourceOpen = computed(() => !rightCollapsed.value)
  const usageOpen = ref(false)
  const adminOpen = ref(false)
  const isAdmin = computed(() => (props.permissions ?? []).includes('admin:manage'))
  const routeConversationId = computed(() =>
    typeof conversationId.value === 'string' && conversationId.value !== ''
      ? conversationId.value
      : typeof route.query.conversation_id === 'string'
        ? route.query.conversation_id
        : '',
  )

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
    loadScrollPending,
    onTranscriptPosition,
    onFlowCollapseStart,
    onFlowPhaseSettled,
    onFlowPlanToggle,
    restoreScrollFor,
    setLoadingThread,
    isLoadingThread: scrollIsLoadingThread,
    markScrollPending,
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


  const questionCollapsed = ref(false)


  onMounted(() => {
    void refreshConversations()
    void loadMethods()
    void startScreenSettled()
    if (route.query.admin === '1' && isAdmin.value) {
      adminOpen.value = true
    }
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

  const {
    suggestions,
    startReady,
    corpusCounts,
    loadMethods,
    loadSuggestions,
    startScreenSettled,
    openSource,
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


  const {
    stagedPulse,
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



  const actionPill = 'inline-flex shrink-0 items-center whitespace-nowrap px-3 text-sm transition-colors'

  function actionClass(selected: boolean): string {
    return selected
      ? 'bg-primary text-primary-foreground hover:bg-primary/90'
      : 'text-muted-foreground hover:bg-muted hover:text-foreground'
  }

  function raise(err: unknown, fallback: string) {
    const notice = noticeFor(err, fallback)
    showToast({ message: notice.message, detail: notice.detail })
  }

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
    saveAndCloseContinue,
    continueDockDisabled,
    addTarget,
    dockContext,
  } = useFollowUpContinue({
    messages,
    hidden: () => hideScopeStrip.value,
    activePlan,
    dockOpen,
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
    followResearch: () => followResearch,
  })

  const {
    compiling,
    runExport,
    compileThread,
    askClarification,
    askResearch,
    startResearch,
    submitPlanResearch,
    applyPlanChange,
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
    compileState,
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

  watch(
    () => route.query.conversation_id,
    (id) => {
      if (typeof id === 'string' && id !== '' && id !== conversationId.value && !streaming.value) {
        liveJobId.value = ''
        researchJobId.value = ''
        researchState.value = ''
        submittedMethod.value = ''
        researchReviewRounds.value = 0
        clearReportFinishing()
        markScrollPending(true)
        setLoadingThread(true)
        markScrollRestoring(true)
        void loadConversation(id).then(async () => {
          suppressExistingTurnReveals()
          await nextTick()
          suppressExistingTurnReveals()
          setLoadingThread(false)
          if (loadScrollPending.value) {
            loadScrollPending.value = false
            restoreScrollFor(id)
          }
          requestAnimationFrame(() => {
            markScrollRestoring(false)
          })
        })
      }
    },
    { immediate: true },
  )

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
    adminOpen,
    aims,
    answerError,
    applyPlanChange,
    cancelRunningResearch,
    chooseConversation,
    chooseExampleMethod,
    clarifyTooltip,
    clarifying,
    clearStaged,
    compileState,
    compileThread,
    compiling,
    composerDraft,
    composerHint,
    composerLocked,
    confirmCancelResearch,
    confirmSwitchMethod,
    continueDockDisabled,
    continueSidebarOpen,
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
    openPlanDockFor,
    openRightBrowseFor,
    openSource,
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
    runExport,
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
    startNew,
    startPlaceholder,
    startPromptHeight,
    startReady,
    startScopeLine,
    stillOpen,
    streaming,
    submitLabel,
    submitPlanResearch,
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
    transcriptRef,
    usageOpen,
    visibleMessages,
  }
}
