import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { planningStatusText, researchDetail } from '@/lib/research-narration'
import {
  applyPlanDiff as applyDiff,
  runningResearchState,
  terminalResearchState,
} from '@/lib/plan-diff'
import { flavourKey, flavourLines, resetFlavourHistory } from '@/lib/research-flavour'
import { useResearchNarration } from '@/composables/useResearchNarration'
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
import { useConversation } from '@/composables/useConversation'
import { setReaderTab } from '@/composables/useReaderTab'
import { usePanelLayout, type PanelSide } from '@/composables/usePanelLayout'
import { useSourcePane } from '@/composables/useSourcePane'
import { useToast } from '@/composables/useToast'
import { noticeFor } from '@/lib/errors'
import { orderMethods } from '@/lib/method-label'

import {
  APIError,
  type CitationPayload,
  type ResearchTurnPayload,
  listFacets,
} from '@/lib/api'
import {
  approveResearch,
  clarifyResearch,
  compileResearch,
  createResearch,
  editResearch,
  followResearchEvents,
  getResearch,
  listMethods,
  listSuggestions,
  planningStatus,
  savePlan,
  stopResearch,
  clearResearchCheckpoint,
  type ResearchJob,
  type ResearchPlan,
  type SuggestionPools,
} from '@/lib/research'
import { downloadExport, exportURL, type ExportKind } from '@/lib/export'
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

  type PlanModificationEvent = {
    method: string
    addedSources: string[]
    removedSources?: string[]
    excludedSources?: string[]
    instruction: string
    /** subQuestions is the reader's whole list — added, removed and rewritten — in plan
     * order, so the write carries exactly what the panel shows. */
    subQuestions?: { id: string; text: string; rationale?: string }[]
    /** skeleton is the concepts and relations the reader shaped, or null when untouched. */
    skeleton?: { concepts: ResearchPlan['concepts']; relations: ResearchPlan['relations'] } | null
    /** focusOnly is the reader's scope choice when it differs from the plan's. */
    focusOnly?: boolean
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

  const exporting = ref(false)

  async function runExport(payload: ResearchTurnPayload, kind: ExportKind) {
    const key = kind === 'markdown' ? 'markdown' : kind
    const url = payload.exports?.[key] ?? exportURL(payload.job_id, kind)
    exporting.value = true
    try {
      await downloadExport(url, kind)
    } catch (err) {
      raise(err, 'The report could not be downloaded.')
    } finally {
      exporting.value = false
    }
  }

  /** compiling is true while the thread's reports are being merged into one. */
  const compiling = ref(false)

  async function compileThread() {
    const job = latestReportJobId.value
    if (job === '' || compiling.value || streaming.value) {
      return
    }
    compiling.value = true
    try {
      await compileResearch(job)
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
    } catch (err) {
      raise(err, 'The thread could not be compiled.')
    } finally {
      compiling.value = false
    }
  }

  async function askClarification(reportJobId: string, text: string) {
    const question = text.trim()
    if (question === '' || clarifying.value) {
      return
    }
    clarifying.value = true
    researchStatusError.value = ''
    const controller = new AbortController()
    clarifyAbort = controller
    const askedId = `pending-${Date.now()}`
    const answerId = `${askedId}-answer`
    messages.value.push(
      { id: askedId, role: 'user', content: question, citations: [], warning: '', error: '', phase: '', streaming: false, pending: true },
      { id: answerId, role: 'assistant', content: '', citations: [], warning: '', error: '', phase: '', streaming: true, pending: true },
    )
    let refusal: unknown = null
    // meta is sent after BeginChatTurn has written the question, so its arrival is the
    // one signal that the reader's words are stored and must not be re-sent.
    let stored = false
    try {
      await clarifyResearch(
        reportJobId,
        question,
        (ev) => {
          const answer = messages.value.find((message) => message.id === answerId)
          switch (ev.event) {
            case 'error':
              refusal = new APIError(502, ev.data.code ?? 'answer_failed', ev.data.message ?? 'answer failed')
              break
            case 'meta':
              stored = true
              break
            case 'status':
              if (answer && ev.data.phase) answer.phase = ev.data.phase
              break
            case 'token':
              if (answer) answer.content += ev.data.text ?? ''
              break
            case 'done':
              if (answer) answer.streaming = false
              break
          }
        },
        controller.signal,
      )
    } catch (err) {
      refusal = err
    }
    clarifying.value = false
    clarifyAbort = null
    if (conversationId.value) {
      loadingThread = true
      await loadConversation(conversationId.value, { force: true })
      suppressExistingTurnReveals()
      await nextTick()
      loadingThread = false
    }
    if (!stored) {
      // The server wrote neither turn, so both placeholders go and the words return to
      // the composer. They are the one thing a reader cannot recover, and a refusal that
      // also ate the question is the bug this fixes.
      messages.value = messages.value.filter((message) => message.id !== askedId && message.id !== answerId)
      restoreComposer(question)
    } else {
      // The reload replaced the thread with the server's own turns. If it failed, the
      // placeholders are still here; settle them so a spinner does not keep turning on
      // an answer that has already ended.
      for (const message of messages.value) {
        if (message.id === askedId || message.id === answerId) {
          message.streaming = false
        }
      }
    }
    if (refusal !== null && !controller.signal.aborted) {
      raise(refusal, 'The clarification could not be answered.')
    }
  }

  /** chosenMethodFor is what a create names: the caller's method, else the setup's. */
  function chosenMethodFor(firstQuestion: boolean, method: string): string {
    return method !== '' ? method : firstQuestion ? scopeMethod.value : ''
  }

  async function askResearch(text: string, followUpOf = '', requestedMethod = '', works: string[] = [], focusOnly = false) {
    const turnsBeforeAsk = turnRevealKeys()
    const question = text.trim()
    if (question === '' || streaming.value) {
      return
    }
    researchStatusError.value = ''
    streaming.value = true
    researchQuestion.value = question
    // Always sent even when empty, so the server opens a thread for the job. A
    // follow-up names its parent instead, and inherits that report's thread and
    // scope. A first question also carries the pre-question setup.
    const firstQuestion = followUpOf === ''
    const method = chosenMethodFor(firstQuestion, requestedMethod)
    submittedMethod.value = method
    // A timeline's period travels with the question. All time is a stated answer rather
    // than a missing one, which is what makes range_stated meaningful.
    const wantsRange = researchMethods.value.find((item) => item.name === method)?.needs_range === true
    const scope = firstQuestion
      ? {
          kinds: scopeKindsOn.value,
          newsMode: journalismCount.value === 0 ? 'all' : scopeNewsMode.value,
          rangeStated: wantsRange,
          publishedAfter: wantsRange && !scopeAllTime.value ? scopeFrom.value : '',
          publishedBefore: wantsRange && !scopeAllTime.value ? scopeTo.value : '',
        }
      : {}
    const chosenWorks = firstQuestion ? scopeWorks.value : works
    // Two things confine a first question's search to named works, and both are the
    // reader's answer: a method whose works ARE the question (`works_mode: filter`), and
    // the setup's include-only switch. With no works there is nothing to confine.
    const filterMethod = researchMethods.value.find((item) => item.name === method)?.works_mode === 'filter'
    const confine = firstQuestion
      ? chosenWorks.length > 0 && (filterMethod || scopeFocusOnly.value)
      : focusOnly
    researchState.value = 'planning'
    suppressExistingTurnReveals(turnsBeforeAsk)
    planningStatusLines.value = []
    planningStatusPending.value = true
    researchFacts.value = {
      phase: 'planning_draft',
      state: 'planning',
      text: 'Initializing...',
      flavour: ['Initializing...'],
      flavour_key: 'planning',
    }
    void planningStatus(question, { method, focusWorks: chosenWorks, focusOnly: confine, scope }).then((lines) => {
      if (researchState.value !== 'planning') return
      planningStatusPending.value = false
      planningStatusLines.value = lines
      if (researchFacts.value?.phase === 'planning_draft') {
        const live = usableFlavourLines(researchFacts.value.flavour)
        researchFacts.value = {
          ...researchFacts.value,
          text: planningStatusText(method),
          flavour: lines.length > 0 ? lines : live.length > 0 ? live : undefined,
          flavour_key: lines.length > 0 || live.length > 0 ? 'planning' : undefined,
        }
      }
    })
    researchReviewRounds.value = 0
    researchFinished.value = 0
    researchDoneSubs.value = new Set()
    researchTotal.value = 0
    messages.value.push({
      id: `pending-${Date.now()}`,
      role: 'user',
      content: question,
      citations: [],
      warning: '',
      error: '',
      phase: '',
      streaming: false,
      pending: true,
    })
    try {
      const pending = activePlan.value
      if (pending?.payload) {
        // The refreshed plan turn is the record of the change, so the summary the
        // endpoint returns is not rendered separately.
        const { job } = await editResearch(pending.payload.job_id, question)
        researchState.value = job.state
        researchQuestion.value = job.question || question
        if (conversationId.value) {
          await loadConversation(conversationId.value, { force: true })
        }
        return
      }
      const job = await createResearch(question, method, conversationId.value, followUpOf, chosenWorks, confine, scope)
      researchJobId.value = job.id
      liveJobId.value = job.id
      if (job.state === 'awaiting_review') {
        startPlanFinishing()
      }
      resetFlavourHistory(job.id)
      researchState.value = job.state
      researchReviewRounds.value = job.review_rounds ?? 0
      researchStartedAt.value = Date.now()
      researchFinished.value = 0
      researchDoneSubs.value = new Set()
      researchTotal.value = job.plan?.sub_questions?.length ?? 0
      startedQuestions.value = (job.plan?.sub_questions ?? []).map((line) => line.text)
      if (!conversationId.value && job.conversation_id) {
        conversationId.value = job.conversation_id
        // Put the thread in the URL, so a reload lands on this conversation
        // instead of starting a fresh one with the job stranded in another.
        void router.replace({ path: '/', query: { conversation_id: conversationId.value } })
      }
      await refreshConversations()
      await followResearch(job.id, turnsBeforeAsk)
    } catch (err) {
      raise(err, 'The research job could not be started.')
      messages.value = messages.value.filter((message) => !message.pending)
      // The composer cleared itself on submit and the server never stored the
      // question, so without this the reader's words are gone and the page looks
      // untouched.
      restoreComposer(question)
      // `planning` was set optimistically before the request. Leaving it there is
      // what made a refused question show "Working out how to answer this…" forever,
      // with the composer locked to a job that was never created.
      researchState.value = ''
      researchJobId.value = ''
      planningStatusPending.value = false
      planningStatusLines.value = []
      researchFacts.value = null
      submittedMethod.value = ''
    } finally {
      streaming.value = false
    }
  }

  async function runApproval(jobId: string, checkpoint: 'resume' | 'fresh') {
    try {
      if (checkpoint === 'fresh') {
        await clearResearchCheckpoint(jobId)
      }
      await approveResearch(jobId)
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
      await followResearch(jobId)
    } catch (err) {
      raise(err, 'The plan could not be approved.')
      // The plan is still on screen, so there is nothing to restore into the
      // composer; the error line above it is the whole recovery.
      researchState.value = 'awaiting_review'
    } finally {
      streaming.value = false
    }
  }

  async function startResearch(jobId: string, total = 0, checkpoint: 'resume' | 'fresh' = 'resume') {
    if (!jobId || streaming.value) {
      return
    }
    collapseSidePanels()
    enterRunningResearch(jobId, total)
    await runApproval(jobId, checkpoint)
  }

  async function applyFocusStage(jobId: string, focus: PlanModificationEvent) {
    const current = await getResearch(jobId).catch(() => null)
    if (current === null) return
    const staged = applyDiff(current, focus)
    if (staged === null) return
    await savePlan(jobId, current.plan_revision ?? 1, staged)
    if (conversationId.value) {
      await loadConversation(conversationId.value, { force: true })
    }
  }

  async function submitPlanResearch(jobId: string, total = 0, focus?: PlanModificationEvent) {
    if (!jobId || streaming.value) return
    collapseSidePanels()
    enterRunningResearch(jobId, total)
    if (focus) {
      try {
        await applyFocusStage(jobId, focus)
      } catch (err) {
        streaming.value = false
        researchState.value = 'awaiting_review'
        raise(err, 'The plan could not be approved.')
        return
      }
    }
    const job = await getResearch(jobId).catch(() => null)
    const stoppedWithReading =
      job !== null &&
      job.state === 'awaiting_review' &&
      ((job.evidence_count ?? 0) > 0 || (job.review_rounds ?? 0) > 0)
    if (!stoppedWithReading) {
      await runApproval(jobId, 'resume')
      return
    }
    const choice = await openResumeChoice(jobId, job)
    if (choice === null) {
      streaming.value = false
      researchState.value = 'awaiting_review'
      return
    }
    researchTotal.value = job.plan?.sub_questions?.length ?? total
    await runApproval(jobId, choice)
  }

  async function applyPlanChange(jobId: string, change: PlanModificationEvent) {
    if (!jobId || streaming.value) {
      return
    }
    researchStatusError.value = ''
    streaming.value = true
    researchStatus.value = change.method !== '' ? 'switching' : 'editing'
    // Shown in the card while the write is in flight, then cleared. A snapshot of
    // "what is being applied" is accurate for exactly that window.
    stagedAdded.value = [...change.addedSources]
    stagedRemoved.value = [...(change.removedSources ?? [])]
    planStagedExcluded.value = [...(change.excludedSources ?? [])]
    try {
      const current = await getResearch(jobId)
      // The plan's size is known before the edit lands, so the step bar shows the run's
      // real length rather than an indeterminate sweep while the change is applied.
      researchTotal.value = current.plan?.sub_questions?.length ?? researchTotal.value
      const staged = applyDiff(current, change)
      if (staged !== null) {
        // A method, a source or a rewritten line is a fact, so it is written
        // directly rather than described to the model.
        const job = await savePlan(jobId, current.plan_revision ?? 1, staged)
        researchState.value = job.state
        if (conversationId.value) {
          await loadConversation(conversationId.value, { force: true })
        }
      }
      if (change.instruction.trim() !== '') {
        // Prose, so only the model can act on it. Run after the staged facts so it
        // is applied to the plan the reader can already see, and without the method
        // when the write above carried one.
        const method = staged !== null && change.method !== '' ? '' : change.method
        const { job } = await editResearch(jobId, change.instruction, method)
        researchState.value = job.state
        if (conversationId.value) {
          await loadConversation(conversationId.value, { force: true })
        }
      }
      // Cleared once the write lands. Leaving the mirror set made the card render
      // the same work twice — once from the plan the server now holds, and once as
      // a pending addition that had already been applied.
      stagedAdded.value = []
      stagedRemoved.value = []
      clearPlanStage(jobId)
      // The edit is over once its writes return. Holding this label through the
      // approval and the harvest made "Applying your change" the status of a run
      // that had already started reading, so the standard progress takes over here.
      researchStatus.value = ''
    } catch (err) {
      raise(err, 'The plan could not be changed.')
    } finally {
      researchStatus.value = ''
      streaming.value = false
    }
  }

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
    const jobId = payload.job_id
    if (!jobId) {
      return false
    }
    return messages.value.some(
      (message) => message.kind === 'research_report' && message.payload?.job_id === jobId,
    )
  }

  function planEditable(payload: ResearchTurnPayload): boolean {
    if (planSpent(payload) || planStopped(payload)) {
      return false
    }
    // A plan from a thread written before the failure record existed has nothing
    // in it to say the job is over, so the server is asked once and its answer wins.
    const known = planKnown(payload.job_id)
    if (known !== '') {
      return known === 'awaiting_review' || known === 'planning'
    }
    if (researchState.value === '') {
      return true
    }
    return researchState.value === 'awaiting_review' || researchState.value === 'planning'
  }

  function planStopped(payload: ResearchTurnPayload): boolean {
    const jobId = payload.job_id
    if (!jobId) {
      return false
    }
    const known = planKnown(jobId)
    if (known === 'failed' || known === 'cancelled') {
      return true
    }
    return messages.value.some(
      (message) =>
        message.kind === 'research_progress' &&
        message.payload?.job_id === jobId &&
        message.payload?.failed === true,
    )
  }

  /** planLocked reports whether this plan's job is the one running now, so the
   * reader cannot edit a plan while the corpus is being read. */
  function planLocked(payload: ResearchTurnPayload): boolean {
    const jobId = payload.job_id
    if (!jobId) return false
    if (researchStatus.value !== '') return true
    if (researchJobId.value === jobId && runningResearchState(openJobState.value)) return true
    const state = planKnown(jobId)
    if (state !== '' && runningResearchState(state)) return true
    return streaming.value && runningResearchState(researchState.value) && researchJobId.value === jobId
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

  const showResearchStatus = computed(() => {
    if (researchStatus.value !== '') {
      return true
    }
    if (researchState.value === '') {
      return false
    }
    if (researchState.value === 'awaiting_review') {
      return false
    }
    return researchState.value !== 'done'
  })

  const researchNarrationLive = computed(
    () => researchStatus.value !== '' || runningResearchState(openJobState.value),
  )

  /**
   * hideScopeStrip is true while a turn is running: the setup belongs to a question
   * that has not been asked yet, and the status line is the only band worth reading.
   */
  const hideScopeStrip = researchNarrationLive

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

  /** researchFollowAbort stops the SSE reader when the reader cancels a running job. */
  let researchFollowAbort: AbortController | null = null

  const confirmCancelResearch = ref(false)

  const narration = useResearchNarration(researchNarrationLive)


  let lastNarrationStage = ''
  let lastNarrationDetail = ''
  const narrationCycle = ref(0)

  const narrationJobState = computed(() => (researchStatus.value !== '' ? researchStatus.value : researchState.value))

  /** flowStackVisible is whether the sequential top-down flow is mounted: hidden during
   * planning, awaiting review, switching, editing, and for loaded historical jobs. */
  const flowStackVisible = computed(() => {
    if (researchStatus.value === 'switching' || researchStatus.value === 'editing') return false
    if (researchStatus.value === 'awaiting_review') return false
    if (researchState.value === '' && researchStatus.value !== 'planning') return false
    if (researchJobId.value !== '' && liveJobId.value !== researchJobId.value) return false
    const state = researchState.value !== '' ? researchState.value : researchStatus.value
    if (state === 'awaiting_review') return planFinishing.value
    return (
      state === 'planning' ||
      state === 'harvesting' ||
      state === 'writing' ||
      state === 'reviewing' ||
      state === 'done' ||
      state === 'failed' ||
      state === 'cancelled'
    )
  })

  const flowQuestions = computed(() => {
    const questions = runningQuestions.value
    if (questions.length > 0) return questions
    const plan = runningPlan.value
    return plan?.sub_questions?.map((sub) => sub.text ?? '') ?? []
  })

  const flowRevision = computed(() => Math.max(runningRevision.value, researchReviewRounds.value + 1, 1))
  const flowSubQuestionTotal = computed(() => {
    const facts = researchFacts.value
    if (typeof facts?.sub_question_total === 'number' && facts.sub_question_total > 0) {
      return facts.sub_question_total
    }
    return flowQuestions.value.length
  })
  const flowFinished = computed(() => researchFinished.value)

  const narrationStage = computed(() =>
    `${narrationJobState.value}:${(researchFacts.value?.phase ?? '').trim()}:${runningRevision.value}:${(researchFacts.value?.text ?? '').trim()}`,
  )

  const narrationInput = computed(() => ({
    state: narrationJobState.value,
    finished: researchFinished.value,
    total: researchTotal.value,
    current: '',
    questions: runningQuestions.value,
    plan: runningPlan.value,
    facts: researchFacts.value,
    revision: runningRevision.value,
    cycle: narrationCycle.value,
    question: researchQuestion.value,
    method: pinnedQuestionMethod.value,
  }))

  const narrationDetailRaw = computed(() => {
    if (researchState.value === 'failed' && researchStatusError.value !== '') {
      return researchStatusError.value
    }
    if (!researchNarrationLive.value) return ''
    const summarized = researchDetail(narrationInput.value).trim()
    if (summarized !== '') return summarized
    return researchCurrent.value.trim()
  })

  const narrationFlavourLines = computed<string[]>(() => {
    if (!researchNarrationLive.value) return []
    const key = flavourKey(
      narrationJobState.value,
      (researchFacts.value?.phase ?? '').trim(),
      runningRevision.value,
    )
    const dynamicLines = usableFlavourLines(researchFacts.value?.flavour)
    if (dynamicLines.length > 0 && researchFacts.value?.flavour_key === key) {
      return dynamicLines
    }
    if (key === 'planning' && planningStatusLines.value.length > 0 && !planningStatusPending.value) {
      return uniqueFlavourLines(planningStatusLines.value)
    }
    if (key === 'planning' && planningStatusPending.value) {
      return ['Initializing...']
    }
    return uniqueFlavourLines(
      flavourLines(key, {
        plan: runningPlan.value,
        questions: runningQuestions.value,
        finished: researchFinished.value,
        question: researchQuestion.value,
        cycle: narrationCycle.value,
      }),
    )
  })

  function uniqueFlavourLines(lines: string[]): string[] {
    const seen = new Set<string>()
    const out: string[] = []
    for (const raw of lines) {
      const line = raw.trim()
      if (line === '' || seen.has(line)) continue
      seen.add(line)
      out.push(line)
    }
    return out
  }

  function usableFlavourLines(lines: string[] | undefined): string[] {
    return uniqueFlavourLines(lines ?? []).filter((line) => line !== 'Initializing...')
  }

  const narrationFlavour = computed(() => narrationFlavourLines.value.join('\n'))

  watch(
    [researchNarrationLive, narrationDetailRaw, narrationFlavour, narrationStage] as const,
    ([running, detail, flavour, stage]) => {
      if (!running) {
        lastNarrationStage = ''
        lastNarrationDetail = ''
        narration.reset()
        return
      }
      if (detail === '' && flavour === '') return
      if (stage === lastNarrationStage && detail === lastNarrationDetail) return
      lastNarrationStage = stage
      lastNarrationDetail = detail
      narration.feed({
        detail,
        flavour,
        flavours: narrationFlavourLines.value,
        stage,
        scope: narrationJobState.value,
        raw: researchCurrent.value.trim() || detail,
      })
    },
    { immediate: true },
  )

  watch(narrationFlavour, () => {
    if (!researchNarrationLive.value) return
    narration.feed({
      detail: narrationDetailRaw.value,
      flavour: narrationFlavour.value,
      flavours: narrationFlavourLines.value,
      stage: narrationStage.value,
      scope: narrationJobState.value,
      raw: researchCurrent.value.trim() || narrationDetailRaw.value,
    })
  })

  watch(
    () => (researchNarrationLive.value ? narrationJobState.value : ''),
    (runningKey, _old, onCleanup) => {
      if (runningKey === '') {
        narrationCycle.value = 0
        return
      }
      narrationCycle.value = 0
      const timer = setInterval(() => {
        narrationCycle.value += 1
      }, 5000)
      onCleanup(() => clearInterval(timer))
    },
    { immediate: true },
  )

  /** requestStop runs from the composer while streaming. A running research job asks
   * before it cancels; everything else just drops the in-flight call. */
  function requestStop() {
    if (clarifying.value) {
      clarifyAbort?.abort()
      return
    }
    const jobId = researchJobToCancel()
    if (streaming.value && jobId !== '' && (runningResearchState(researchState.value) || researchState.value === 'planning')) {
      confirmCancelResearch.value = true
      return
    }
    researchFollowAbort?.abort()
    stop()
  }

  /** resumeChoicePending resolves the edit-on-stopped dialog once the reader answers. */
  const resumeChoiceOpen = ref(false)
  let resumeChoiceResolve: ((choice: 'resume' | 'fresh' | null) => void) | null = null

  function openResumeChoice(jobId: string, job: ResearchJob): Promise<'resume' | 'fresh' | null> {
    resumeChoiceOpen.value = true
    const kept = job.evidence_count ?? 0
    resumeChoiceDescription.value =
      kept > 0
        ? `This plan has already read part of the corpus (${kept} passages kept). Keep that reading and skip finished questions, or start fresh and read everything again.`
        : 'This plan was stopped partway through. Resume from the checkpoint and skip finished questions, or start fresh.'
    return new Promise((resolve) => {
      resumeChoiceResolve = resolve
    })
  }

  const resumeChoiceDescription = ref('')

  function resolveResumeChoice(choice: 'resume' | 'fresh' | null) {
    resumeChoiceOpen.value = false
    resumeChoiceResolve?.(choice)
    resumeChoiceResolve = null
  }

  async function cancelRunningResearch() {
    confirmCancelResearch.value = false
    const jobId = researchJobToCancel()
    if (jobId === '') {
      researchFollowAbort?.abort()
      stop()
      return
    }
    researchFollowAbort?.abort()
    researchStatusError.value = ''
    try {
      // A stop rather than a cancel: the plan goes back to review so the reader can
      // change it, which is what stopping a run is usually for.
      const job = await stopResearch(jobId)
      researchJobId.value = jobId
      researchState.value = job.state
      researchFinished.value = 0
      researchDoneSubs.value = new Set()
      researchTotal.value = 0
      researchCurrent.value = ''
      researchFacts.value = null
      researchStatus.value = ''
      researchReviewRounds.value = job.review_rounds ?? 0
      jobFacts.value = {
        ...jobFacts.value,
        [jobId]: { state: job.state, error: job.error_message ?? '', reviewRounds: job.review_rounds ?? 0 },
      }
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
      if (job.state === 'awaiting_review') {
        dockOpen.value = true
      }
    } catch (err) {
      raise(err, 'The research job could not be stopped.')
    } finally {
      stop()
    }
  }

  /** resumeStoppedResearch continues a stopped job from its preserved checkpoint. */
  async function resumeStoppedResearch(jobId: string) {
    if (!jobId || streaming.value) return
    researchJobId.value = jobId
    dockOpen.value = false
    const plan = messages.value
      .slice()
      .reverse()
      .find((message) => message.kind === 'research_plan' && message.payload?.job_id === jobId)
    await startResearch(jobId, plan?.payload?.sub_questions?.length ?? 0)
  }

  /** openPlanDockFor brings the plan editor forward for a stopped job. */
  function openPlanDockFor(jobId: string) {
    const plan = messages.value
      .slice()
      .reverse()
      .find((message) => message.kind === 'research_plan' && message.payload?.job_id === jobId)
    if (!plan?.payload) return
    jobFacts.value = { ...jobFacts.value, [jobId]: { state: 'awaiting_review', error: '', reviewRounds: jobFacts.value[jobId]?.reviewRounds ?? 0 } }
    dockOpen.value = true
  }

  async function followResearch(jobId: string, preExistingTurnKeys?: Set<string>) {
    const controller = new AbortController()
    researchFollowAbort = controller
    const deadline = Date.now() + 15 * 60 * 1000
    let settled = false

    async function reload() {
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
    }

    // The planner writes the plan turn during the create request, so the thread
    // already has something to show. Waiting for the first state change would
    // leave the page empty for as long as the planner took.
    await reload()
    suppressExistingTurnReveals(preExistingTurnKeys)

    async function finish() {
      if (settled) {
        return
      }
      settled = true
      controller.abort()
      researchCurrent.value = ''
      if (researchState.value !== 'done' && researchState.value !== 'failed' && researchState.value !== 'cancelled') {
        researchFacts.value = null
      }
      if (
        researchState.value === 'done' &&
        researchJobId.value === jobId &&
        liveJobId.value === jobId
      ) {
        startReportFinishing()
      }
      await reload()
    }

    const stream = followResearchEvents(
      jobId,
      (ev) => {
        if (applyStatusEvent(ev)) return
        if (applyProgressEvent(ev)) return
        if (ev.event === 'done') {
          void finish()
        }
      },
      controller.signal,
    )

    try {
      while (!settled && Date.now() < deadline) {
        await new Promise((resolve) => setTimeout(resolve, 4000))
        if (settled) {
          break
        }
        let job
        try {
          job = await getResearch(jobId)
        } catch {
          continue
        }
        researchState.value = job.state
        if (typeof job.review_rounds === 'number') {
          researchReviewRounds.value = job.review_rounds
          jobFacts.value = {
            ...jobFacts.value,
            [jobId]: {
              state: job.state,
              error: job.error_message ?? '',
              reviewRounds: job.review_rounds,
            },
          }
        }
        if (job.error_message || job.error) {
          researchStatusError.value = job.error_message ?? job.error ?? ''
        }
        if (terminalResearchState(job.state)) {
          await finish()
        }
      }
      if (!settled) {
        await finish()
      }
    } finally {
      controller.abort()
      if (researchFollowAbort === controller) {
        researchFollowAbort = null
      }
      // The stream resolves on abort; awaiting it here keeps a test from seeing a
      // pending reader after the follower returns.
      await stream
    }
  }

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
