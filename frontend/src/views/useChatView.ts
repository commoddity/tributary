import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { continueReportConfig } from '@/lib/continue-modal-config'
import { aimKind } from '@/lib/follow-up-aims'
import type {
  ResearchPlanShape,
  ResearchProgressFacts,
} from '@/lib/research-narration'
import { planningStatusText, researchDetail } from '@/lib/research-narration'
import { flavourKey, flavourLines, resetFlavourHistory } from '@/lib/research-flavour'
import { useResearchNarration } from '@/composables/useResearchNarration'
import { useTurnReveal } from '@/composables/useTurnReveal'
import { planStageHas, planTitleKey, usePlanStage } from '@/composables/usePlanStage'
import { newsModeOf, scopeSummary, type NewsMode } from '@/lib/scope-summary'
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
  type ResearchMethod,
  type ResearchPlan,
  type SuggestionPools,
} from '@/lib/research'
import { downloadExport, exportURL, type ExportKind } from '@/lib/export'
import { PLAN_MAX_SOURCES } from '@/lib/research'
import { dayOf, rangeProblem } from '@/lib/date-range'
import { periodFor, spanOf } from '@/lib/period-years'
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

  const followUpAction = ref<'clarify' | 'further'>('further')

  /** True while a clarification streams; the panel disables itself meanwhile. */
  const clarifying = ref(false)
  let clarifyAbort: AbortController | null = null
  const researchJobId = ref('')
  /** A transient line for work that has no job state to report: an edit in flight. */
  const researchStatus = ref('')
  const researchState = ref('')
  const researchReviewRounds = ref(0)
  /** liveJobId is the job this page is actively following; loaded historical threads leave it empty. */
  const liveJobId = ref('')
  const researchStartedAt = ref(0)
  const researchTotal = ref(0)
  const researchFinished = ref(0)
  /** Sub-questions with a genuine finish event (kept/dropped or failed), so concurrent
   * sub-questions only collapse once they really finish rather than when their index shows up. */
  const researchDoneSubs = ref<Set<string>>(new Set())
  const researchStatusError = ref('')
  /** The sub-question the job is on now, when the stream named one. */
  const researchCurrent = ref('')
  /** Latest structured facts from the progress stream: phase, query, counts, works. */
  const researchFacts = ref<ResearchProgressFacts | null>(null)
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

  /** The question last asked in this thread. */
  const researchQuestion = ref('')
  /** The plan lines from the create response, held until the plan turn arrives in the
   * thread. A reader watching the first minutes of a job has a bar and a count, and the
   * questions behind them are the ones this holds. */
  const startedQuestions = ref<string[]>([])
  /** The methods the server will accept, for the plan card's picker. */
  const researchMethods = ref<ResearchMethod[]>([])
  /** The pre-question setup, staged in the browser: nothing server-side exists until a job does. */
  const scopeMethod = ref('')
  const scopeKinds = ref<{ kind: string; count: number }[]>([])
  const scopeKindsOn = ref<string[]>([])
  const scopeNewsMode = ref<NewsMode>('all')
  const scopeWorks = ref<string[]>([])
  /** scopeFocusOnly is whether the chosen works are the whole shelf rather than an
   * addition to it. It is the reader's answer, and the harvest must keep it. */
  const scopeFocusOnly = ref(false)
  /** scopeAllTime is the timeline's default: the reader has not narrowed the period. */
  const scopeAllTime = ref(true)
  const scopeFrom = ref('')
  const scopeTo = ref('')
  /** scopeWorkKinds is each chosen work's media type, so the panel can warn before a
   * deselected pill takes a work away. */
  const scopeWorkKinds = ref<Record<string, string>>({})
  /** dockOpen is whether whichever context strip is mounted has its panel open, which
   * disables the composer beside it: one surface takes input at a time. */
  const dockOpen = ref(false)
  /** planStagedMethod is the method the strip picked for a plan awaiting review. */
  const planStagedMethod = ref('')
  /** scopeDraftWorks is the setup panel's live works draft: the panel and the right
   * sidebar both edit it, and Save commits it to scopeWorks. */
  const scopeDraftWorks = ref<string[]>([])
  /** scopeDraftWorkKinds is each staged work's media type, shared with the sidebar. */
  const scopeDraftWorkKinds = ref<Record<string, string>>({})
  const suggestions = ref<SuggestionPools>({})

  const startReady = ref(false)

  const { show: showToast } = useToast()

  const jobFacts = ref<Record<string, { state: string; error: string; reviewRounds?: number }>>({})
  /** jobScopes is what a job fetched by id may read, for a thread with no plan turn in it. */
  const jobScopes = ref<Record<string, ResearchTurnPayload['scope']>>({})
  const stagedAdded = ref<string[]>([])
  const stagedRemoved = ref<string[]>([])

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

  /** methodBlurbs is each method's own sentence, so the examples' subheader states what the
   * server's method document says rather than a copy the client would have to keep in step. */
  const methodBlurbs = computed<Record<string, string>>(() => {
    const out: Record<string, string> = {}
    for (const method of researchMethods.value) {
      const sentence = (method.description ?? '').trim() || (method.when_to_use ?? '').trim()
      if (sentence !== '') out[method.name] = sentence
    }
    return out
  })

  /** stagedPulse marks the Start button as the next step after an example was chosen. */
  const stagedPulse = ref(false)

  /** stagedText is the exact text a clicked example put in the composer; an edit makes it dirty. */
  const stagedText = ref<string | null>(null)

  /** composerText mirrors the empty-state textarea so a method switch can detect a typed draft. */
  const composerText = ref('')

  /** switchMethodPending holds the method the reader chose while a dirty-draft prompt is open. */
  const switchMethodPending = ref<string | null>(null)
  const confirmSwitchMethod = computed(() => switchMethodPending.value !== null)

  /** methodOffersWorks is whether a method's setup draws a works control at all. */
  function methodOffersWorks(name: string): boolean {
    return (researchMethods.value.find((item) => item.name === name)?.works_mode ?? '') !== ''
  }

  /** methodNeedsRange is whether a method declares a stated range, which is the one case a
   * period can travel with the question. */
  function methodNeedsRange(name: string): boolean {
    return researchMethods.value.find((item) => item.name === name)?.needs_range === true
  }

  function applyScopeMethod(method: string) {
    scopeMethod.value = method
    if (!methodOffersWorks(method)) {
      scopeWorks.value = []
      scopeFocusOnly.value = false
    }
    adoptStatedPeriod(method, '')
    clearComposerForMethodSwitch()
  }

  function clearComposerForMethodSwitch() {
    restoreComposer('')
    stagedText.value = null
    stagedPulse.value = false
  }

  /** chooseExampleMethod syncs the setup's method when an example segment is clicked. */
  function chooseExampleMethod(method: string) {
    if (method === '' || method === scopeMethod.value) return
    if (messages.value.length > 0) return
    const typed = composerText.value.trim()
    const modified = typed !== '' && stagedText.value !== typed
    if (modified) {
      switchMethodPending.value = method
      return
    }
    applyScopeMethod(method)
  }

  function resolveExampleMethod(confirm: boolean) {
    const method = switchMethodPending.value
    switchMethodPending.value = null
    if (!confirm || method === null) return
    applyScopeMethod(method)
  }

  function onComposerInput(event: Event) {
    const target = event.target as HTMLTextAreaElement | null
    if (target) composerText.value = target.value
  }

  /** stageExample fills the question box from a chosen example instead of asking it: the
   * method and its works come along, and Start stays the reader's to press. A segment on its
   * own changes nothing, because no question is chosen yet. */
  function stageExample(question: string, method: string, works: string[] = []) {
    const text = question.trim()
    if (text === '') return
    if (method !== '') {
      scopeMethod.value = method
      if (methodOffersWorks(method)) {
        scopeWorks.value = [...works]
      } else {
        scopeWorks.value = []
        scopeFocusOnly.value = false
      }
      adoptStatedPeriod(method, text)
    }
    restoreComposer(text)
    stagedText.value = text
    stagedPulse.value = true
  }

  /** adoptStatedPeriod turns a timeline question's period into the picker's bounds, so the
   * control cannot say All time while the question names one. Every other method clears it,
   * since a bound its control cannot show travels unseen. */
  function adoptStatedPeriod(method: string, text: string) {
    if (!methodNeedsRange(method)) {
      resetPeriod()
      return
    }
    const span = spanOf(text)
    if (span === null) {
      resetPeriod()
      return
    }
    const bounds = periodFor(span)
    scopeAllTime.value = false
    scopeFrom.value = bounds.after
    scopeTo.value = bounds.before
  }

  /** resetPeriod puts the period back to the only thing a method without a date control can
   * mean: every year the library holds. */
  function resetPeriod() {
    scopeAllTime.value = true
    scopeFrom.value = ''
    scopeTo.value = ''
  }

  /** clearStaged ends the pulse, which is stale the moment the reader acts on it. */
  function clearStaged() {
    stagedPulse.value = false
  }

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

  function enterRunningResearch(jobId: string, total = 0) {
    researchStatusError.value = ''
    streaming.value = true
    clearReportFinishing()
    const known = jobFacts.value[jobId]?.state ?? ''
    const hasPlan = messages.value.some(
      (message) => message.kind === 'research_plan' && message.payload?.job_id === jobId,
    )
    researchState.value = known === 'planning' || !hasPlan ? 'planning' : 'harvesting'
    researchJobId.value = jobId
    liveJobId.value = jobId
    resetFlavourHistory(jobId)
    researchReviewRounds.value = jobFacts.value[jobId]?.reviewRounds ?? 0
    researchStartedAt.value = Date.now()
    researchFinished.value = 0
    researchDoneSubs.value = new Set()
    researchTotal.value = total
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

  function applyDiff(job: ResearchJob, change: PlanModificationEvent): ResearchPlan | null {
    const focusOnly =
      change.focusOnly !== undefined ? change.focusOnly : (job.plan.focus_only ?? false)
    const served = job.plan.sub_questions ?? []
    const plan: ResearchPlan = {
      version: job.plan.version,
      method: change.method !== '' ? change.method : job.plan.method,
      focus_only: focusOnly,
      excluded_works: [...(change.excludedSources ?? job.plan.excluded_works ?? [])],
      glossary: [...(job.plan.glossary ?? [])],
      sub_questions: (change.subQuestions ?? served).map((line) => {
        const known = served.find((item) => item.id === line.id)
        return known ? { ...known, text: line.text, rationale: line.rationale ?? known.rationale } : { ...line }
      }),
      // A shaped skeleton is the whole set, so the work controls below edit it
      // rather than the plan the reader was looking at before they shaped it.
      concepts: [...(change.skeleton?.concepts ?? job.plan.concepts ?? [])],
      relations: [...(change.skeleton?.relations ?? job.plan.relations ?? [])],
    }
    const removed = new Set((change.removedSources ?? []).map((title) => title.trim().toLowerCase()))
    const gone = new Set(
      plan.concepts
        .filter((concept) => removed.has((concept.term ?? '').trim().toLowerCase()))
        .map((concept) => concept.id),
    )
    if (gone.size > 0) {
      plan.concepts = plan.concepts.filter((concept) => !gone.has(concept.id))
      plan.relations = plan.relations.filter(
        (relation) => !gone.has(relation.from) && !gone.has(relation.to),
      )
    }
    for (const title of change.addedSources) {
      const term = title.trim()
      if (term === '') continue
      const exists = plan.concepts.some(
        (concept) => (concept.term ?? '').trim().toLowerCase() === term.toLowerCase(),
      )
      if (exists) continue
      plan.concepts.push({
        id: sourceConceptID(term, plan.concepts),
        term,
        kind: 'work',
        // A work needs no gloss: the diagram draws ideas, and a source is not drawn.
        sense: 'A work the reader added to this plan.',
        added_by_reader: true,
      } as ResearchPlan['concepts'][number])
    }
    const questionsChanged =
      plan.sub_questions.length !== served.length ||
      plan.sub_questions.some((line, at) => line.id !== served[at]?.id || line.text !== served[at]?.text)
    const focusChanged =
      change.focusOnly !== undefined && change.focusOnly !== (job.plan.focus_only ?? false)
    const changed =
      change.method !== '' ||
      gone.size > 0 ||
      change.addedSources.length > 0 ||
      questionsChanged ||
      change.skeleton != null ||
      focusChanged
    return changed ? plan : null
  }

  /** sourceConceptID makes an id the plan validator accepts and cannot collide with. */
  function sourceConceptID(term: string, existing: { id: string }[]): string {
    const base = `work_${term.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '')}`
    const taken = new Set(existing.map((concept) => concept.id))
    if (!taken.has(base)) return base
    let n = 2
    while (taken.has(`${base}_${n}`)) n += 1
    return `${base}_${n}`
  }

  /** saveScope adopts what the reader saved in the panel. */
  function saveScope(choice: {
    method: string
    selectedKinds: string[]
    newsMode: NewsMode
    works: string[]
    workKinds: Record<string, string>
    focusOnly: boolean
    allTime?: boolean
    publishedAfter?: string
    publishedBefore?: string
  }) {
    scopeMethod.value = choice.method
    scopeKindsOn.value = choice.selectedKinds
    scopeNewsMode.value = journalismCount.value === 0 ? 'all' : choice.newsMode
    scopeWorks.value = choice.works
    scopeFocusOnly.value = choice.focusOnly
    // A method that declares no range never sends these, so an absent answer is All time.
    scopeAllTime.value = choice.allTime ?? true
    scopeFrom.value = choice.publishedAfter ?? ''
    scopeTo.value = choice.publishedBefore ?? ''
    // Only the works still chosen need a media type: a dropped work's kind would
    // warn about a work the question does not name.
    const kept: Record<string, string> = {}
    for (const title of choice.works) {
      const kind = choice.workKinds[title]
      if (kind !== undefined) kept[title] = kind
    }
    scopeWorkKinds.value = kept
    scopeDraftWorks.value = [...choice.works]
    scopeDraftWorkKinds.value = { ...kept }
  }

  /** threadScope is what the running job may read, from its newest plan turn or a fetched job. */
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

  /** threadMethod is the method a thread would run: the strip's stage, then the plan's. */
  const threadMethod = computed(() => {
    if (planStagedMethod.value !== '') return planStagedMethod.value
    return activePlan.value?.payload?.method ?? followUpReport.value?.method ?? ''
  })
  const threadScopeKinds = computed(() => threadScope.value?.kinds ?? [])
  const threadNewsMode = computed(() => newsModeOf(threadScope.value ?? {}))
  const threadWorks = computed(() => focusWorks.value)

  /** stageThreadMethod is the one place a thread's method is chosen, for both panels. */
  function stageThreadMethod(name: string) {
    planStagedMethod.value = activePlan.value !== null && name !== (activePlan.value.payload?.method ?? '') ? name : ''
  }

  const composerDraft = ref<{ text: string; seq: number }>({ text: '', seq: 0 })

  // The resting height, and it is a view ref rather than CSS so a drag survives the start
  // screen re-rendering around the composer.
  const startPromptHeight = ref(131)

  const dockPromptHeight = ref(64)

  function restoreComposer(text: string) {
    composerText.value = text
    composerDraft.value = { text, seq: composerDraft.value.seq + 1 }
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

  const openJobState = computed(() => {
    if (researchState.value !== '') {
      return researchState.value
    }
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind !== 'research_plan' || !message.payload) continue
      return planKnown(message.payload.job_id)
    }
    return ''
  })

  /** startPlaceholder is the empty-state composer's prompt for the chosen method. */
  const START_PLACEHOLDERS: Record<string, string> = {
    'literature-review':
      'Describe the research plan you would like to begin: what do you want to learn, research, analyze, retrieve or deconstruct...',
    'simple-retrieval': 'What question do you want answered from the corpus?',
    'compare-sources': 'What claim or question do you want to compare across sources?',
    'build-a-timeline': 'How did a concept, idea or practice change over time?',
  }

  const startPlaceholder = computed(
    () => START_PLACEHOLDERS[scopeMethod.value] ?? START_PLACEHOLDERS['literature-review']!,
  )

  /** FOLLOW_UP_PLACEHOLDERS describes what a follow-up turn does under each report's method. */
  const FOLLOW_UP_PLACEHOLDERS: Record<string, string> = {
    'literature-review': 'Ask a follow-up in this thread — it will plan a new research turn.',
    'simple-retrieval':
      'Ask a follow-up — it answers directly from the corpus without a plan.',
    'compare-sources':
      'Ask a follow-up — it will plan a new research turn comparing the sources.',
    'build-a-timeline':
      'Ask a follow-up — it will plan a new research turn ordered by period.',
  }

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
      return FOLLOW_UP_PLACEHOLDERS[latestReportMethod.value] ?? FOLLOW_UP_PLACEHOLDERS['literature-review']!
    }
    if (hasStoppedPlan.value) {
      return 'Ask the question again to start a fresh research plan.'
    }
    if (firstTurnRequirement.value !== '') {
      return firstTurnRequirement.value
    }
    return 'What would you like to know?'
  })

  const latestReportJobId = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.job_id) {
        return message.payload.job_id
      }
    }
    return ''
  })

  /** followUpReport is the newest report turn, which the panel aims the follow-up at. */
  const followUpReport = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.job_id) {
        return message.payload
      }
    }
    return undefined
  })

  /** latestReportMethod is the method that produced the newest report, so a
   * simple-retrieval thread hides the clarify vs research choice instead of offering it. */
  const latestReportMethod = computed(() => followUpReport.value?.method ?? '')
  const isSimpleRetrievalReport = computed(() => latestReportMethod.value === 'simple-retrieval')

  /** stillOpen are the gaps the report itself named, offered as one-tap aims. */
  const stillOpen = computed(() => followUpReport.value?.open_questions ?? [])

  /** reportGaps are the newest report's disagreements, offered in Continue report. */
  const reportGaps = computed(() => followUpReport.value?.contradictions ?? [])

  /** reportCitations are the newest report's citations, so claim chips resolve. */
  const reportCitations = computed<CitationPayload[]>(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.job_id) {
        return message.citations
      }
    }
    return []
  })

  /** aims are the still-open questions the reader added, which travel in the question. */
  const aims = ref<string[]>([])

  function aimsBlock(): string {
    const disagreements = aims.value.filter((aim) => aimKind(aim) === 'disagreement')
    const questions = aims.value.filter((aim) => aimKind(aim) === 'open_question')
    const blocks: string[] = []
    if (disagreements.length > 0) {
      blocks.push(`Resolve these disagreements from the earlier report:\n${disagreements.map((aim) => `- ${aim}`).join('\n')}`)
    }
    if (questions.length > 0) {
      blocks.push(`Please address these open questions:\n${questions.map((aim) => `- ${aim}`).join('\n')}`)
    }
    return blocks.join('\n\n')
  }

  function questionText(typed: string): string {
    const base = typed.trim()
    if (aims.value.length === 0) {
      return base
    }
    const framed = aimsBlock()
    return base === '' ? framed : `${base}\n\n${framed}`
  }

  /** focusWorks are works the reader added to this follow-up, by title. */
  const focusWorks = ref<string[]>([])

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

  /** activeAddTarget names which context the right sidebar's + button stages a work into. */
  const activeAddTarget = ref<'setup' | 'plan' | 'continue' | ''>('')

  /** continueSidebarOpen is true once Search for more focus works has opened the right
   * panel, so the dock's blur and overlay stay off the reader's way while they pick works. */
  const continueSidebarOpen = ref(false)

  /** openContinueFromReport switches to Research more and opens Continue report. */
  function openContinueFromReport() {
    followUpAction.value = 'further'
    continueSidebarOpen.value = false
    dockOpen.value = true
  }

  /** openRightBrowseFor opens the right sidebar on the Search/Browse tab for a context. */
  function openRightBrowseFor(target: 'setup' | 'plan' | 'continue') {
    activeAddTarget.value = target
    if (target === 'setup') {
      scopeDraftWorks.value = [...scopeWorks.value]
      scopeDraftWorkKinds.value = { ...scopeWorkKinds.value }
    }
    rightCollapsed.value = false
    setReaderTab('browse')
    if (target === 'continue') {
      continueSidebarOpen.value = true
    }
  }

  /** saveAndCloseContinue closes the continue panel and unblurs the page behind it. */
  function saveAndCloseContinue() {
    dockOpen.value = false
    continueSidebarOpen.value = false
  }

  /** addWorkFromSidebar stages a work title, with its media kind, into the active context. */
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

  /** removeWorkFromSidebar removes a focus work from the active context. */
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

  /** currentPlanSourceCount is the source concepts the active plan will hold once staging lands. */
  function currentPlanSourceCount(): number {
    const payload = activePlan.value?.payload
    if (!payload) return 0
    const removed = new Set(planStagedPendingRemoved.value.map((title) => planTitleKey(title)))
    const present = new Set<string>()
    let count = 0
    for (const concept of payload.concepts ?? []) {
      const kind = (concept.kind ?? '').toLowerCase().trim()
      if (kind !== 'work' && kind !== 'actor') continue
      const key = planTitleKey(concept.term ?? '')
      if (key === '') continue
      present.add(key)
      if (!removed.has(key)) count += 1
    }
    for (const title of planStagedPendingAdded.value) {
      const key = planTitleKey(title)
      if (key === '' || present.has(key)) continue
      present.add(key)
      count += 1
    }
    return count
  }

  /** stagePlanAddition adds a title, with its media kind, to the plan modification staged additions. */
  function stagePlanAddition(title: string, kind?: string) {
    const trimmed = title.trim()
    if (trimmed === '') return
    const alreadyStaged = planStageHas(planStagedSources.value, trimmed) || planStageHas(stagedAdded.value, trimmed)
    if (!alreadyStaged && currentPlanSourceCount() >= PLAN_MAX_SOURCES) {
      showToast({
        message: `This plan already holds the most sources it can (${PLAN_MAX_SOURCES}).`,
        detail: 'Remove a focus work before adding another.',
      })
      return
    }
    if (planStageHas(planStagedExcluded.value, trimmed)) {
      planStagedExcluded.value = planStagedExcluded.value.filter((t) => planTitleKey(t) !== planTitleKey(trimmed))
    }
    if (!planStageHas(planStagedSources.value, trimmed)) {
      planStagedSources.value = [...planStagedSources.value, trimmed]
    }
    if (kind && kind.trim() !== '') {
      planStagedKinds.value = { ...planStagedKinds.value, [planTitleKey(trimmed)]: kind.trim().toLowerCase() }
    }
    persistPlanStage(activePlan.value?.payload?.job_id ?? '')
  }

  /** stagePlanExclusion toggles a work's exclusion for the active plan. */
  function stagePlanExclusion(title: string) {
    const trimmed = title.trim()
    if (trimmed === '') return
    if (planStageHas(planStagedExcluded.value, trimmed)) {
      planStagedExcluded.value = planStagedExcluded.value.filter((t) => planTitleKey(t) !== planTitleKey(trimmed))
      persistPlanStage(activePlan.value?.payload?.job_id ?? '')
      return
    }
    planStagedSources.value = planStagedSources.value.filter((t) => planTitleKey(t) !== planTitleKey(trimmed))
    const kinds = { ...planStagedKinds.value }
    delete kinds[planTitleKey(trimmed)]
    planStagedKinds.value = kinds
    planStagedExcluded.value = [...planStagedExcluded.value, trimmed]
    persistPlanStage(activePlan.value?.payload?.job_id ?? '')
  }

  function addPlanWorkFromCard(_jobId: string, title: string) {
    stagePlanAddition(title)
    dockOpen.value = false
  }

  function stagePlanFocusOnly(value: boolean) {
    planStagedFocusOnly.value = value
    persistPlanStage(activePlan.value?.payload?.job_id ?? '')
  }

  /** removePlanWorkFromCard un-stages a just-added work or stages removal of a held work. */
  function removePlanWorkFromCard(title: string) {
    const key = planTitleKey(title)
    const addedIdx = planStagedSources.value.findIndex((t) => planTitleKey(t) === key)
    if (addedIdx !== -1) {
      planStagedSources.value = planStagedSources.value.filter((_, i) => i !== addedIdx)
      const kinds = { ...planStagedKinds.value }
      delete kinds[key]
      planStagedKinds.value = kinds
      persistPlanStage(activePlan.value?.payload?.job_id ?? '')
      return
    }
    if (!planStageHas(planStagedRemoved.value, title)) {
      planStagedRemoved.value = [...planStagedRemoved.value, title]
    }
    persistPlanStage(activePlan.value?.payload?.job_id ?? '')
    dockOpen.value = true
  }

  /**
   * focusOnly is the panel's scope switch: on, only the listed works are searched; off,
   * they are read as well as the corpus.
   */
  const focusOnly = ref(false)

  watch(
    followUpReport,
    () => {
      aims.value = []
      focusWorks.value = []
      focusOnly.value = false
      followUpAction.value = 'further'
    },
    { immediate: true },
  )

  function addFocusWork(title: string) {
    const trimmed = title.trim()
    if (trimmed === '' || focusWorks.value.includes(trimmed)) {
      return
    }
    focusWorks.value = [...focusWorks.value, trimmed]
    followUpAction.value = 'further'
  }

  function removeFocusWork(title: string) {
    focusWorks.value = focusWorks.value.filter((work) => work !== title)
  }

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

  function planKnown(jobId: string): string {
    return jobFacts.value[jobId]?.state ?? ''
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

  function runningResearchState(state: string): boolean {
    return (
      state === 'planning' ||
      state === 'harvesting' ||
      state === 'writing' ||
      state === 'reviewing'
    )
  }
  /** terminalResearchState is a state the follower can stop on. */
  function terminalResearchState(state: string): boolean {
    return state === 'awaiting_review' || state === 'done' || state === 'failed' || state === 'cancelled'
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

  /** dockContext names the one strip the thread's dock shows.
   * `running` is not a context: no strip shows while a turn runs. `plan` wins over `continue`. */
  const dockContext = computed<'none' | 'setup' | 'plan' | 'continue'>(() => {
    if (hideScopeStrip.value) return 'none'
    if (activePlan.value !== null) return 'plan'
    if (latestReportJobId.value !== '') {
      if (!isSimpleRetrievalReport.value) return 'continue'
      return stillOpen.value.length > 0 || reportGaps.value.length > 0 ? 'continue' : 'none'
    }
    return 'setup'
  })

  watch(hideScopeStrip, (hidden) => {
    if (hidden) dockOpen.value = false
  })

  /** continueDockDisabled locks the Continue report strip in Clarify mode. */
  const continueDockDisabled = computed(
    () => dockContext.value === 'continue' && followUpAction.value === 'clarify',
  )

  /** savedContinueOpen remembers whether the continue panel was open before Clarify hid it. */
  const savedContinueOpen = ref(false)

  watch(continueDockDisabled, (disabled) => {
    if (disabled) {
      savedContinueOpen.value = dockOpen.value
      if (dockOpen.value) dockOpen.value = false
      return
    }
    if (savedContinueOpen.value) {
      dockOpen.value = true
      savedContinueOpen.value = false
    }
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

  /** addTarget derives which context the right sidebar's + button stages into. */
  const addTarget = computed<'setup' | 'plan' | 'continue' | ''>(() => {
    if (
      dockContext.value === 'continue'
      && followUpAction.value === 'further'
      && continueReportConfig(latestReportMethod.value).showFocusWorks
    ) {
      return 'continue'
    }
    if (dockContext.value === 'plan') return 'plan'
    if (dockContext.value === 'setup') return 'setup'
    return ''
  })

  watch(
    addTarget,
    (target) => {
      activeAddTarget.value = target
    },
    { immediate: true },
  )

  watch(dockOpen, (open) => {
    if (!open) continueSidebarOpen.value = false
  })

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

  // The setup strip is one of the two actions the tip names, so opening it has been acted on.
  watch(dockOpen, (open) => {
    if (open) clearStaged()
  })

  /** researchFollowAbort stops the SSE reader when the reader cancels a running job. */
  let researchFollowAbort: AbortController | null = null

  const confirmCancelResearch = ref(false)

  function researchJobToCancel(): string {
    if (researchJobId.value !== '') {
      return researchJobId.value
    }
    return activePlan.value?.payload?.job_id ?? ''
  }

  /** runningQuestions are the plan's lines for the job on screen, so a node can say which
   * question it stands for. The create response carries them before the plan turn lands. */
  const runningQuestions = computed<string[]>(() => {
    const jobId = researchJobId.value
    if (jobId === '') {
      return []
    }
    for (const message of messages.value) {
      if (message.kind === 'research_plan' && message.payload?.job_id === jobId) {
        return (message.payload.sub_questions ?? []).map((line) => line.text)
      }
    }
    return startedQuestions.value
  })

  /** runningPlan is the plan payload for the job on screen, mined for concepts and relations. */
  const runningPlan = computed<ResearchPlanShape | null>(() => {
    const jobId = researchJobId.value
    if (jobId === '') {
      return null
    }
    for (const message of messages.value) {
      if (message.kind === 'research_plan' && message.payload?.job_id === jobId) {
        return message.payload as ResearchPlanShape
      }
    }
    return null
  })

  /** runningRevision is which write of the report to name. Counting turns cannot work: a
   * revision replaces its turn, so the thread always holds exactly one. */
  const runningRevision = computed(() => {
    const jobId = researchJobId.value
    if (jobId === '') {
      return 1
    }
    let stored = 0
    for (const message of messages.value) {
      if (message.kind === 'research_report' && message.payload?.job_id === jobId) {
        stored = Math.max(stored, message.payload.revision ?? 1)
      }
    }
    const round = researchReviewRounds.value
    const active = round + 1
    if (researchState.value === 'reviewing' || researchState.value === 'done') {
      return Math.max(stored, active, 1)
    }
    return Math.max(active, stored + 1, 1)
  })

  const narration = useResearchNarration(researchNarrationLive)

  watch(
    () => researchState.value,
    (next, prev) => {
      if (next === 'awaiting_review' && prev === 'planning' && researchJobId.value !== '' && liveJobId.value === researchJobId.value) {
        startPlanFinishing()
      } else if (next !== 'awaiting_review') {
        clearPlanFinishing()
      }
      if (
        next === 'done' &&
        prev !== 'done' &&
        researchJobId.value !== '' &&
        liveJobId.value === researchJobId.value
      ) {
        startReportFinishing()
      } else if (next !== 'done') {
        clearReportFinishing()
      }
    },
  )

  let lastNarrationStage = ''
  let lastNarrationDetail = ''
  const narrationCycle = ref(0)

  const narrationJobState = computed(() => (researchStatus.value !== '' ? researchStatus.value : researchState.value))

  /** flowPassages is the reading-passage queue for the live research run, appended as
   * reading events arrive and kept across sub-question changes so the reading panel
   * always has a passage to animate. */
  const flowPassages = ref<{ title: string; text: string; authors?: string[]; chunk_id?: number }[]>([])

  function flowPassageKey(passage: { title: string; text: string; chunk_id?: number }): string {
    if (typeof passage.chunk_id === 'number' && passage.chunk_id > 0) return `chunk:${passage.chunk_id}`
    return `${passage.title.trim().toLowerCase()}\u0000${passage.text}`
  }

  watch(
    () => researchFacts.value?.passages,
    (passages) => {
      if (!Array.isArray(passages) || passages.length === 0) return
      if (researchState.value !== 'harvesting' && researchState.value !== 'writing') return
      const merged = [...flowPassages.value]
      const seen = new Set(merged.map(flowPassageKey))
      for (const passage of passages) {
        const key = flowPassageKey(passage)
        if (seen.has(key)) continue
        seen.add(key)
        merged.push(passage)
      }
      flowPassages.value = merged
    },
  )

  watch(
    () => researchJobId.value,
    (jobId, oldJobId) => {
      if (jobId === oldJobId) return
      flowPassages.value = []
    },
  )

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
        if (ev.event === 'status') {
          if (typeof ev.data.state === 'string' && ev.data.state !== researchState.value) {
            researchState.value = ev.data.state
            void reload()
          }
          if (typeof ev.data.revision === 'number' && ev.data.revision > 0) {
            researchReviewRounds.value = ev.data.revision - 1
          }
          const sentence =
            typeof ev.data.error_message === 'string' ? ev.data.error_message : ev.data.error
          if (typeof sentence === 'string' && sentence !== '') {
            researchStatusError.value = sentence
          }
          return
        }
        if (ev.event === 'progress') {
          if (typeof ev.data.state === 'string') {
            researchState.value = ev.data.state
          } else {
            researchState.value = 'harvesting'
          }
          if (typeof ev.data.revision === 'number' && ev.data.revision > 0) {
            researchReviewRounds.value = ev.data.revision - 1
          }
          researchFacts.value = {
            phase: typeof ev.data.phase === 'string' ? ev.data.phase : undefined,
            text: typeof ev.data.text === 'string' ? ev.data.text : undefined,
            query: typeof ev.data.query === 'string' ? ev.data.query : undefined,
            reading: typeof ev.data.reading === 'number' ? ev.data.reading : undefined,
            works: typeof ev.data.works === 'string' ? ev.data.works : undefined,
            found: typeof ev.data.found === 'number' ? ev.data.found : undefined,
            kept: typeof ev.data.kept === 'number' ? ev.data.kept : undefined,
            dropped: typeof ev.data.dropped === 'number' ? ev.data.dropped : undefined,
            sub_question: typeof ev.data.sub_question === 'string' ? ev.data.sub_question : undefined,
            sub_question_text:
              typeof ev.data.sub_question_text === 'string' ? ev.data.sub_question_text : undefined,
            sub_question_index:
              typeof ev.data.sub_question_index === 'number' ? ev.data.sub_question_index : undefined,
            sub_question_total:
              typeof ev.data.sub_question_total === 'number' ? ev.data.sub_question_total : undefined,
            sections: typeof ev.data.sections === 'number' ? ev.data.sections : undefined,
            state: typeof ev.data.state === 'string' ? ev.data.state : undefined,
            passages: Array.isArray(ev.data.passages)
              ? (ev.data.passages as { title: string; text: string; authors?: string[]; chunk_id?: number }[])
              : undefined,
            flavour: Array.isArray(ev.data.flavour)
              ? (ev.data.flavour as string[])
              : undefined,
            flavour_key: typeof ev.data.flavour_key === 'string' ? ev.data.flavour_key : undefined,
          }
          if (typeof ev.data.phase === 'string') {
            if (typeof ev.data.text === 'string') {
              researchCurrent.value = ev.data.text
            }
            return
          }
          if (typeof ev.data.state === 'string') {
            if (typeof ev.data.text === 'string') {
              researchCurrent.value = ev.data.text
            }
            return
          }
          const doneKey =
            typeof ev.data.sub_question === 'string' && ev.data.sub_question !== ''
              ? ev.data.sub_question
              : typeof ev.data.sub_question_index === 'number' && ev.data.sub_question_index > 0
                ? `index-${ev.data.sub_question_index}`
                : ''
          if (doneKey !== '' && !researchDoneSubs.value.has(doneKey)) {
            const next = new Set(researchDoneSubs.value)
            next.add(doneKey)
            researchDoneSubs.value = next
            researchFinished.value = next.size
          }
          if (typeof ev.data.text === 'string') {
            researchCurrent.value = ev.data.text
          }
          return
        }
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
