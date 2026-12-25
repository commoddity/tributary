import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { runningResearchState } from '@/lib/plan-diff'
import { resetFlavourHistory } from '@/lib/research-flavour'
import { useResearchFlow } from '@/composables/useResearchFlow'
import { useResearchLifecycle } from '@/composables/useResearchLifecycle'
import { useResearchActions } from '@/composables/useResearchActions'
import { useResearchRun } from '@/composables/useResearchRun'
import { useFollowUpContinue } from '@/composables/useFollowUpContinue'
import { useResearchScope } from '@/composables/useResearchScope'
import {
  followUpPlaceholderFor,
  startPlaceholderFor,
  useChatComposer,
} from '@/composables/useChatComposer'
import { useTurnReveal } from '@/composables/useTurnReveal'
import { planStageHas } from '@/composables/usePlanStage'
import { scopeSummary } from '@/lib/scope-summary'
import {
  planEditable as planEditablePure,
  planLocked as planLockedPure,
  planSpent as planSpentPure,
  planStopped as planStoppedPure,
} from '@/lib/plan-lifecycle'
import { useConversation } from '@/composables/useConversation'
import { setReaderTab } from '@/composables/useReaderTab'
import { usePanelLayout, type PanelSide } from '@/composables/usePanelLayout'
import { useSourcePane } from '@/composables/useSourcePane'
import { useToast } from '@/composables/useToast'
import { noticeFor } from '@/lib/errors'
import { orderMethods } from '@/lib/method-label'

