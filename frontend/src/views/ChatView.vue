<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
  ChartNoAxesColumnIcon,
  ChevronRightIcon,
  CirclePlusIcon,
  CornerDownLeftIcon,
  PanelLeftCloseIcon,
  PanelLeftOpenIcon,
  PanelRightCloseIcon,
  PanelRightOpenIcon,
  ShieldCheckIcon,
  Trash2Icon,
} from '@lucide/vue'

import AnswerWaiting from '@/components/AnswerWaiting.vue'
import CitedAnswer from '@/components/CitedAnswer.vue'
import ComposerGrip from '@/components/ComposerGrip.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import PinnedQuestion from '@/components/PinnedQuestion.vue'
import DebugExportButton from '@/components/DebugExportButton.vue'
import SettingsMenu from '@/components/SettingsMenu.vue'
import SourcesModal from '@/components/SourcesModal.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import UsageModal from '@/components/UsageModal.vue'
import AdminModal from '@/components/AdminModal.vue'
import { branding } from '@/lib/branding'
import PanelResizer from '@/components/PanelResizer.vue'
import ReaderPanel from '@/components/ReaderPanelTabs.vue'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'

import {
  Conversation,
  ConversationContent,
} from '@/components/ai-elements/conversation'
import { Loader } from '@/components/ai-elements/loader'
import {
  Message,
  MessageContent,
} from '@/components/ai-elements/message'
import {
  PromptInput,
  PromptInputFooter,
  PromptInputSubmit,
  PromptInputTextarea,
} from '@/components/ai-elements/prompt-input'
import NewResearchSession from '@/components/NewResearchSession.vue'
import FollowUpPanel from '@/components/FollowUpPanel.vue'
import ResearchScopePanel from '@/components/ResearchScopePanel.vue'
import ResearchModifyPlan from '@/components/ResearchModifyPlan.vue'
import { comparisonQuestion } from '@/components/follow-up'
import TranscriptEdges from '@/components/TranscriptEdges.vue'
import ReadFromTopBubble from '@/components/ReadFromTopBubble.vue'
import ResearchPlanCard from '@/components/ResearchPlanCard.vue'
import ResearchReportMessage from '@/components/ResearchReportMessage.vue'
import ResearchStatus from '@/components/ResearchStatus.vue'
import ResearchTerminal from '@/components/ResearchTerminal.vue'
import type {
  ResearchPlanShape,
  ResearchProgressFacts,
} from '@/lib/research-narration'
import { researchDetail } from '@/lib/research-narration'
import { flavourKey, flavourLines } from '@/lib/research-flavour'
import { useResearchNarration } from '@/composables/useResearchNarration'
import { mergeRevisions } from '@/lib/report-view'
import { newsModeOf, scopeSummary, type NewsMode } from '@/lib/scope-summary'
import { useConversation } from '@/composables/useConversation'
import { setReaderTab } from '@/composables/useReaderTab'
import { usePanelLayout, type PanelSide } from '@/composables/usePanelLayout'
import { useSourcePane } from '@/composables/useSourcePane'
import { useToast } from '@/composables/useToast'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { noticeFor } from '@/lib/errors'
import { orderMethods } from '@/lib/method-label'

import {
  APIError,
  type CitationPayload,
  type ConversationSummary,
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
  savePlan,
  searchSources,
  stopResearch,
  clearResearchCheckpoint,
  type ResearchJob,
  type ResearchMethod,
  type ResearchPlan,
  type SourceOption,
  type SourcePage,
  type SuggestionPools,
} from '@/lib/research'
import { downloadExport, exportURL, type ExportKind } from '@/lib/export'
import { dayOf, rangeProblem } from '@/lib/date-range'
import { periodFor, spanOf } from '@/lib/period-years'
import { sourceHref } from '@/lib/reader-url'

const props = withDefaults(defineProps<{
  subject?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
  debugExportOn?: boolean
}>(), {
  subject: undefined,
  permissions: () => [],
  onSignOut: undefined,
  debugExportOn: false,
})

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
const rightCapsule = ref<HTMLElement | null>(null)
const rightCapsuleWidth = ref(0)
let rightCapsuleObserver: ResizeObserver | null = null
const leftCapsule = ref<HTMLElement | null>(null)
const leftCapsuleWidth = ref(0)
let leftCapsuleObserver: ResizeObserver | null = null

function measureRightCapsule() {
  const rect = rightCapsule.value?.getBoundingClientRect()
  if (rect && rect.width > 0) {
    rightCapsuleWidth.value = rect.width
  }
}

function measureLeftCapsule() {
  const rect = leftCapsule.value?.getBoundingClientRect()
  if (rect && rect.width > 0) {
    leftCapsuleWidth.value = rect.width
  }
}

const debugLeft = computed(() => {
  const base = leftCollapsed.value
    ? 'calc(2.75rem + 1rem)'
    : `calc(${leftCollapsed.value ? '2.75rem' : `min(${sideWidth('left')}px, 100vw)`} + 0.5rem)`
  const width = leftCapsuleWidth.value > 0 ? leftCapsuleWidth.value : 84
  return `calc(${base} + ${width}px + 0.25rem)`
})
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

function sideWidth(side: PanelSide) {
  return side === 'left' ? leftWidth.value : rightWidth.value
}

const followUpAction = ref<'clarify' | 'further'>('clarify')

/** True while a clarification streams; the panel disables itself meanwhile. */
const clarifying = ref(false)
let clarifyAbort: AbortController | null = null
const researchJobId = ref('')
/** A transient line for work that has no job state to report: an edit in flight. */
const researchStatus = ref('')
const researchState = ref('')
const researchTotal = ref(0)
const researchFinished = ref(0)
const researchStatusError = ref('')
/** The sub-question the job is on now, when the stream named one. */
const researchCurrent = ref('')
/** Latest structured facts from the progress stream: phase, query, counts, works. */
const researchFacts = ref<ResearchProgressFacts | null>(null)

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
/** The setup panel's own source search, so a comparison can name its works before the job exists. */
const scopeSourceResults = ref<SourceOption[]>([])
const scopeSourceTotal = ref(0)
const scopeSourceMatched = ref(0)
const scopeSourceSearching = ref(false)
const suggestions = ref<SuggestionPools>({})

const startReady = ref(false)

const { show: showToast } = useToast()

const jobFacts = ref<Record<string, { state: string; error: string }>>({})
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

const pinnedQuestionIndex = computed(() => {
  for (let i = 0; i < messages.value.length; i++) {
    if (messages.value[i]?.role === 'user') return i
  }
  return -1
})

const pinnedQuestion = computed(() => {
  const index = pinnedQuestionIndex.value
  if (index < 0) return ''
  return messages.value[index]?.content.trim() ?? ''
})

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
  if (messages.value.length === 0 && scopeMethod.value !== '') {
    return scopeMethod.value
  }
  return ''
})

const transcriptAtTop = ref(true)
const transcriptAtBottom = ref(true)

const revealedTurnKeys = ref(new Set<string>())
const revealLandingReady = ref(false)
const loadScrollPending = ref(false)

function turnRevealKey(message: { id?: string; kind?: string }): string {
  return `${message.id ?? ''}:${message.kind ?? ''}`
}

function turnRevealKeys(): Set<string> {
  const keys = new Set<string>()
  for (const message of messages.value) {
    if (message.kind === 'research_plan' || message.kind === 'research_report') {
      keys.add(turnRevealKey(message))
    }
  }
  return keys
}

function suppressExistingTurnReveals(only?: Set<string>) {
  for (const key of only ?? turnRevealKeys()) {
    revealedTurnKeys.value.add(key)
  }
}

function shouldRevealTurn(message: { id?: string; kind?: string; payload?: ResearchTurnPayload }): boolean {
  if (import.meta.env.MODE === 'test') return false
  if (message.kind !== 'research_plan' && message.kind !== 'research_report') return false
  const key = turnRevealKey(message)
  if (revealedTurnKeys.value.has(key)) return false
  if (message.kind === 'research_plan' && message.payload) {
    if (planSpent(message.payload) || planStopped(message.payload)) return false
  }
  if (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  ) {
    return false
  }
  return true
}

function onRevealTick() {
  void nextTick(() => transcriptRef.value?.scrollToBottom('smooth'))
}

function onRevealDone(message: { id?: string; kind?: string }) {
  revealedTurnKeys.value.add(turnRevealKey(message))
  revealLandingReady.value = true
  void nextTick(() => transcriptRef.value?.scrollToBottom('smooth'))
}

function readTurnFromTop() {
  transcriptRef.value?.scrollToTurnHead('smooth')
  revealLandingReady.value = false
}

const readFromTopVisible = computed(
  () => messages.value.length > 0 && revealLandingReady.value && transcriptAtBottom.value && !transcriptAtTop.value,
)


function onTranscriptEdge(edge: { atTop: boolean; atBottom: boolean }) {
  transcriptAtTop.value = edge.atTop
  transcriptAtBottom.value = edge.atBottom
}

/** transcriptRef drives the scroll to a turn's first line. */
const transcriptRef = ref<InstanceType<typeof TranscriptEdges> | null>(null)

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
  revealLandingReady.value = false
  if (loadScrollPending.value) {
    loadScrollPending.value = false
    void nextTick(() => transcriptRef.value?.scrollToBottom('auto'))
    return
  }
  void nextTick(() => transcriptRef.value?.revealTurn())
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
  thenApprove?: boolean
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
  measureRightCapsule()
  measureLeftCapsule()
  if (typeof ResizeObserver !== 'undefined') {
    rightCapsuleObserver = new ResizeObserver(() => measureRightCapsule())
    if (rightCapsule.value) rightCapsuleObserver.observe(rightCapsule.value)
    leftCapsuleObserver = new ResizeObserver(() => measureLeftCapsule())
    if (leftCapsule.value) leftCapsuleObserver.observe(leftCapsule.value)
  }
})

onBeforeUnmount(() => {
  rightCapsuleObserver?.disconnect()
  leftCapsuleObserver?.disconnect()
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
    await loadConversation(conversationId.value, { force: true })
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
  // The status line appears before the job exists, so the wait for the plan is
  // visibly work rather than a frozen page. `planning` is the honest state.
  researchState.value = 'planning'
  researchFinished.value = 0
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
    // Always sent even when empty, so the server opens a thread for the job. A
    // follow-up names its parent instead, and inherits that report's thread and
    // scope. A first question also carries the pre-question setup.
    const firstQuestion = followUpOf === ''
    const method = chosenMethodFor(firstQuestion, requestedMethod)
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
    const job = await createResearch(question, method, conversationId.value, followUpOf, chosenWorks, confine, scope)
    researchJobId.value = job.id
    researchState.value = job.state
    researchFinished.value = 0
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
  } finally {
    streaming.value = false
  }
}