import { type CitationPayload, type ResearchTurnPayload, listFacets } from '@/lib/api'
import {
  getResearch,
  listMethods,
  listSuggestions,
  type SuggestionPools,
} from '@/lib/research'
import { dayOf, rangeProblem } from '@/lib/date-range'
import { sourceHref } from '@/lib/reader-url'
import { readChatScroll, saveChatScroll } from '@/lib/chat-scroll'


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
  const loadScrollPending = ref(false)
  let loadingThread = false
  let chatScrollTimer: ReturnType<typeof setTimeout> | undefined
  let scrollRestoring = false

  function onTranscriptPosition(position: { atBottom: boolean; scrollTop: number }) {
    if (conversationId.value === '' || loadingThread || scrollRestoring) return
    if (chatScrollTimer !== undefined) clearTimeout(chatScrollTimer)
    chatScrollTimer = setTimeout(() => {
      chatScrollTimer = undefined
      saveChatScroll(conversationId.value, position)
    }, 120)
  }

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
    isLoadingThread: () => loadingThread,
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

  /** onFlowCollapseStart stops stick-to-bottom from chasing layout changes while a
   * working panel collapses into its completed row, so the reader's view stays still. */
  function onFlowCollapseStart(): void {
    transcriptRef.value?.holdAutoScroll()
  }

  /** onFlowPhaseSettled scrolls the transcript only as far as needed to keep the new
   * working panel fully in view; while it already fits, the view stays where it is. */
  function onFlowPhaseSettled(): void {
    transcriptRef.value?.releaseAutoScroll()
    transcriptRef.value?.ensureFlowPanelInView()
  }

  /** onFlowPlanToggle pins the plan row at the top of the transcript while the plan
   * accordion expands or collapses, so content below moves without the view jumping. */
  function onFlowPlanToggle(expanded: boolean): void {
    transcriptRef.value?.holdAutoScroll(360)
    if (expanded) transcriptRef.value?.pinFlowTop()
  }

  watch(
    () => researchState.value,
    (state, previous) => {
      const begun =
        state === 'planning' ||
        ((state === 'harvesting' || state === 'writing' || state === 'reviewing') &&
          (previous === 'planning' || previous === 'awaiting_review'))
      if (!begun) return
      void nextTick(() => {
        transcriptRef.value?.scrollToTop()
        transcriptRef.value?.pauseAutoScroll()
        requestAnimationFrame(() => transcriptRef.value?.scrollToTop())
      })
    },
  )

  const suggestions = ref<SuggestionPools>({})

  const startReady = ref(false)

  const { show: showToast } = useToast()

  const activePlan = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.kind !== 'research_plan' || !message.payload) continue
      if (planSpent(message.payload)) continue
      if (planEditable(message.payload)) return message
    }
    return null
  })

  const questionCollapsed = ref(false)

  /** visibleMessages hides non-failure progress writeups that old threads may still store. */
  const visibleMessages = computed(() =>
    messages.value.filter(
      (message) =>
        message.kind !== 'research_progress' ||
        message.payload?.failed === true ||
        message.payload?.stopped === true,
    ),
  )

  const pinnedQuestionIndex = computed(() => {
    for (let i = 0; i < messages.value.length; i++) {
      if (messages.value[i]?.role === 'user') return i
    }
    return -1
  })

  const pinnedQuestionMessage = computed(() => {
    const index = pinnedQuestionIndex.value
    if (index < 0) return null
    return messages.value[index] ?? null
  })

  const pinnedQuestion = computed(() => pinnedQuestionMessage.value?.content.trim() ?? '')

  /** pinnedQuestionMethod is the method that answered the first question, from its report,
   * or the method of a turn still being planned or run before that report lands. */
  const pinnedQuestionMethod = computed(() => {
    for (let i = 0; i < messages.value.length; i++) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.method) {
        return message.payload.method
      }
    }
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_plan' && message.payload?.method) {
        return message.payload.method
      }
    }
    if (researchState.value !== '' && threadMethod.value !== '') {
      return threadMethod.value
    }
    if (submittedMethod.value !== '') {
      return submittedMethod.value
    }
    if (messages.value.length === 0 && scopeMethod.value !== '') {
      return scopeMethod.value
    }
    return ''
  })

  /** newestTurnHead is the first message the newest turn puts in the scroller: its question,
   * or the answer under a question promoted to the header. -1 when the turn has nothing
   * there yet. */
  const newestTurnHead = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.role !== 'user') continue
      return i === pinnedQuestionIndex.value ? i + 1 : i
    }
    return -1
  })

  /** turnSignature changes when a turn starts or lands, never while it streams. Progress
   * narration is skipped: it is appended on every poll, and revealing on each one would pull
   * a reader out of the report they are reading. */
  const turnSignature = computed(() => {
    const head = newestTurnHead.value
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.kind === 'research_progress') continue
      return `${head}:${message.id ?? ''}:${message.kind ?? ''}`
    }
    return `${head}:`
  })

  /** A turn's first line becomes the top of the transcript, so a plan or a report opens at
   * its beginning rather than at whatever happens to be the newest line. A thread opened
   * from the list or a refresh lands at the bottom instead. */
  watch(turnSignature, () => {
    if (messages.value.length === 0) return
    if (loadScrollPending.value) {
      loadScrollPending.value = false
      const id = routeConversationId.value
      const saved = readChatScroll(id)
      scrollRestoring = true
      void nextTick(() => {
        if (saved !== null) {
          transcriptRef.value?.restorePosition(saved)
        } else {
          transcriptRef.value?.scrollToBottom('auto')
        }
        requestAnimationFrame(() => {
          scrollRestoring = false
        })
      })
      return
    }
    void nextTick(() => {
      transcriptRef.value?.pinRevealHead()
      requestAnimationFrame(() => transcriptRef.value?.pinRevealHead())
    })
  })

  /** isActivePlan reports whether a plan turn is the one the dock is editing. */
  function isActivePlan(payload: ResearchTurnPayload): boolean {
    return activePlan.value?.payload?.job_id === payload.job_id
  }

  onMounted(() => {
    void refreshConversations()
    void loadMethods()
    void startScreenSettled()
    if (route.query.admin === '1' && isAdmin.value) {
      adminOpen.value = true
    }
  })

  onBeforeUnmount(() => {
    if (chatScrollTimer !== undefined) clearTimeout(chatScrollTimer)
  })

  async function startScreenSettled() {
    try {
      await Promise.all([loadSuggestions(), loadCorpusCounts()])
    } finally {
      startReady.value = true
    }
  }

  async function loadMethods() {
    try {
      researchMethods.value = orderMethods(await listMethods())
      if (scopeMethod.value === '') {
        // The server defaults a missing method to literature-review. Showing that
        // choice before the reader opens the panel is what makes the strip honest:
        // an empty select is a decision the reader never made.
        const names = researchMethods.value.map((method) => method.name)
        scopeMethod.value = names.includes('literature-review') ? 'literature-review' : (names[0] ?? '')
      }
    } catch {
      researchMethods.value = []
    }
  }

  const corpusCounts = ref<{ documents: number; books: number; articles: number } | undefined>(undefined)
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

  async function loadCorpusCounts() {
    try {
      const facets = await listFacets()
      const countOf = (kind: string) => facets.kinds.find((item) => item.kind === kind)?.count ?? 0
      corpusCounts.value = {
        documents: facets.counts.documents,
        books: countOf('book'),
        articles: countOf('article'),
      }
      scopeKinds.value = facets.kinds.filter((item) => item.kind !== 'other' && item.count > 0)
      scopeKindsOn.value = scopeKinds.value.map((item) => item.kind)
      journalismCount.value = facets.counts.journalism ?? -1
      if (journalismCount.value === 0 && scopeNewsMode.value !== 'all') {
        scopeNewsMode.value = 'all'
      }
    } catch {
      // The banner stays absent rather than showing zeros: "0 works" over a full library is
      // worse than no line at all.
      corpusCounts.value = undefined
      scopeKinds.value = []
      scopeKindsOn.value = []
      journalismCount.value = -1
    }
  }

  async function loadSuggestions() {
    suggestions.value = await listSuggestions()
  }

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

  function openSource(citation: CitationPayload) {
    const href = sourceHref(citation)
    if (href !== null) {
      // A collapsed source pane would swallow the navigation: the reader clicked
      // "Show in context" and the panel never appeared, which reads as a dead
      // control rather than as a panel they had closed earlier.
      rightCollapsed.value = false
      open(href)
    }
  }

  /** Open a document chosen from the panel's Browse or Favourites tab. */
  function openBrowsedDocument(doc: { id: number }) {
    rightCollapsed.value = false
    open(`/read/${doc.id}`)
  }

  const sourcesOpen = ref(false)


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

  /** hasStoppedPlan is whether any plan in this thread belongs to a job that gave up. */
  const hasStoppedPlan = computed(() =>
    messages.value.some(
      (message) => message.kind === 'research_plan' && message.payload !== undefined && planStopped(message.payload),
    ),
  )

  const startPlaceholder = computed(() => startPlaceholderFor(scopeMethod.value))

  /** firstTurnRequirement is the sentence that holds the first question, or empty when it can
   * run. The method's own requirement is the source: the client keeps no rule of its own. */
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

  /** startScopeLine names what the first question will read, beside the button that asks it.
   * The same function the setup strip uses, so the two cannot describe different choices. */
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
    switch (openJobState.value) {    case 'planning':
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


  /** threadMethod is the method a thread would run: the strip's stage, then the plan's. */
  const threadMethod = computed(() => {
    if (planStagedMethod.value !== '') return planStagedMethod.value
    return activePlan.value?.payload?.method ?? followUpReport.value?.method ?? ''
  })
  const threadWorks = computed(() => focusWorks.value)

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

  function planEditable(payload: ResearchTurnPayload): boolean {
    return planEditablePure(messages.value, planKnown, researchState.value, payload)
  }

  /** planLocked reports whether this plan's job is the one running now, so the
   * reader cannot edit a plan while the corpus is being read. */
  function planLocked(payload: ResearchTurnPayload): boolean {
    return planLockedPure(
      {
        messages: messages.value,
        researchState: researchState.value,
        researchStatus: researchStatus.value,
        researchJobId: researchJobId.value,
        openJobState: openJobState.value,
        streaming: streaming.value,
        planKnown,
      },
      payload,
    )
  }

  async function settlePlans() {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (!message || message.kind !== 'research_plan' || !message.payload) continue
      const jobId = message.payload.job_id
      if (!jobId) continue
      if (planSpent(message.payload) || planStopped(message.payload) || planKnown(jobId) !== '') {
        return
      }
      try {
        const job = await getResearch(jobId)
        jobFacts.value = {
          ...jobFacts.value,
          [jobId]: { state: job.state, error: job.error_message ?? '', reviewRounds: job.review_rounds ?? 0 },
        }
        if (job.scope) {
          jobScopes.value = { ...jobScopes.value, [jobId]: job.scope }
        }
        // A job that is still running has to be followed, not just recorded.
        if (runningResearchState(job.state) && !streaming.value) {
          researchJobId.value = jobId
          liveJobId.value = jobId
          streaming.value = true
          void followResearch(jobId).finally(() => {
            streaming.value = false
          })
        }
      } catch {
        // A job that cannot be read is not a reason to change what the card offers;
        // the click will still be refused with a sentence if it is over.
      }
      return
    }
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

  /** sidebarRelevanceQuery seeds the Browse tab with a query from the active context.
   * Active context wins: the active plan's question and sub-questions, else the newest
   * report's question, else the draft in the setup composer. */
  const sidebarRelevanceQuery = computed(() => {
    const payload = activePlan.value?.payload
    if (payload) {
      const parts: string[] = []
      if (payload.question?.trim()) parts.push(payload.question.trim())
      for (const sub of payload.sub_questions ?? []) {
        if (sub.text.trim()) parts.push(sub.text.trim())
      }
      for (const concept of payload.concepts ?? []) {
        if (concept.term.trim()) parts.push(concept.term.trim())
      }
      if (parts.length > 0) return clipRelevanceQuery(parts.join(' '))
    }
    const report = followUpReport.value
    if (report?.question?.trim()) return clipRelevanceQuery(report.question.trim())
    if (pinnedQuestion.value !== '') return clipRelevanceQuery(pinnedQuestion.value)
    const draft = composerText.value.trim()
    if (draft !== '') return clipRelevanceQuery(draft)
    return ''
  })

  /** clipRelevanceQuery bounds the derived query to the server's browse limit. */
  function clipRelevanceQuery(text: string): string {
    const clean = text.replace(/\s+/g, ' ').trim()
    return clean.length > 1500 ? clean.slice(0, 1500).trimEnd() : clean
  }

  function titleKey(title: string): string {
    return title.trim().toLowerCase()
  }

  function mergeUniqueTitles(titles: string[]): string[] {
    const seen = new Set<string>()
    const out: string[] = []
    for (const title of titles) {
      const key = titleKey(title)
      if (key === '' || seen.has(key)) continue
      seen.add(key)
      out.push(title)
    }
    return out
  }

  /** planFocusTitles are the active plan's held works plus staged additions.
   * Actors are names of people or organisations, not corpus works, so they do not
   * appear in the sidebar's focus-works list. */
  const planFocusTitles = computed<string[]>(() => {
    const payload = activePlan.value?.payload
    if (!payload) return []
    const held = (payload.concepts ?? [])
      .filter((concept) => (concept.kind ?? '').toLowerCase().trim() === 'work')
      .map((concept) => concept.term ?? '')
    const works = (payload.works ?? []).filter((work) => work.in_corpus).map((work) => work.title)
    return mergeUniqueTitles([...held, ...works, ...planStagedPendingAdded.value])
  })

  /** addedTitles are works already staged in the active add context. */
  const addedTitles = computed<string[]>(() => {
    if (addTarget.value === 'continue') return focusWorks.value
    if (addTarget.value === 'plan') return planFocusTitles.value
    if (addTarget.value === 'setup') return scopeDraftWorks.value
    return []
  })

  /** excludedTitles are works excluded from the active research. */
  const excludedTitles = computed<string[]>(() => {
    if (addTarget.value === 'plan') {
      const current = activePlan.value?.payload?.excluded_works ?? []
      const merged: string[] = []
      for (const title of [...current, ...planStagedExcluded.value]) {
        if (!planStageHas(merged, title)) merged.push(title)
      }
      return merged
    }
    return []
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
    setLoadingThread: (loading) => {
      loadingThread = loading
    },
    setClarifyAbort: (controller) => {
      clarifyAbort = controller
    },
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
        loadScrollPending.value = true
        loadingThread = true
        scrollRestoring = true
        void loadConversation(id).then(async () => {
          suppressExistingTurnReveals()
          await nextTick()
          suppressExistingTurnReveals()
          loadingThread = false
          if (loadScrollPending.value) {
            loadScrollPending.value = false
            const saved = readChatScroll(id)
            if (saved !== null) {
              transcriptRef.value?.restorePosition(saved)
            } else {
              transcriptRef.value?.scrollToBottom('auto')
            }
          }
          requestAnimationFrame(() => {
            scrollRestoring = false
          })
        })
      }
    },
    { immediate: true },
  )

  watch(conversationId, (id) => {
    if (id === '' || id === route.query.conversation_id) {
      return
    }
    void router.replace({ path: '/', query: { conversation_id: id } })
  })

  function phaseWord(phase: string) {
    if (phase === 'searching') {
      return 'Searching'
    }
    if (phase === 'reading') {
      return 'Reading'
    }
    if (phase === 'writing') {
      return 'Writing'
    }
    return 'Waiting'
  }

  function chooseConversation(id: string) {
    if (streaming.value) {
      return
    }
    void router.push({ path: '/', query: { conversation_id: id } })
  }

  function startNew() {
    newConversation()
    void router.replace({ path: '/', query: {} })
    // A fresh pick for the empty state: the point of a stored pool is that two new chats
    // offer different ways in, which a page-load-only fetch would defeat.
    void loadSuggestions()
  }

  async function toggleArchive(id: string, archived: boolean) {
    try {
      await archiveConversation(id, archived)
      if (archived && conversationId.value === id) {
        void router.replace({ path: '/', query: {} })
      }
      await refreshConversations()
    } catch (err) {
      raise(err, 'The conversation could not be updated.')
    }
  }

  async function removeChat(id: string) {
    try {
      await removeConversation(id)
      if (conversationId.value === id) {
        void router.replace({ path: '/', query: {} })
      }
      await refreshConversations()
    } catch (err) {
      raise(err, 'The conversation could not be deleted.')
    }
  }

  /** inputTakenElsewhere is true while an open panel above the composer owns the turn:
   * the prompt stays visible beside it but cannot be typed into until it is saved. */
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
    // The setup's method can require an input the reader has not given yet. Refusing here
    // shows the method's own sentence in the composer, where it was chosen, rather than as a
    // toast after a request the server would reject.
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

  /** researchRunning is true while a research job is active in a state the STOP
   * button covers: planning, harvesting, writing, or reviewing. */
  const researchRunning = computed(
    () =>
      streaming.value &&
      (runningResearchState(researchState.value) || researchState.value === 'planning'),
  )

  /** submitTone is the submit button's colour: Stop is destructive, every other label
   * starts work, so the two differ by hue as well as by the word on them. */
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

  /** clarifyTooltip says what the action does, or why it is unavailable right now. */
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