async function startResearch(jobId: string, total = 0, checkpoint: 'resume' | 'fresh' = 'resume') {
  if (!jobId || streaming.value) {
    return
  }
  researchStatusError.value = ''
  streaming.value = true
  const known = jobFacts.value[jobId]?.state ?? ''
  const hasPlan = messages.value.some(
    (message) => message.kind === 'research_plan' && message.payload?.job_id === jobId,
  )
  researchState.value = known === 'planning' || !hasPlan ? 'planning' : 'harvesting'
  researchFinished.value = 0
  researchTotal.value = total
  try {
    if (checkpoint === 'fresh') {
      await clearResearchCheckpoint(jobId)
    }
    await approveResearch(jobId)
    researchJobId.value = jobId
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

async function submitPlanResearch(jobId: string, total = 0) {
  if (streaming.value) return
  const job = await getResearch(jobId).catch(() => null)
  const stoppedWithReading =
    job !== null &&
    job.state === 'awaiting_review' &&
    ((job.evidence_count ?? 0) > 0 || (job.review_rounds ?? 0) > 0)
  if (!stoppedWithReading) {
    return startResearch(jobId, total)
  }
  const choice = await openResumeChoice(jobId, job)
  if (choice === null) return
  researchTotal.value = job.plan?.sub_questions?.length ?? total
  await startResearch(jobId, researchTotal.value, choice)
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
    if (change.thenApprove) {
      const stoppedWithReading =
        current.state === 'awaiting_review' &&
        ((current.evidence_count ?? 0) > 0 || (current.review_rounds ?? 0) > 0)
      let resumeChoice: 'resume' | 'fresh' | null = 'resume'
      if (stoppedWithReading) {
        resumeChoice = await openResumeChoice(jobId, current)
      }
      if (resumeChoice === null) {
        researchState.value = 'awaiting_review'
        return
      }
      if (resumeChoice === 'fresh') {
        await clearResearchCheckpoint(jobId)
        if (conversationId.value) {
          await loadConversation(conversationId.value, { force: true })
        }
      }
      await approveResearch(jobId)
      researchState.value = 'harvesting'
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
      await followResearch(jobId)
    }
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

/** findWorks searches the library for a works control, keeping a failure on the page and
 * out of the promise. Excluded titles are the works already chosen, so the totals the
 * picker shows describe the list it can actually offer. */
async function findWorks(
  query: string,
  kinds: string[] = [],
  page = 1,
  excluded: string[] = [],
): Promise<SourcePage> {
  const empty: SourcePage = { sources: [], total: 0, matched: 0, page: 1, per_page: 20 }
  if (query.trim() === '') return empty
  try {
    return await searchSources(query, kinds, page, excluded)
  } catch (err) {
    raise(err, 'The library could not be searched.')
    return empty
  }
}

async function searchScopeSources(query: string, kinds: string[], page: number) {
  scopeSourceSearching.value = true
  const found = await findWorks(query, kinds, page, [...scopeWorks.value])
  scopeSourceResults.value = found.sources
  scopeSourceTotal.value = found.total
  scopeSourceMatched.value = found.matched
  scopeSourceSearching.value = false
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
  return activePlan.value?.payload?.method ?? followUpReport.value?.method ?? inheritedMethod.value
})
const threadScopeKinds = computed(() => threadScope.value?.kinds ?? [])
const threadNewsMode = computed(() => newsModeOf(threadScope.value ?? {}))
const threadWorks = computed(() => focusWorks.value)

/** stageThreadMethod is the one place a thread's method is chosen, for both panels. */
function stageThreadMethod(name: string) {
  planStagedMethod.value = activePlan.value !== null && name !== (activePlan.value.payload?.method ?? '') ? name : ''
  if (latestReportJobId.value !== '') inheritedMethod.value = name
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

const tickCapClarify = 3

/** aims are the still-open questions the reader added, which travel in the question. */
const aims = ref<string[]>([])

function questionText(typed: string): string {
  const base = typed.trim()
  if (aims.value.length === 0) {
    return base
  }
  const gaps = aims.value.map((gap) => `- ${gap}`).join('\n')
  return base === '' ? `Please address these open questions:\n${gaps}` : `${base}\n\nAlso address:\n${gaps}`
}

/** inheritedMethod is the method a follow-up would run, changeable in the panel. */
const inheritedMethod = ref('')

/** focusWorks are works the reader added to this follow-up, by title. */
const focusWorks = ref<string[]>([])

/** planStagedSources are focus works staged for the active plan modification. */
const planStagedSources = ref<string[]>([])
const planStagedRemoved = ref<string[]>([])
const planStagedExcluded = ref<string[]>([])
const planStagedFocusOnly = ref<boolean | null>(null)


function planStageKey(jobId: string): string {
  return `tributary.plan_staged.${jobId}`
}

function planTitleKey(title: string): string {
  return title.trim().toLowerCase()
}

function planStageHas(titles: string[], title: string): boolean {
  const key = planTitleKey(title)
  return key !== '' && titles.some((item) => planTitleKey(item) === key)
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
  if (jobId === '') return
  try {
    const raw = localStorage.getItem(planStageKey(jobId))
    if (!raw) return
    const parsed = JSON.parse(raw) as {
      added?: unknown
      removed?: unknown
      excluded?: unknown
      focusOnly?: unknown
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
    if (added.length === 0 && removed.length === 0 && excluded.length === 0 && focusOnly === null) {
      localStorage.removeItem(key)
      return
    }
    localStorage.setItem(key, JSON.stringify({ added, removed, excluded, focusOnly }))
  } catch {
    // Storage may be unavailable or full; the stage still holds for this visit.
  }
}

function clearPlanStage(jobId: string): void {
  planStagedSources.value = []
  planStagedRemoved.value = []
  planStagedExcluded.value = []
  planStagedFocusOnly.value = null
  if (jobId === '') return
  try {
    localStorage.removeItem(planStageKey(jobId))
  } catch {
    // Storage may be unavailable; the in-memory stage is already cleared.
  }
}

watch(
  () => activePlan.value?.payload?.job_id ?? '',
  (jobId) => {
    loadPlanStage(jobId)
  },
  { immediate: true },
)

watch(
  [planStagedSources, planStagedRemoved, planStagedExcluded, planStagedFocusOnly],
  () => {
    persistPlanStage(activePlan.value?.payload?.job_id ?? '')
  },
  { deep: true },
)

/** activeAddTarget names which context the right sidebar's + button stages a work into. */
const activeAddTarget = ref<'setup' | 'plan' | 'continue' | ''>('')

/** openRightBrowseFor opens the right sidebar on the Search/Browse tab for a context. */
function openRightBrowseFor(target: 'setup' | 'plan' | 'continue') {
  activeAddTarget.value = target
  rightCollapsed.value = false
  setReaderTab('browse')
}

/** addWorkFromSidebar stages a work title into the active context. */
function addWorkFromSidebar(title: string) {
  const trimmed = title.trim()
  if (trimmed === '') return
  if (activeAddTarget.value === 'continue') {
    addFocusWork(trimmed)
    return
  }
  if (activeAddTarget.value === 'plan') {
    stagePlanAddition(trimmed)
    return
  }
  if (activeAddTarget.value === 'setup' && !scopeWorks.value.includes(trimmed)) {
    scopeWorks.value = [...scopeWorks.value, trimmed]
  }
}

/** stagePlanAddition adds a title to the plan modification staged additions. */
function stagePlanAddition(title: string) {
  const trimmed = title.trim()
  if (planStageHas(planStagedExcluded.value, trimmed)) {
    planStagedExcluded.value = planStagedExcluded.value.filter((t) => planTitleKey(t) !== planTitleKey(trimmed))
  }
  if (!planStageHas(planStagedSources.value, trimmed)) {
    planStagedSources.value = [...planStagedSources.value, trimmed]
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

const comparePair = ref<{ leftId: string; rightId: string }>({ leftId: '', rightId: '' })

watch(
  followUpReport,
  (report) => {
    inheritedMethod.value = report?.method ?? ''
    aims.value = []
    focusWorks.value = []
    focusOnly.value = false
    comparePair.value = { leftId: '', rightId: '' }
    followUpAction.value = report?.method === 'simple-retrieval' ? 'further' : 'clarify'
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

/** revisionsFor folds a job's own progress turns into the block its report card
 * draws; ungrouped they land below the prose they explain, because the report row
 * keeps its earlier created_at. */
function revisionsFor(jobId: string | undefined) {
  if (!jobId) return null
  const payloads = messages.value
    .filter((message) => message.kind === 'research_progress' && message.payload?.job_id === jobId)
    .map((message) => message.payload!)
  const merged = mergeRevisions(payloads)
  return merged.rounds > 0 ? merged : null
}

/** hasReport says whether a job wrote a report turn, which is what makes its
 * rounds belong in that card rather than in a paragraph of their own. */
function hasReport(jobId: string | undefined): boolean {
  if (!jobId) return false
  return messages.value.some(
    (message) => message.kind === 'research_report' && message.payload?.job_id === jobId,
  )
}

/** jobRunning says whether the job is still working, the one state where its
 * revision history stays open. */
function jobRunning(jobId: string | undefined): boolean {
  if (!jobId) return false
  const state = planKnown(jobId)
  if (state === '') return false
  return state !== 'done' && state !== 'failed' && state !== 'cancelled'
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
        [jobId]: { state: job.state, error: job.error_message ?? '' },
      }
      if (job.scope) {
        jobScopes.value = { ...jobScopes.value, [jobId]: job.scope }
      }
      // A job that is still running has to be followed, not just recorded.
      if (runningResearchState(job.state) && !streaming.value) {
        researchJobId.value = jobId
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

const researchTerminalRunning = computed(
  () => researchStatus.value !== '' || runningResearchState(openJobState.value),
)

/**
 * hideScopeStrip is true while a turn is running: the setup belongs to a question
 * that has not been asked yet, and the status line is the only band worth reading.
 */
const hideScopeStrip = researchTerminalRunning

/** dockContext names the one strip the thread's dock shows.
 * `running` is not a context: no strip shows while a turn runs. `plan` wins over `continue`. */
const dockContext = computed<'none' | 'setup' | 'plan' | 'continue'>(() => {
  if (hideScopeStrip.value) return 'none'
  if (activePlan.value !== null) return 'plan'
  if (latestReportJobId.value !== '') return isSimpleRetrievalReport.value ? 'none' : 'continue'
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

/** addTarget derives which context the right sidebar's + button stages into. */
const addTarget = computed<'setup' | 'plan' | 'continue' | ''>(() => {
  if (dockContext.value === 'continue' && followUpAction.value === 'further') return 'continue'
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

/** addedTitles are works already staged in the active add context. */
const addedTitles = computed<string[]>(() => {
  if (addTarget.value === 'continue') return focusWorks.value
  if (addTarget.value === 'plan') return planStagedSources.value
  if (addTarget.value === 'setup') return scopeWorks.value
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
  if (researchState.value === 'reviewing') {
    return Math.max(stored, 1)
  }
  return stored + 1
})

const narration = useResearchNarration(researchTerminalRunning)

let lastNarrationStage = ''
let lastNarrationDetail = ''
const narrationCycle = ref(0)

const narrationJobState = computed(() => (researchStatus.value !== '' ? researchStatus.value : researchState.value))

const narrationStage = computed(() =>
  `${narrationJobState.value}:${(researchFacts.value?.phase ?? '').trim()}:${runningRevision.value}`,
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
}))

const narrationDetailRaw = computed(() => {
  if (!researchTerminalRunning.value) return ''
  const summarized = researchDetail(narrationInput.value).trim()
  if (summarized !== '') return summarized
  return researchCurrent.value.trim()
})

const narrationFlavour = computed(() => {
  if (!researchTerminalRunning.value) return ''
  const key = flavourKey(
    narrationJobState.value,
    (researchFacts.value?.phase ?? '').trim(),
    runningRevision.value,
  )
  const lines = flavourLines(key, {
    plan: runningPlan.value,
    questions: runningQuestions.value,
    finished: researchFinished.value,
  })
  if (lines.length === 0) return ''
  const index = Math.abs(
    [...narrationDetailRaw.value].reduce((hash, ch) => (hash * 31 + ch.charCodeAt(0)) | 0, 0),
  ) % lines.length
  return lines[index] ?? ''
})

watch(
  [researchTerminalRunning, narrationDetailRaw, narrationFlavour, narrationStage] as const,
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
      stage,
      raw: researchCurrent.value.trim() || detail,
    })
  },
  { immediate: true },
)

watch(
  () => (researchTerminalRunning.value && narrationJobState.value === 'planning' ? 'planning' : ''),
  (planning, _old, onCleanup) => {
    if (planning === '') {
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
    researchTotal.value = 0
    researchCurrent.value = ''
    researchFacts.value = null
    researchStatus.value = ''
    jobFacts.value = {
      ...jobFacts.value,
      [jobId]: { state: job.state, error: job.error_message ?? '' },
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
  jobFacts.value = { ...jobFacts.value, [jobId]: { state: 'awaiting_review', error: '' } }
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
    researchFacts.value = null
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
          sections: typeof ev.data.sections === 'number' ? ev.data.sections : undefined,
          state: typeof ev.data.state === 'string' ? ev.data.state : undefined,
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
        researchFinished.value += 1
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
      loadScrollPending.value = true
      void loadConversation(id).then(async () => {
        suppressExistingTurnReveals()
        await nextTick()
        if (loadScrollPending.value) {
          loadScrollPending.value = false
          transcriptRef.value?.scrollToBottom('auto')
        }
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

function conversationBucket(updatedAt: string, startToday: number) {
  const date = new Date(updatedAt)
  if (Number.isNaN(date.getTime())) {
    return 4
  }
  const start = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
  const days = Math.round((startToday - start) / 86400000)
  if (days <= 0) {
    return 0
  }
  if (days === 1) {
    return 1
  }
  if (days <= 7) {
    return 2
  }
  if (days <= 30) {
    return 3
  }
  return 4
}

function conversationLabel(item: ConversationSummary) {
  const title = item.title?.trim()
  if (title) {
    return title
  }
  const date = new Date(item.updated_at)
  if (Number.isNaN(date.getTime())) {
    return item.id
  }
  return date.toLocaleString()
}

const conversationGroups = computed(() => {
  const now = new Date()
  const startToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
  const buckets = [
    { label: 'Today', items: [] as ConversationSummary[] },
    { label: 'Yesterday', items: [] as ConversationSummary[] },
    { label: '7 days', items: [] as ConversationSummary[] },
    { label: '30 days', items: [] as ConversationSummary[] },
    { label: 'Older', items: [] as ConversationSummary[] },
  ]
  for (const item of conversations.value) {
    if (item.archived) {
      continue
    }
    buckets[conversationBucket(item.updated_at, startToday)]?.items.push(item)
  }
  return buckets.filter((bucket) => bucket.items.length > 0)
})

const archivedConversations = computed(() => conversations.value.filter((item) => item.archived))

const archivedOpen = ref(false)
const pendingDelete = ref<ConversationSummary | null>(null)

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
    pendingDelete.value = null
    if (conversationId.value === id) {
      void router.replace({ path: '/', query: {} })
    }
    await refreshConversations()
  } catch (err) {
    raise(err, 'The conversation could not be deleted.')
  }
}

/** inputTakenElsewhere is true while a surface other than the composer owns the keyboard.
 * The continuation strip is not one: it configures the turn the composer sends, so the
 * reader types into the composer while it is open. */
const inputTakenElsewhere = computed(() => dockOpen.value && dockContext.value !== 'continue')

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
  // A comparison needs two works. Sending one would ask research further to compare a
  // work with nothing, and dropping the pick silently would ignore what the reader chose.
  if (compareIncomplete.value) {
    showToast({
      message: 'Choose a second work to compare, or clear the picker, before starting a turn.',
    })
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
  if (compareTitles.value.length === 2) {
    void askResearch(
      comparisonQuestion(question, compareTitles.value),
      report,
      'compare-sources',
      compareTitles.value,
      true,
    )
    return
  }
  void askResearch(question, report, inheritedMethod.value, focusWorks.value, focusOnly.value)
}

function copyAnswer(content: string, citations: CitationPayload[]) {
  const titles = citations.map((item) => item.title?.trim() ?? '').filter((title) => title !== '')
  const text = titles.length === 0 ? content : `${content}\n\nSources\n${titles.join('\n')}`
  void navigator.clipboard.writeText(text)
}

const conversationSources = computed(() => {
  const out: CitationPayload[] = []
  for (const message of messages.value) {
    out.push(...message.citations)
  }
  return out
})

const compareTitles = computed(() =>
  [comparePair.value.leftId, comparePair.value.rightId]
    .map((id) => conversationSources.value.find((source) => String(source.document_id) === id)?.title?.trim() ?? '')
    .filter((title) => title !== ''),
)

const compareIncomplete = computed(() => compareTitles.value.length === 1)

watch(compareTitles, (titles) => {
  if (titles.length === 2) {
    followUpAction.value = 'further'
  }
})

const comparing = computed(() => compareTitles.value.length === 2)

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
const clarifyTooltip = computed(() =>
  comparing.value
    ? 'A comparison is a new research turn, not a clarification. Clear the pickers to answer from the report.'
    : 'Answers from the report and its cited works, in one model call. Creates no new research.',
)

function answerError(message: string): string {
  if (message === 'answer failed' || message === 'answer_failed') {
    return 'The answer failed before it finished. Trying again is the first thing to do.'
  }
  if (message === '') {
    return ''
  }
  return /^[A-Z].*[.]$/.test(message) ? message : `${message.replace(/[.]*$/, '')}.`
}
</script>

<template>
  <div class="relative flex min-h-0 flex-1">
    <router-link
      v-if="!leftCollapsed"
      to="/"
      class="fixed top-2 left-0 z-40 inline-flex h-10 items-center justify-center transition-[width] duration-300 ease-out motion-reduce:transition-none"
      :style="{ width: `min(${sideWidth('left')}px, 100vw)` }"
      aria-label="Tributary"
      data-testid="brand-wide"
    >
      <img :src="branding.full" alt="" class="h-[1.875rem] w-auto max-w-full px-3 brightness-0 dark:invert" />
    </router-link>
    <button
      v-else
      type="button"
      class="fixed top-2 left-2 z-40 inline-flex size-11 shrink-0 items-center justify-center rounded-full pl-1"
      aria-label="Show conversations"
      :aria-expanded="false"
      data-testid="brand-icon"
      @click="leftCollapsed = false"
    >
      <img
        :src="branding.icon"
        alt=""
        class="size-[1.875rem] shrink-0 object-contain brightness-0 dark:invert"
      />
    </button>
    <div
      ref="leftCapsule"
      class="bg-background fixed top-2 z-40 flex items-center gap-1 rounded-full border px-1.5 py-1 shadow-sm transition-[left] duration-300 ease-out motion-reduce:transition-none"
      :style="{ left: leftCollapsed ? 'calc(2.75rem + 1rem)' : `calc(${leftCollapsed ? '2.75rem' : `min(${sideWidth('left')}px, 100vw)`} + 0.5rem)` }"
      data-testid="app-chrome-left"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-muted inline-flex size-8 items-center justify-center rounded-full"
              aria-label="New chat"
              data-testid="new-chat-capsule"
              @click="startNew"
            >
              <CirclePlusIcon aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">New chat</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-muted inline-flex size-8 items-center justify-center rounded-full"
              :aria-label="leftCollapsed ? 'Show conversations' : 'Hide conversations'"
              :aria-expanded="!leftCollapsed"
              data-testid="sidebar-toggle"
              @click="leftCollapsed = !leftCollapsed"
            >
              <PanelLeftOpenIcon v-if="leftCollapsed" aria-hidden="true" class="size-4" />
              <PanelLeftCloseIcon v-else aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">
            {{ leftCollapsed ? 'Show conversations' : 'Hide conversations' }}
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      ref="rightCapsule"
      class="bg-background fixed top-2 z-40 flex items-center gap-1 rounded-full border px-1.5 py-1 shadow-sm transition-[right] duration-300 ease-out motion-reduce:transition-none"
      :style="{ right: `calc(0.5rem + ${sourceOpen ? `min(${sideWidth('right')}px, 100vw)` : '0px'})` }"
      data-testid="app-chrome-right"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-muted inline-flex size-8 items-center justify-center rounded-full"
              :aria-label="sourceOpen ? 'Hide source panel' : 'Show source panel'"
              :aria-expanded="sourceOpen"
              data-testid="source-toggle"
              @click="toggleSourcePanel"
            >
              <PanelRightCloseIcon v-if="sourceOpen" aria-hidden="true" class="size-4" />
              <PanelRightOpenIcon v-else aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">
            {{ sourceOpen ? 'Hide source panel' : 'Show source panel' }}
          </TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex">
              <ThemeToggle />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Toggle light and dark theme</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex">
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label="Usage"
                data-testid="usage-open"
                @click="usageOpen = true"
              >
                <ChartNoAxesColumnIcon aria-hidden="true" />
              </Button>
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Usage and limits</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex">
              <SettingsMenu
                v-if="subject"
                :subject="subject"
                :permissions="permissions"
                :on-sign-out="onSignOut"
                @open-admin="adminOpen = true"
              />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Settings</TooltipContent>
        </Tooltip>
        <Tooltip v-if="isAdmin">
          <TooltipTrigger as-child>
            <button
              type="button"
              class="hover:bg-blue-500/25 inline-flex size-8 items-center justify-center rounded-full bg-blue-500/15 text-blue-600 dark:bg-blue-400/20 dark:text-blue-300"
              aria-label="Admin"
              data-testid="admin-open"
              @click="adminOpen = true"
            >
              <ShieldCheckIcon aria-hidden="true" class="size-4" />
            </button>
          </TooltipTrigger>
          <TooltipContent side="bottom">Admin</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      v-if="debugExportOn"
      class="bg-stop/80 fixed top-2 z-40 flex h-[2.625rem] items-center rounded-full shadow-sm backdrop-blur-sm transition-[left] duration-300 ease-out motion-reduce:transition-none"
      :style="{ left: debugLeft }"
      data-testid="app-chrome-debug"
    >
      <TooltipProvider :ignore-non-keyboard-focus="true">
        <Tooltip>
          <TooltipTrigger as-child>
            <span class="inline-flex h-full">
              <DebugExportButton :conversation-id="routeConversationId" />
            </span>
          </TooltipTrigger>
          <TooltipContent side="bottom">Export debug bundle</TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
    <div
      class="relative min-h-0 shrink-0 overflow-hidden transition-[width] duration-300 ease-out motion-reduce:transition-none"
      :class="leftCollapsed ? '' : 'border-r'"
      :style="{ width: leftCollapsed ? '0px' : `${sideWidth('left')}px` }"
      data-testid="sidebar-slot"
    >
      <aside
        v-if="!leftCollapsed"
        aria-label="Conversations"
        class="bg-sidebar text-sidebar-foreground flex h-full min-h-0 flex-col gap-3 overflow-y-auto p-3"
        :style="{ width: `${sideWidth('left')}px` }"
        data-testid="sidebar-panel"
      >
        <div class="h-8 shrink-0" aria-hidden="true" />
        <div class="mx-3 h-px shrink-0 bg-gradient-to-r from-transparent via-border to-transparent" aria-hidden="true" />
        <Button type="button" variant="secondary" class="w-full justify-center rounded-full" @click="startNew">
          <CirclePlusIcon aria-hidden="true" class="size-4" />
          New chat
        </Button>
        <Loader v-if="listLoading" />
      <p v-if="listError" role="alert" class="text-destructive text-sm">
        {{ listError }}
      </p>
      <p v-if="!listLoading && conversations.length === 0" class="text-muted-foreground text-sm">
        No conversations yet.
      </p>
      <div v-for="group in conversationGroups" :key="group.label" class="flex flex-col gap-1">
        <p class="text-muted-foreground px-2 text-xs">{{ group.label }}</p>
        <div v-for="item in group.items" :key="item.id" class="group/row relative">
          <TooltipProvider :ignore-non-keyboard-focus="true">
            <Tooltip>
              <TooltipTrigger as-child>
                <button
                  type="button"
                  class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm"
                  :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
                  :title="conversationLabel(item)"
                  @click="chooseConversation(item.id)"
                >
                  {{ conversationLabel(item) }}
                </button>
              </TooltipTrigger>
              <TooltipContent side="right" class="max-w-xs whitespace-normal">{{ conversationLabel(item) }}</TooltipContent>
            </Tooltip>
          </TooltipProvider>
          <div class="absolute inset-y-0 right-1 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 focus-within:opacity-100">
            <button
              type="button"
              class="hover:bg-sidebar-accent rounded p-1"
              :aria-label="`Archive ${conversationLabel(item)}`"
              title="Archive"
              @click.stop="toggleArchive(item.id, true)"
            >
              <ArchiveIcon class="size-4" />
            </button>
            <button
              type="button"
              class="hover:bg-destructive/10 text-destructive rounded p-1"
              :aria-label="`Delete ${conversationLabel(item)}`"
              title="Delete"
              @click.stop="pendingDelete = item"
            >
              <Trash2Icon class="size-4" />
            </button>
          </div>
        </div>
      </div>
      <Collapsible v-if="archivedConversations.length > 0" v-model:open="archivedOpen" class="mt-2">
        <CollapsibleTrigger class="text-muted-foreground hover:text-foreground flex w-full items-center gap-1 px-2 text-xs data-[state=open]:[&>svg]:rotate-180">
          <ChevronRightIcon class="size-3.5 transition-transform" />
          Archived ({{ archivedConversations.length }})
        </CollapsibleTrigger>
        <CollapsibleContent>
          <div class="mt-1 flex flex-col gap-1">
            <div v-for="item in archivedConversations" :key="item.id" class="group/row relative">
              <TooltipProvider :ignore-non-keyboard-focus="true">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <button
                      type="button"
                      class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm opacity-70"
                      :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
                      :title="conversationLabel(item)"
                      @click="chooseConversation(item.id)"
                    >
                      {{ conversationLabel(item) }}
                    </button>
                  </TooltipTrigger>
                  <TooltipContent side="right" class="max-w-xs whitespace-normal">{{ conversationLabel(item) }}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
              <div class="absolute inset-y-0 right-1 flex items-center gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 focus-within:opacity-100">
                <button
                  type="button"
                  class="hover:bg-sidebar-accent rounded p-1"
                  :aria-label="`Restore ${conversationLabel(item)}`"
                  title="Restore"
                  @click.stop="toggleArchive(item.id, false)"
                >
                  <ArchiveRestoreIcon class="size-4" />
                </button>
                <button
                  type="button"
                  class="hover:bg-destructive/10 text-destructive rounded p-1"
                  :aria-label="`Delete ${conversationLabel(item)}`"
                  title="Delete"
                  @click.stop="pendingDelete = item"
                >
                  <Trash2Icon class="size-4" />
                </button>
              </div>
            </div>
          </div>
        </CollapsibleContent>
      </Collapsible>
      </aside>
    </div>
    <!-- overflow-hidden is load-bearing: without it the transcript's scroll box
         can extend under the dock, and the source button then paints over the
         last line of the answer. -->
    <section class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
      <p v-if="loadError" role="alert" class="text-destructive px-4 pt-3 text-sm">
        {{ loadError }}
      </p>
      <!-- The question the thread answers, as a header rather than a sticky turn. It is
           outside the scroll box, so it is on screen from the first pixel of the report
           instead of only once the reader scrolls to the message that asked it. -->
      <PinnedQuestion
        v-if="pinnedQuestion !== ''"
        :question="pinnedQuestion"
        :citations="conversationSources"
        :method="pinnedQuestionMethod"
        :collapsed="questionCollapsed"
        @update:collapsed="questionCollapsed = $event"
        @show-sources="sourcesOpen = true"
      />
      <ReadFromTopBubble :visible="readFromTopVisible" @read="readTurnFromTop" />
      <div class="relative min-h-0 flex-1">
        <!-- Text sliding up out of the scroll box softens into the page rather than
             being cut off by a hard line at the header's edge. Inside this box, so it
             covers the transcript only and never the question header above it. -->
        <div
          v-if="!transcriptAtTop"
          aria-hidden="true"
          class="plan-scroll-fade-down pointer-events-none absolute inset-x-0 top-0 z-10 h-16"
          data-testid="transcript-fade-top"
        />
        <!-- A thread opens at its newest turn, instantly-ish; the empty state does not
             scroll at all. `<StickToBottom>` sticks to the bottom when `initial` is not
             `false`, and the start screen is taller than the viewport, so sticking to the
             bottom opened the new-chat screen scrolled past its own heading and then slid
             it into place. A boolean: the component's runtime prop is `Object | Boolean`
             even though its types also allow the string `"instant"`, so the string warns
             in the console and is not worth carrying. -->
        <Conversation
          class="min-h-0 h-full flex-1"
          :initial="messages.length !== 0"
          resize="instant"
        >
          <TranscriptEdges ref="transcriptRef" @edge="onTranscriptEdge" />
          <!-- The empty state is outside ConversationContent's reading measure: its three
               bubbles span 150% of that width (max-w-6xl is 72rem against the transcript's
               48rem), so they need their own wider container rather than max-w-3xl.

               Rendered only once its own data has arrived. It used to render first with
               the fallback pair and fill in afterwards, which grew the example row from
               80px to 103px on a wide window and to 218px on a narrow one, moving the
               composer and everything below it while the reader watched. -->
          <div
            v-if="messages.length === 0 && startReady"
            class="mx-auto flex min-h-[calc(100dvh-4rem)] w-full max-w-6xl items-center justify-center px-4 py-5"
          >
            <NewResearchSession
              :pools="suggestions"
              :counts="corpusCounts"
              :blurbs="methodBlurbs"
              :method="scopeMethod"
              @stage="stageExample"
              @method="chooseExampleMethod"
            >
              <template #prompt>
                <!-- The pre-question setup is the composer's own header band: the method
                     and what it may read are decisions made before typing, and the
                     thread has no other surface for them. -->
                <ResearchScopePanel
                  v-model:open="dockOpen"
                  :methods="researchMethods"
                  :kinds="scopeKinds"
                  :method="scopeMethod"
                  :selected-kinds="scopeKindsOn"
                  :news-mode="scopeNewsMode"
                  :works="scopeWorks"
                  :work-kinds="scopeWorkKinds"
                  :focus-only="scopeFocusOnly"
                  :all-time="scopeAllTime"
                  :published-after="scopeFrom"
                  :published-before="scopeTo"
                  :source-results="scopeSourceResults"
                  :source-searching="scopeSourceSearching"
                  :source-total="scopeSourceTotal"
                  :source-matched="scopeSourceMatched"
                  :line-in-footer="true"
                  :journalism-count="journalismCount"
                  @save="saveScope"
                  @search-sources="searchScopeSources"
                />
                <!-- The same composer as the dock, so text, restore-after-failure and the
                     disabled states behave identically; only its placement and its submit
                     label differ. It is mounted only on the empty state, so the two never
                     exist at once and cannot share a draft. The group's top corners and
                     top border are dropped: the strip above it is the box's own header. -->
                <PromptInput
                  group-class="rounded-t-none border-t-0"
                  :draft="composerDraft"
                  @submit="onSubmit"
                  @input="onComposerInput"
                  @keydown="clearStaged"
                >
                  <PromptInputTextarea
                    :disabled="composerLocked"
                    :placeholder="startPlaceholder"
                    class="field-sizing-fixed max-h-none flex-none resize-none px-5 pt-4 pb-0"
                    :style="{ height: `${startPromptHeight}px` }"
                  />
                  <!-- One stripe spanning the box's full width, carrying the action. It
                       is a shade off the field's colour with a top border, so the typed
                       area and the action read as two bands of one box rather than a
                       field with a floating button on it. The field's own bottom padding
                       is dropped so the stripe reaches the rounded corners. -->
                  <PromptInputFooter class="bg-muted border-border relative justify-end border-t px-3 py-2">
                    <!-- The choices the question will carry, where the action that uses them
                         is: the setup strip above names the method, and its panel holds the
                         rest. One sentence from the same function the strip uses, so the
                         two cannot describe different choices. -->
                    <p
                      v-if="startScopeLine !== '' && !dockOpen"
                      class="text-muted-foreground mr-auto min-w-0 truncate text-xs"
                      data-testid="start-scope-line"
                    >
                      {{ startScopeLine }}
                    </p>
                    <!-- The method's own requirement, where the reader is about to press the
                         button it would refuse: the server's sentence, not a rule of the
                         client's own. -->
                    <p
                      v-if="firstTurnRequirement !== ''"
                      class="text-destructive mr-auto self-center text-xs"
                      role="status"
                      data-testid="start-requirement"
                    >
                      {{ firstTurnRequirement }}
                    </p>
                    <!-- The grip sits in the field's bottom-right corner, flush with the
                         border: it is about resizing the field, so it belongs to that area
                         rather than to the action row. `bottom-full` pins the button's
                         lower edge to the stripe's top border; the negative offsets cancel
                         the button's own centring (the 16px glyph inside a 28px hit area)
                         so the drawn strokes, not just the hit box, reach the corner. -->
                    <span class="absolute bottom-full -right-2 -mb-[5px]">
                      <ComposerGrip v-model:height="startPromptHeight" />
                    </span>
                    <!-- A plain wrapper rather than a tooltip: the pulse is the whole
                         prompt to act, and a tip that opened by itself covered the button
                         it was pointing at. -->
                    <span class="inline-flex" data-testid="start-research-trigger">
                      <button
                        type="submit"
                        class="bg-start text-start-foreground hover:bg-start/90 disabled:opacity-50 inline-flex items-center gap-2 rounded-md px-5 py-1.5 text-sm"
                        :class="stagedPulse ? 'start-pulse' : ''"
                        :disabled="composerLocked"
                        data-testid="start-research"
                        @keydown.esc="clearStaged"
                      >
                        Start research
                        <CornerDownLeftIcon aria-hidden="true" class="size-4 shrink-0" />
                      </button>
                    </span>
                  </PromptInputFooter>
                </PromptInput>
              </template>
            </NewResearchSession>
          </div>
          <ConversationContent v-else class="mx-auto w-full max-w-3xl">
            <template v-for="(message, index) in messages" :key="message.id || message.role + message.content">
              <!-- The promoted question lives in the header, not here, so it is not
                   printed twice. -->
              <Message
                v-if="index !== pinnedQuestionIndex"
                :from="message.role"
                :data-turn-head="index === newestTurnHead ? 'true' : undefined"
              >
                <div v-if="message.role === 'user'" class="flex flex-col items-end gap-1">
                  <MessageContent>{{ message.content }}</MessageContent>
                </div>
                <div v-else class="flex min-w-0 flex-1 flex-col gap-2">
                  <!-- A plan turn and a report turn carry a payload the chat view
                       renders instead of prose, so the checkpoint and the report
                       read like the rest of the conversation. -->
                  <ResearchPlanCard
                    v-if="message.kind === 'research_plan' && message.payload"
                    :reveal="shouldRevealTurn(message)"
                    :sticky-focus="isActivePlan(message.payload)"
                    :sub-questions="message.payload.sub_questions ?? []"
                    :concepts="message.payload.concepts ?? []"
                    :works="message.payload.works ?? []"
                    :scoped="message.payload.scoped ?? false"
                    :focus-only="isActivePlan(message.payload) ? (planStagedFocusOnly ?? message.payload.focus_only ?? false) : (message.payload.focus_only ?? false)"
                    :expected="message.payload.expect ?? []"
                    :focus-suggestions="message.payload.focus_suggestions ?? null"
                    :relations="message.payload.relations ?? []"
                    :spent="planSpent(message.payload)"
                    :failed="planStopped(message.payload)"
                    :locked="planLocked(message.payload)"
                    :pending-added="isActivePlan(message.payload) ? planStagedPendingAdded : []"
                    :pending-removed="isActivePlan(message.payload) ? planStagedPendingRemoved : []"
                    :pending-excluded="isActivePlan(message.payload) ? [...(message.payload.excluded_works ?? []), ...planStagedExcluded] : []"
                    :excluded-works="message.payload.excluded_works ?? []"
                    @add-work="(title) => addPlanWorkFromCard(message.payload!.job_id, title)"
                    @update:focus-only="stagePlanFocusOnly"
                    @remove-work="removePlanWorkFromCard"
                    @exclude-work="stagePlanExclusion"
                    @reveal-tick="onRevealTick"
                    @reveal-done="onRevealDone(message)"
                    @browse-works="openRightBrowseFor('plan')"
                  />
                  <ResearchReportMessage
                    v-else-if="message.kind === 'research_report' && message.payload"
                    :reveal="shouldRevealTurn(message)"
                    :payload="message.payload"
                    :citations="message.citations"
                    :content="message.content"
                    :revisions="revisionsFor(message.payload.job_id)"
                    :revision-open="jobRunning(message.payload.job_id)"
                    @open="openSource"
                    @copy="copyAnswer(message.content, message.citations)"
                    @export="(kind) => runExport(message.payload!, kind)"
                    @reveal-tick="onRevealTick"
                    @reveal-done="onRevealDone(message)"
                  />
                  <!-- A progress line is what the job said while it worked: the review
                       found more to read, or it rewrote the report. A turn that opened a
                       revision round is drawn inside the report's own block, above the
                       prose it explains; a failure has no report to belong to and stays
                       here, because it is the terminal line a job wrote. -->
                  <p
                    v-else-if="
                      message.kind === 'research_progress' &&
                      (message.payload?.failed ||
                        message.payload?.stopped ||
                        !hasReport(message.payload?.job_id) ||
                        !revisionsFor(message.payload?.job_id))
                    "
                    class="border-border text-muted-foreground border-l-2 pl-3 text-sm"
                    :class="message.payload?.failed ? 'text-destructive border-destructive/50' : ''"
                    :data-testid="
                      message.payload?.failed
                        ? 'research-progress-failed'
                        : message.payload?.stopped
                          ? 'research-progress-stopped'
                          : 'research-progress'
                    "
                  >
                    {{ message.content }}
                    <span v-if="message.payload?.stopped" class="mt-2 flex flex-wrap items-center gap-2">
                      <Button
                        type="button"
                        size="sm"
                        class="bg-start text-start-foreground hover:bg-start/90"
                        :disabled="streaming"
                        data-testid="research-resume"
                        @click="resumeStoppedResearch(message.payload.job_id)"
                      >
                        Resume research
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        :disabled="streaming"
                        data-testid="research-change-plan"
                        @click="openPlanDockFor(message.payload.job_id)"
                      >
                        Change plan first
                      </Button>
                    </span>
                  </p>
                  <template v-else>
                    <AnswerWaiting
                      v-if="message.streaming && message.content === ''"
                      data-testid="pending-answer"
                      :phase="message.phase"
                    />
                    <!-- Kept for screen readers and existing assertions: the phase
                         word is the accessible name of the animated placeholder. -->
                    <p v-if="message.streaming && message.content === ''" class="sr-only" role="status">
                      {{ phaseWord(message.phase) }}
                    </p>
                    <CitedAnswer
                      v-if="message.content !== ''"
                      :content="message.content"
                      :citations="message.citations"
                      @open="openSource"
                      @copy="copyAnswer(message.content, message.citations)"
                    />
                  </template>
                  <p v-if="message.error !== '' && !message.streaming" role="alert" class="text-destructive text-sm">
                    {{ answerError(message.error) }}
                  </p>
                </div>
              </Message>
            </template>
          </ConversationContent>
        </Conversation>
        <!-- Softens the last lines as they leave the scroll box. Stays inside
             the transcript, so the composer card is never under the fade. -->
        <div
          v-if="!transcriptAtBottom"
          aria-hidden="true"
          class="plan-scroll-fade-up pointer-events-none absolute inset-x-0 bottom-0 z-10 h-16"
          data-testid="transcript-fade-bottom"
        />
      </div>
      <!-- The dock is for a thread that exists. On the empty state the composer sits under
           the examples instead, and two live prompt boxes would be two places to type.
           It stays under the research setup's blur: only the app header is excluded. The
           continuation strip is the exception, because the reader types the turn into the
           composer while it is open, so that dock rises above the blur with the header. -->
      <div
        v-if="messages.length > 0"
        class="relative mx-auto w-full max-w-3xl shrink-0 px-4 pb-4"
        :class="dockOpen && dockContext === 'continue' ? 'z-40' : 'z-20'"
        data-testid="composer-dock"
      >
        <!-- One strip, in whatever context the thread is in: the setup before a
             question, the plan's editor while one awaits review, the continuation
             after a report. Only one is ever mounted, so the reader never faces two
             bands of chrome over one prompt. It is hidden while a turn runs, where
             the status line is the only band worth reading. -->
        <ResearchScopePanel
          v-if="dockContext === 'setup'"
          v-model:open="dockOpen"
          mode="thread"
          :methods="researchMethods"
          :kinds="scopeKinds"
          :method="threadMethod"
          :selected-kinds="threadScopeKinds"
          :news-mode="threadNewsMode"
          :works="threadWorks"
          :thread-scope="threadScope"
          :all-time="!threadScope?.published_after && !threadScope?.published_before"
          :published-after="threadScope?.published_after ?? ''"
          :published-before="threadScope?.published_before ?? ''"
          :journalism-count="journalismCount"
          :busy="streaming"
          @update:method="stageThreadMethod"
        />
        <!-- The state of the job this thread is following. Without it a job
             that is reading looked identical to one that had died: the plan
             card is static and nothing else on the page moves. It disappears
             once the report is in the thread, because a finished job needs no
             running commentary. -->
        <ResearchStatus
          v-if="showResearchStatus"
          :state="researchStatus !== '' ? researchStatus : researchState"
          :finished="researchFinished"
          :total="researchTotal"
          :current="researchCurrent"
          :questions="runningQuestions"
          :revision="runningRevision"
          :error="researchStatusError"
          :plan="runningPlan"
          :facts="researchFacts"
          class="mb-2"
        />
        <!-- The plan checkpoint replaces the composer while a plan awaits review.
             The prompt input is disabled then, so it was a control that accepted
             text and did nothing; this puts the actual next action where the
             reader already looks, and it stays on screen while a long plan or
             report above it is scrolled. -->
        <ResearchModifyPlan
          v-if="dockContext === 'plan' && activePlan"
          v-model:open="dockOpen"
          :method="activePlan.payload?.method ?? ''"
          :staged-method="planStagedMethod"
          :concepts="activePlan.payload?.concepts ?? []"
          :relations="activePlan.payload?.relations ?? []"
          :sub-questions="activePlan.payload?.sub_questions ?? []"
          :works="activePlan.payload?.works ?? []"
          :focus-only="activePlan.payload?.focus_only ?? false"
          :suggestions="activePlan.payload?.expect ?? []"
          :focus-suggestions="activePlan.payload?.focus_suggestions ?? null"
          :staged-sources="planStagedSources"
          :staged-removals="planStagedRemoved"
          :staged-exclusions="planStagedExcluded"
          :staged-focus-only="planStagedFocusOnly"
          :busy="streaming"
          @start="submitPlanResearch(activePlan.payload!.job_id, (activePlan.payload?.sub_questions ?? []).length)"
          @modify="(change) => applyPlanChange(activePlan!.payload!.job_id, change)"
          @browse-works="openRightBrowseFor('plan')"
          @update:staged-sources="planStagedSources = $event"
          @update:staged-removals="planStagedRemoved = $event"
          @update:staged-exclusions="planStagedExcluded = $event"
          @update:staged-focus-only="planStagedFocusOnly = $event"
          @update:staged-method="planStagedMethod = $event"
        />
        <!-- The continue panel takes the row the plan editor uses, above the prompt, so
             the composer area has the same shape in both modes: the decision the reader
             makes before typing, then the text box. The source list is reached from the
             pinned question alone. -->
        <template v-else>
          <!-- The follow-up panel. It continues a finished report, so what it holds is
               what the next turn inherits and what it aims at — not an edit of the plan
               that produced the report. -->
          <FollowUpPanel
            v-if="dockContext === 'continue'"
            v-model:open="dockOpen"
            :open-questions="stillOpen"
            :citations="conversationSources"
            :method="inheritedMethod"
            :focus-works="focusWorks"
            :focus-only="focusOnly"
            :compare-ids="comparePair"
            :busy="clarifying || streaming"
            :aim-limit="followUpAction === 'clarify' ? tickCapClarify : 99"
            :disabled="continueDockDisabled"
            disabled-tip="Clarify only asks a question about the report; switch to Research more to choose aims, focus works, or comparisons"
            @update:aims="aims = $event"
            @remove-work="removeFocusWork"
            @browse-works="openRightBrowseFor('continue')"
            @update:compare="comparePair = $event"
            @update:focus-only="focusOnly = $event"
          />
          <PromptInput
            :draft="composerDraft"
            :group-class="[dockContext === 'none' ? '' : 'rounded-t-none border-t-0', researchTerminalRunning ? 'h-auto' : '']"
            @submit="onSubmit"
          >
            <ResearchTerminal
              v-if="researchTerminalRunning"
              :detail="narration.detail.value"
              :flavour="narration.flavour.value"
              :raw="narration.raw.value"
              :typing="narration.typing.value"
              :height="dockPromptHeight"
            />
            <PromptInputTextarea
              v-else
              :disabled="composerLocked"
              :placeholder="composerHint"
              class="field-sizing-fixed max-h-none flex-none resize-none"
              :style="{ height: `${dockPromptHeight}px` }"
            />
            <!-- justify-between until there is an action row to sit opposite the button; with
                 one child it would leave the submit at the composer's left edge. -->
            <PromptInputFooter :class="['relative', latestReportJobId === '' ? 'justify-end' : '']">
              <span v-if="!researchTerminalRunning" class="absolute bottom-full -right-2 -mb-[5px]">
                <ComposerGrip v-model:height="dockPromptHeight" />
              </span>
              <!-- After a report, the action is chosen before typing: a clarification
                   is one model call, research further is a job with a budget. Showing
                   the choice here is what makes the cost difference visible at the
                   moment the reader decides. Compile sits in this row because it is the
                   same kind of thing: an action on the thread, not a new question. -->
              <div v-if="latestReportJobId !== ''" class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                <!-- One provider for the row, so the three tooltips share a delay and
                     only one is ever open. -->
                <TooltipProvider :ignore-non-keyboard-focus="true">
                  <div v-if="!isSimpleRetrievalReport" class="divide-border border-border bg-background grid h-7 w-[25rem] shrink-0 grid-cols-2 divide-x overflow-hidden rounded-full border" role="radiogroup" aria-label="Follow-up action">
                    <!-- One segmented control, not two buttons: the pair chooses what the
                         next submit does, so the selected side is filled and the other is
                         the field's own colour. Two white pills read as two actions that
                         had already run, which is what made a click look like nothing
                         happened. -->
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <span class="inline-flex h-full" data-testid="follow-up-action-clarify-trigger">
                          <button
                            type="button"
                            role="radio"
                            :aria-checked="followUpAction === 'clarify'"
                            :class="[
                              actionPill,
                              'h-full w-full justify-center disabled:pointer-events-none disabled:opacity-50',
                              actionClass(followUpAction === 'clarify'),
                            ]"
                            :disabled="clarifying || streaming || comparing"
                            data-testid="follow-up-action-clarify"
                            @click="followUpAction = 'clarify'"
                          >
                            <!-- Keyed on the selection so becoming the chosen half remounts
                                 the label and replays the pop. On the button itself the
                                 animation would run once at mount and never again. -->
                            <span :key="followUpAction === 'clarify' ? 'on' : 'off'" :class="followUpAction === 'clarify' ? 'action-select-pop' : ''">
                              Clarify report
                            </span>
                          </button>
                        </span>
                      </TooltipTrigger>
                      <TooltipContent class="max-w-64" data-testid="follow-up-action-clarify-tip">
                        {{ clarifyTooltip }}
                      </TooltipContent>
                    </Tooltip>
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <span class="inline-flex h-full" data-testid="follow-up-action-further-trigger">
                          <button
                            type="button"
                            role="radio"
                            :aria-checked="followUpAction === 'further'"
                            :class="[
                              actionPill,
                              'h-full w-full justify-center disabled:pointer-events-none disabled:opacity-50',
                              actionClass(followUpAction === 'further'),
                            ]"
                            :disabled="clarifying || streaming"
                            data-testid="follow-up-action-further"
                            @click="followUpAction = 'further'"
                          >
                            <span :key="followUpAction === 'further' ? 'on' : 'off'" :class="followUpAction === 'further' ? 'action-select-pop' : ''">
                              Research more
                            </span>
                          </button>
                        </span>
                      </TooltipTrigger>
                      <TooltipContent class="max-w-64" data-testid="follow-up-action-further-tip">
                        Plans and reads a new turn in this thread, with no plan review. Uses the turn's budget.
                      </TooltipContent>
                    </Tooltip>
                  </div>
                  <!-- Absent until there is more than one report: compiling a single one
                       would only add a copy of it. -->
                  <Tooltip v-if="compileState > 1">
                    <TooltipTrigger as-child>
                      <span class="inline-flex" data-testid="compile-thread-trigger">
                        <button
                          type="button"
                          :class="[actionPill, 'rounded-full border border-border hover:bg-muted disabled:pointer-events-none disabled:opacity-50']"
                          :disabled="compiling || streaming"
                          data-testid="compile-thread"
                          @click="compileThread"
                        >
                          {{ compiling ? 'Compiling…' : `Compile all ${compileState} reports` }}
                        </button>
                      </span>
                    </TooltipTrigger>
                    <TooltipContent class="max-w-64" data-testid="compile-thread-tip">
                      One document, every report in this thread, one shared source list. No new reading and no model call.
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>
              <PromptInputSubmit
                :status="streaming || clarifying ? 'streaming' : 'ready'"
                :label="submitLabel"
                :pin-label="!submitting"
                :size="'sm'"
                :class="[
                  submitTone,
                  researchRunning
                    ? 'bg-stop text-stop-foreground h-11 min-w-28 shrink-0 justify-center gap-2 rounded-full px-5 pr-4 text-base font-semibold shadow-md hover:bg-stop/90 disabled:opacity-50 inline-flex items-center'
                    : 'disabled:opacity-50 inline-flex h-7 shrink-0 items-center justify-center gap-2 rounded-full pl-5 pr-4 text-sm',
                ]"
                :data-testid="researchRunning ? 'research-stop-button' : 'composer-submit'"
              /></PromptInputFooter>
          </PromptInput>
        </template>
        <ConfirmDialog
          :open="confirmCancelResearch"
          title="Stop this research?"
          description="Reading and writing will stop immediately. Whatever has been read is kept, and you can pick up where you left off or change the plan."
          confirm-label="Stop research"
          cancel-label="Keep going"
          destructive
          confirm-testid="research-cancel-confirm"
          cancel-testid="research-cancel-dismiss"
          @update:open="confirmCancelResearch = $event"
          @confirm="cancelRunningResearch"
          @cancel="confirmCancelResearch = false"
        />
      </div>
    </section>
      <ConfirmDialog
        :open="resumeChoiceOpen"
        title="Resume saved reading or start fresh?"
        :description="resumeChoiceDescription"
        confirm-label="Resume saved reading"
        cancel-label="Start fresh"
        confirm-testid="research-resume-saved"
        cancel-testid="research-resume-fresh"
        @update:open="(open) => { if (!open) resolveResumeChoice(null) }"
        @confirm="resolveResumeChoice('resume')"
        @cancel="resolveResumeChoice('fresh')"
      />
      <ConfirmDialog
        :open="confirmSwitchMethod"
      title="Switch research method?"
      description="Changing the method will reset the question you have drafted. This cannot be undone."
      confirm-label="Switch method"
      cancel-label="Cancel"
      destructive
      confirm-testid="switch-method-confirm"
      cancel-testid="switch-method-cancel"
      @update:open="resolveExampleMethod($event)"
      @confirm="resolveExampleMethod(true)"
      @cancel="resolveExampleMethod(false)"
    />
    <ConfirmDialog
      :open="pendingDelete !== null"
      :title="pendingDelete ? `Delete ${conversationLabel(pendingDelete)}?` : 'Delete conversation?'"
      description="The conversation and its messages will be removed permanently. This cannot be undone."
      confirm-label="Delete"
      cancel-label="Cancel"
      destructive
      testid="chat-delete-dialog"
      confirm-testid="chat-delete-confirm"
      cancel-testid="chat-delete-cancel"
      @update:open="pendingDelete = $event ? pendingDelete : null"
      @confirm="pendingDelete && removeChat(pendingDelete.id)"
      @cancel="pendingDelete = null"
    />
    <!-- The thread's one source list, opened by the button under the pinned question. -->
    <SourcesModal
      :citations="conversationSources"
      :open="sourcesOpen"
      @update:open="sourcesOpen = $event"
      @open-source="openSource"
    />
    <UsageModal
      :open="usageOpen"
      :subject="subject"
      :on-sign-out="onSignOut"
      @update:open="usageOpen = $event"
    />
    <AdminModal :open="adminOpen" @update:open="adminOpen = $event" />
    <PanelResizer
      v-if="sourceOpen"
      side="right"
      :width="sideWidth('right')"
      @resize="(w) => setWidth('right', w)"
      @resize-end="(w) => setWidth('right', w)"
    />
    <div
      class="relative h-full min-h-0 shrink-0 overflow-hidden transition-[width] duration-300 ease-out motion-reduce:transition-none"
      :style="{ width: sourceOpen ? `min(${sideWidth('right')}px, 100vw)` : '0px' }"
      data-testid="source-slot"
    >
      <aside
        v-if="sourceOpen"
        aria-label="Source"
        class="bg-background fixed inset-y-0 right-0 z-30 flex h-full w-full max-w-md min-h-0 flex-col border-l shadow-xl lg:static lg:inset-auto lg:z-auto lg:max-w-none lg:shrink-0 lg:shadow-none"
        :style="{ width: `min(${sideWidth('right')}px, 100vw)` }"
        data-testid="source-panel"
      >
        <div class="flex min-h-0 flex-1 flex-col">
          <ReaderPanel
            :document-id="location?.documentId ?? null"
            :chunk-id="location?.chunkId ?? null"
            :section-path="location?.sectionPath ?? []"
            :char-start="location?.charStart"
            :char-end="location?.charEnd"
            :start-ms="location?.startMs"
            :add-target="addTarget"
            :added-titles="addedTitles"
            :excluded-titles="excludedTitles"
            @open-document="openBrowsedDocument"
            @add-work="addWorkFromSidebar"
            @exclude-work="stagePlanExclusion"
          />
        </div>
      </aside>
    </div>
  </div>
</template>
