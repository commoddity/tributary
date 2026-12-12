<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
  ChevronRightIcon,
  CornerDownLeftIcon,
  PanelLeftCloseIcon,
  PanelLeftOpenIcon,
  PanelRightCloseIcon,
  PanelRightOpenIcon,
  Trash2Icon,
} from '@lucide/vue'

import AnswerWaiting from '@/components/AnswerWaiting.vue'
import CitedAnswer from '@/components/CitedAnswer.vue'
import ComposerGrip from '@/components/ComposerGrip.vue'
import PinnedQuestion from '@/components/PinnedQuestion.vue'
import SourcesModal from '@/components/SourcesModal.vue'
import PanelResizer from '@/components/PanelResizer.vue'
import ReaderPanel from '@/components/ReaderPanel.vue'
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
import ResearchModifyPlan from '@/components/ResearchModifyPlan.vue'
import { comparisonQuestion } from '@/components/follow-up'
import TranscriptEdges from '@/components/TranscriptEdges.vue'
import ResearchPlanCard from '@/components/ResearchPlanCard.vue'
import ResearchReportMessage from '@/components/ResearchReportMessage.vue'
import ResearchStatus from '@/components/ResearchStatus.vue'
import { useConversation } from '@/composables/useConversation'
import { usePanelLayout, type PanelSide } from '@/composables/usePanelLayout'
import { useSourcePane } from '@/composables/useSourcePane'
import { useToast } from '@/composables/useToast'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { noticeFor } from '@/lib/errors'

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
  type ResearchJob,
  type ResearchMethod,
  type ResearchPlan,
  type SourceOption,
} from '@/lib/research'
import { downloadExport, exportURL, type ExportKind } from '@/lib/export'
import { methodLabel } from '@/lib/method-label'
import { sourceHref } from '@/lib/reader-url'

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
  toggle,
} = usePanelLayout()

/**
 * The source panel's open state has two sources: the shared reader location and
 * the panel's own collapse flag. Collapsing hides the pane without discarding
 * the passage, so reopening returns the reader to what they were reading.
 */
const sourceOpen = computed(() => location.value !== null && !rightCollapsed.value)

function toggleSourcePanel() {
  if (sourceOpen.value) {
    rightCollapsed.value = true
    return
  }
  if (location.value !== null) {
    rightCollapsed.value = false
  }
}

function sideWidth(side: PanelSide) {
  return side === 'left' ? leftWidth.value : rightWidth.value
}

/**
 * Research is the only path. The Chat/Research toggle is gone: quick chat was a
 * second, uncited way to answer a question, and the product's value is answers
 * grounded in the corpus with a citation on every claim. Keeping the toggle
 * invited the wrong one.
 *
 * A follow-up after a report goes to one of two actions: a clarification, which
 * answers from the report's own evidence, or research further, which plans and
 * harvests a new turn. The action is chosen before typing because the costs differ
 * by orders of magnitude.
 */
const followUpAction = ref<'clarify' | 'further'>('clarify')
/** True while a clarification streams; the panel disables itself meanwhile. */
const clarifying = ref(false)
/**
 * clarifyAbort cancels the clarification in flight.
 *
 * The submit button reads "Stop" while one runs, so it has to be able to stop it: a
 * clarification is a model call that can take a while, and before this the only way
 * out was leaving the page.
 */
let clarifyAbort: AbortController | null = null
const researchJobId = ref('')
/** A transient line for work that has no job state to report: an edit in flight. */
const researchStatus = ref('')
/**
 * The live state of the job this thread is following. `ResearchStatus` renders
 * it, so a running job is visibly running rather than looking stuck behind a
 * static plan card.
 */
const researchState = ref('')
const researchTotal = ref(0)
const researchFinished = ref(0)
const researchStatusError = ref('')
/** The sub-question the job is on now, when the stream named one. */
const researchCurrent = ref('')
/** The question last asked in this thread. */
const researchQuestion = ref('')
/** The methods the server will accept, for the plan card's picker. */
const researchMethods = ref<ResearchMethod[]>([])
/**
 * suggestions are the example questions a new chat offers.
 *
 * A random pick from the corpus's pool, so each new chat shows different ways in.
 */
const suggestions = ref<string[]>([])

/**
 * startReady is false until the empty state has everything it displays.
 *
 * The empty state renders once, with its real content, or not at all. Rendering it
 * first with the fallback pair and then replacing them moved everything below: the
 * example row grew from 80px to 103px on a wide window and to 218px on a narrow one,
 * and the counter added a line above the heading. Measured by sampling every child's
 * position while the page was visible, that was the shift the reader reported — no
 * font was involved.
 *
 * It never blocks a first paint: `loadSuggestions` and `loadCorpusCounts` run on
 * mount, and the screen appears as soon as they settle. A failure leaves the fallback
 * pair in place, which is a complete screen.
 */
const startReady = ref(false)

/** Matches for the Modify plan panel's Sources control. */
const sourceResults = ref<SourceOption[]>([])
const sourceSearching = ref(false)

/**
 * stagedAdded and stagedRemoved mirror the change currently being written, so the
 * plan card can show it in the section it affects while the request is in flight.
 *
 * They are set when the write starts and cleared when it lands. They are
 * deliberately not a copy of the panel's staging: the panel owns that, and a
 * second source of truth is how the same work came to be listed twice — once from
 * the plan the server held and once as a pending addition that had already been
 * applied.
 */
const { show: showToast } = useToast()

/**
 * jobFacts is what the server says about a plan's job, keyed by job id.
 *
 * Needed because a thread written before the failure record existed carries no
 * progress turn to say the job is over: the plan turn says `awaiting_review`
 * forever and a stored payload is never rewritten. Without asking the server, a
 * reloaded page offered Start on a job that had failed days earlier.
 */
const jobFacts = ref<Record<string, { state: string; error: string }>>({})

const stagedAdded = ref<string[]>([])
const stagedRemoved = ref<string[]>([])

/**
 * activePlan is the plan turn the dock should render, when there is one.
 *
 * The checkpoint is a decision the reader is being asked to make, so it takes the
 * composer's place: at that moment the composer is disabled, and a control that
 * accepts text and does nothing is worse than no control. A thread can hold more
 * than one plan — research further will add them — so this is the newest one that
 * is still awaiting review.
 */
const activePlan = computed(() => {
  for (let i = messages.value.length - 1; i >= 0; i--) {
    const message = messages.value[i]
    if (!message || message.kind !== 'research_plan' || !message.payload) continue
    if (planSpent(message.payload)) continue
    if (planEditable(message.payload)) return message
  }
  return null
})

/**
 * questionCollapsed folds the question header down to its title.
 *
 * Open by default: the question is what the report answers, and a reader arriving in a
 * thread needs to see it. Collapsed, the header still identifies the thread in one line,
 * which is what a reader re-reading a long report wants.
 */
const questionCollapsed = ref(false)

/**
 * pinnedQuestionIndex is the user turn the header shows, or -1.
 *
 * The **original** question, always: the first user turn in the thread. It used to follow
 * the newest research turn, so a follow-up replaced the question the whole thread exists to
 * answer — reading a continuation report, the header named the continuation's prompt and not
 * the investigation it belongs to. A thread is one question with follow-ups under it, so the
 * header names that question for the thread's whole life.
 *
 * The turn is not rendered in the transcript: the header above the scroll box already shows
 * it, and leaving both would print the same question twice. Later questions stay where they
 * were asked, because they are continuations rather than the thread's subject.
 */
const pinnedQuestionIndex = computed(() => {
  for (let i = 0; i < messages.value.length; i++) {
    if (messages.value[i]?.role === 'user') return i
  }
  // A thread with no question yet has nothing to pin; the composer is the only thing on
  // screen and the header would be empty.
  return -1
})

/**
 * pinnedQuestion is the question the thread exists to answer.
 *
 * Read from the turn rather than from the newest job's payload: a follow-up's question is a
 * different thing, and the header must not swap to it.
 */
const pinnedQuestion = computed(() => {
  const index = pinnedQuestionIndex.value
  if (index < 0) return ''
  return messages.value[index]?.content.trim() ?? ''
})

/**
 * transcriptAtTop and transcriptAtBottom are whether the transcript has more text above
 * or below the visible box.
 *
 * A fade is only a cue that text continues in that direction. At the edge itself the cue
 * would dim the very lines the reader just scrolled to, so each fade hides at its own end.
 */
const transcriptAtTop = ref(true)
const transcriptAtBottom = ref(true)

function onTranscriptEdge(edge: { atTop: boolean; atBottom: boolean }) {
  transcriptAtTop.value = edge.atTop
  transcriptAtBottom.value = edge.atBottom
}

/** isActivePlan reports whether a plan turn is the one the dock is editing. */
function isActivePlan(payload: ResearchTurnPayload): boolean {
  return activePlan.value?.payload?.job_id === payload.job_id
}

/**
 * PlanModificationEvent is what ResearchPlanCard emits.
 *
 * `thenApprove` is set by the card's Start button when something is staged: the
 * reader meant both, so the change is written and then approved. It is a
 * separate flag rather than a second event so the two exits cannot diverge.
 */
type PlanModificationEvent = {
  method: string
  addedSources: string[]
  /** Removals a surface may stage. The docked panel no longer produces one. */
  removedSources?: string[]
  instruction: string
  thenApprove?: boolean
}

onMounted(() => {
  void refreshConversations()
  void loadMethods()
  void startScreenSettled()
})

/**
 * startScreenSettled loads the empty state's own data — the example questions and the
 * corpus counts — and records that it finished.
 *
 * The empty state renders only once this has run (see `startReady`). Both values change
 * the height of what they sit in: the counter adds a line, and the pool replaces a
 * two-question fallback with three longer ones that wrap. Rendering the screen and then
 * filling it in moves everything below by tens of pixels, which is what the reader saw;
 * rendering it empty and then complete moves nothing.
 *
 * Failure counts as finished. A corpus that cannot be counted, or a request that fails,
 * leaves the fallback pair on screen — a complete screen, not a broken one.
 */
async function startScreenSettled() {
  try {
    await Promise.all([loadSuggestions(), loadCorpusCounts()])
  } finally {
    startReady.value = true
  }
}

/**
 * loadMethods fills the plan card's picker. A failure is silent: the card falls
 * back to showing the plan's own method, which is worse than a menu but not a
 * reason to break the page.
 */
async function loadMethods() {
  try {
    researchMethods.value = await listMethods()
  } catch {
    researchMethods.value = []
  }
}

/**
 * loadSuggestions fetches a fresh pick for the empty state.
 *
 * Called on mount and whenever a new chat starts, so the three bubbles differ between
 * sessions rather than being decided once per page load. A failure is silent by design —
 * `listSuggestions` returns an empty list and the view keeps its fixed copy.
 */
/**
 * corpusCounts is how much the library holds, for the new-session banner.
 *
 * Read from the facets endpoint the search page already uses, and narrowed to the two kinds
 * a reader asks about. Undefined until it loads and on failure: the banner is context, so a
 * missing count must not hold up the empty state.
 */
const corpusCounts = ref<{ documents: number; books: number; articles: number } | undefined>(undefined)

async function loadCorpusCounts() {
  try {
    const facets = await listFacets()
    const countOf = (kind: string) => facets.kinds.find((item) => item.kind === kind)?.count ?? 0
    corpusCounts.value = {
      documents: facets.counts.documents,
      books: countOf('book'),
      articles: countOf('article'),
    }
  } catch {
    // The banner stays absent rather than showing zeros: "0 works" over a full library is
    // worse than no line at all.
    corpusCounts.value = undefined
  }
}

async function loadSuggestions() {
  suggestions.value = await listSuggestions()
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

/**
 * sourcesOpen is the thread's one source list, as a modal.
 *
 * One state for two triggers — the dock above the composer and the count under the
 * pinned question — because they show the same list. Two panels meant the same works
 * appeared in two different shapes depending on which control the reader found.
 */
const sourcesOpen = ref(false)

const exporting = ref(false)

/**
 * runExport fetches the report in one format and hands the bytes to the browser.
 *
 * The href in the payload cannot be used directly: see `lib/export.ts` for why
 * an anchor cannot send the bearer token the API requires.
 */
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

/**
 * compileThread merges every report in this thread into one, in place.
 *
 * The server composes what is already written, so this is one request and no model
 * call. The result arrives as a report turn like any other, which means it can be read
 * and exported like one rather than living only in a download.
 */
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

/**
 * askClarification answers one question from the report's evidence.
 *
 * The server writes both turns, so this streams and then reloads rather than
 * trusting the events. Both get a local placeholder first: the request is a model
 * call, and a composer that cleared with nothing moving read as a dead button.
 */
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
          // The route opens the stream before it reads the report, so its refusals
          // arrive as events on a 200 rather than as a rejected request.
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

/**
 * Ask a research question from the same composer.
 *
 * The server writes the question as the user's turn, so the optimistic bubble is
 * not added on the happy path: a second copy would appear beside it on the first
 * reload, and the reload happens immediately. But a request that fails produces
 * no turn at all, so on failure the question is put back in the composer rather
 * than silently lost — a refused request used to leave the page exactly as it
 * was before the reader typed, which reads as "nothing happened".
 */
async function askResearch(text: string, followUpOf = '', method = '', works: string[] = [], focusOnly = false) {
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
  // Shown at once, because drafting the plan is a synchronous call that can
  // take half a minute. A blank page for that long is indistinguishable from a
  // click that did nothing. The reload that follows replaces this bubble with
  // the server's own copy of the question.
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
    // A reply while a plan is waiting to be read is an instruction to change it,
    // not a second question: the thread never grows two plans for one decision.
    //
    // `activePlan` is the authority here, not the stored payload. A plan turn's
    // payload says `awaiting_review` forever — nothing rewrites it after approval —
    // so matching on it treated a FINISHED plan as pending and sent the reply to the
    // edit endpoint, which answered "only a plan awaiting review can be changed".
    // That is the error a reader got for asking a follow-up question on a
    // completed report.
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
    // Always sent, even when empty: the server then opens a thread for the job,
    // so the plan has somewhere to appear in this chat. A follow-up names its parent
    // instead, and the server continues that report's thread with no checkpoint.
    const job = await createResearch(question, method, conversationId.value, followUpOf, works, focusOnly)
    researchJobId.value = job.id
    researchState.value = job.state
    researchFinished.value = 0
    researchTotal.value = job.plan?.sub_questions?.length ?? 0
    if (!conversationId.value && job.conversation_id) {
      conversationId.value = job.conversation_id
      // Put the thread in the URL, so a reload lands on this conversation
      // instead of starting a fresh one with the job stranded in another.
      void router.replace({ path: '/', query: { conversation_id: conversationId.value } })
    }
    await refreshConversations()
    await followResearch(job.id)
  } catch (err) {
    raise(err, 'The research job could not be started.')
    // The optimistic bubble goes with the failure. The server stored no turn, so leaving it
    // would show a question in the thread that has no plan behind it — and, because a thread
    // with any message is no longer a new session, it also swapped the start screen for the
    // composer dock and put the reader's words in a different box from the one they typed in.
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

/**
 * startResearch approves the plan the reader just read. Approval is the only
 * way a job begins reading the corpus, so this button is the decision the
 * checkpoint exists for.
 */
async function startResearch(jobId: string, total = 0) {
  if (!jobId || streaming.value) {
    return
  }
  researchStatusError.value = ''
  streaming.value = true
  researchState.value = 'harvesting'
  researchFinished.value = 0
  researchTotal.value = total
  try {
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

/**
 * applyPlanChange writes what the reader staged in the Modify plan section.
 *
 * The card sends a diff, not a plan, because the turn payload omits each
 * sub-question's `queries` and the server's validator requires them. So the diff
 * is applied to the stored plan — fetched from `GET /v1/research/{id}`, which
 * has the queries — and the result is written with the revision that read it.
 *
 * `thenApprove` is the "Start research with unsaved changes" path: apply, then
 * approve, so a reader who added a source and pressed Start is neither refused
 * nor silently stripped of the change.
 */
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
  try {
    const current = await getResearch(jobId)
    // The plan's size is known before the edit lands, so the step bar shows the run's
    // real length rather than an indeterminate sweep while the change is applied.
    researchTotal.value = current.plan?.sub_questions?.length ?? researchTotal.value
    const staged = applyDiff(current, change)
    if (change.instruction.trim() !== '') {
      // The instruction is prose, so only the model can act on it. It goes
      // through the edit endpoint, which also carries the method.
      const { job } = await editResearch(jobId, change.instruction, change.method)
      researchState.value = job.state
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
    } else if (staged !== null) {
      // A method or source change is a fact, so it is written directly rather
      // than described to the model, which may or may not honour it.
      const job = await savePlan(jobId, current.plan_revision ?? 1, staged)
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
    if (change.thenApprove) {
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

/**
 * applyDiff applies the card's staged source and method changes to a stored plan.
 *
 * Sources are concepts with `kind: "work"`, which is the shape the server
 * already uses to scope a harvest to a work. Adding one appends a concept with
 * the corpus title; removing one drops its concept and every relation naming it,
 * because a relation to a missing endpoint is discarded by the validator anyway
 * and dropping it here keeps the result predictable.
 *
 * A change that names no source returns null: there is nothing to write, and
 * writing an identical plan would bump the revision for no reason.
 */
function applyDiff(job: ResearchJob, change: PlanModificationEvent): ResearchPlan | null {
  const plan: ResearchPlan = {
    version: job.plan.version,
    method: change.method !== '' ? change.method : job.plan.method,
    sub_questions: job.plan.sub_questions ?? [],
    concepts: [...(job.plan.concepts ?? [])],
    relations: [...(job.plan.relations ?? [])],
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
      // Recorded on the plan, not in the page. Whether a work may be removed has
      // to survive a reload, and local state does not: after a refresh every work
      // looked planner-chosen, so a reader who had added one saw it described as
      // "from the plan".
      added_by_reader: true,
    } as ResearchPlan['concepts'][number])
  }
  const changed =
    change.method !== '' || gone.size > 0 || change.addedSources.length > 0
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

/** searchPlanSources finds corpus works for the Sources control. */
async function searchPlanSources(query: string) {
  if (query.trim() === '') {
    sourceResults.value = []
    return
  }
  sourceSearching.value = true
  try {
    sourceResults.value = await searchSources(query)
  } catch (err) {
    sourceResults.value = []
    raise(err, 'The library could not be searched.')
  } finally {
    sourceSearching.value = false
  }
}

/**
 * composerDraft is the text to put back in the composer after a failed request,
 * with a counter so the same text restores twice.
 *
 * The composer clears itself on submit, and a refused research request stores no
 * turn, so without this the reader's words were simply gone: the page looked
 * exactly as it did before they typed, which reads as a broken button rather
 * than a refusal.
 */
const composerDraft = ref<{ text: string; seq: number }>({ text: '', seq: 0 })

// The resting height, and it is a view ref rather than CSS so a drag survives the start
// screen re-rendering around the composer.
const startPromptHeight = ref(131)

// The dock composer's own height. Separate from the start screen's: they are different
// screens, and a reader who grew one should not find the other changed. 64 is the grip's
// own floor, so the resting size and the smallest a drag can make it agree.
const dockPromptHeight = ref(64)

function restoreComposer(text: string) {
  composerDraft.value = { text, seq: composerDraft.value.seq + 1 }
}

/**
 * reportCount is how many reports this thread holds.
 *
 * A thread can carry several once research further exists, so the hint says "a
 * follow-up" rather than "the follow-up". A compiled report is not a turn of its own:
 * it is made of the other reports, so counting it would offer to compile a compile.
 */
const reportCount = computed(
  () =>
    messages.value.filter(
      (message) => message.kind === 'research_report' && message.payload?.compiled !== true,
    ).length,
)

/**
 * compileState is how many reports a compile would merge here, or zero.
 *
 * Zero when the newest report turn is already a compile of every other turn: pressing
 * the action again would append a copy of a document that says the same thing. This is
 * the same rule the server applies, so the button and the endpoint agree.
 */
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

/**
 * openJobState is the live state of the thread's newest plan job, or empty.
 *
 * `researchState` only knows a job this page started following. A reloaded thread
 * has an empty one, so a job that is actually still reading looked like nothing at
 * all: the composer was enabled and the hint offered a blank page while the engine
 * was working. The server's answer for the plan's job fills that gap, which is the
 * same lookup that stops a stopped job offering Start.
 */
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

/**
 * composerHint is what an empty composer says about where the thread stands.
 *
 * "What would you like to know?" was the only hint, including after a full report
 * had been written, so a finished investigation and a blank page looked identical
 * at the point where the reader acts. The hint now names the state: still working,
 * a report to follow up on, a job that stopped, or nothing yet.
 *
 * The wording stays honest about what a follow-up is. There is no Clarification
 * action yet (F10), so a question after a report starts another research turn in
 * this thread; the hint says "ask a follow-up" without implying a cheap answer.
 *
 * The awaiting-review case is absent on purpose: the plan panel replaces the
 * composer then, so this hint is never rendered for it.
 */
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
    return 'Ask a follow-up in this thread — it will plan a new research turn.'
  }
  if (hasStoppedPlan.value) {
    return 'Ask the question again to start a fresh research plan.'
  }
  return 'What would you like to know?'
})

/**
 * latestReportJobId is the job whose report the follow-up panel continues.
 *
 * The newest report turn wins. A failed follow-up writes its failure above the
 * report, so the panel still points at the last report a reader actually has.
 */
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

/** stillOpen are the gaps the report itself named, offered as one-tap aims. */
const stillOpen = computed(() => followUpReport.value?.open_questions ?? [])

/**
 * tickCapClarify is how many gaps a clarification may take.
 *
 * A clarification answers one gap in one model call. Four gaps is a research
 * question wearing a follow-up's clothes, so the cap is the honest boundary.
 */
const tickCapClarify = 3

/** aims are the still-open questions the reader added, which travel in the question. */
const aims = ref<string[]>([])

/**
 * questionText appends the aims to what the reader typed.
 *
 * The request still carries one question string: the server has no field for a list
 * of gaps, and a reader who added two has asked one question that names both.
 */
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

/**
 * focusOnly is the panel's scope switch: on, only the listed works are searched; off,
 * they are read as well as the corpus.
 */
const focusOnly = ref(false)

/**
 * comparePair is the two cited works the next research turn will set beside each other,
 * by document id.
 *
 * A parameter of the turn, not an action: the reader picks from two dropdowns, types
 * what they want asked, and sends it with the composer like any other question. The old
 * Compare button started a job of its own from a pair the reader had not yet asked
 * anything about.
 */
const comparePair = ref<{ leftId: string; rightId: string }>({ leftId: '', rightId: '' })

watch(
  followUpReport,
  (report) => {
    // A new report resets what the panel aims at: the previous turn's choices do not
    // describe this one. The method is inherited from the report, which is what makes
    // the inheritance visible rather than assumed.
    inheritedMethod.value = report?.method ?? ''
    aims.value = []
    focusWorks.value = []
    focusOnly.value = false
    comparePair.value = { leftId: '', rightId: '' }
  },
  { immediate: true },
)

/**
 * addFocusWork pins a work to the follow-up.
 *
 * Adding one switches the action to Research further: a clarification reads only the
 * report's own works, and a control that is silently ignored is worse than one that
 * changes the action.
 */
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

/** followUpSources is the title search behind the panel's work picker. */
const followUpSources = ref<SourceOption[]>([])

async function searchFollowUpSources(query: string) {
  followUpSources.value = await searchSources(query).catch(() => [])
}

/**
 * actionPill is the shape every action in the composer row shares.
 *
 * Height is not in here: the segmented control's halves fill their 28px container
 * (`h-full`), while the standalone compile button sets `h-7` itself. Putting one of those
 * in the shared constant would make the other wrong.
 */
const actionPill = 'inline-flex shrink-0 items-center whitespace-nowrap px-3 text-sm transition-colors'

/**
 * actionClass is the fill of the two follow-up actions.
 *
 * These are a SELECT, not two actions: clicking one chooses what the next submit does.
 * So the pair reads as one control with a filled side, not two white buttons that both
 * look pressable-and-done.
 */
function actionClass(selected: boolean): string {
  return selected
    ? 'bg-primary text-primary-foreground hover:bg-primary/90'
    : 'text-muted-foreground hover:bg-muted hover:text-foreground'
}

/**
 * raise shows a failure as a toast rather than a paragraph.
 *
 * Every research failure used to land in an inline paragraph, which scrolled away
 * with the thread and was easy to miss after a long report. The sentence comes from
 * noticeFor, so it is always prose with a full stop, and the raw cause is behind the
 * toast's disclosure.
 */
function raise(err: unknown, fallback: string) {
  const notice = noticeFor(err, fallback)
  showToast({ message: notice.message, detail: notice.detail })
}

/**
 * planSpent reports whether a plan's checkpoint has already been passed.
 *
 * A report in the same thread for the same job is proof: the plan was approved
 * and the job ran. This survives a reload without a new endpoint, and it is the
 * only client-side signal that does — the stored turn's payload says
 * "awaiting_review" forever, because nothing rewrites a message payload.
 */
function planSpent(payload: ResearchTurnPayload): boolean {
  const jobId = payload.job_id
  if (!jobId) {
    return false
  }
  return messages.value.some(
    (message) => message.kind === 'research_report' && message.payload?.job_id === jobId,
  )
}

/**
 * planEditable is whether the checkpoint's controls still act.
 *
 * The stored payload always says awaiting_review, so binding to it left Start
 * and Change live after approval — clicking them returned a 409 that surfaced as
 * an error banner, which reads as a broken button. The live job state is
 * authoritative while this page is open; the report-in-thread check above
 * covers a reload.
 */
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

/**
 * planStopped reports whether this plan's job gave up before producing a report.
 *
 * The engine writes a progress turn carrying the reason when it gives up, and that
 * turn is the only durable record: a job row is not re-fetched for old threads, so
 * without this a reloaded thread offered Start on a job that had already died and
 * the click came back as "the job is not in a state that allows this". That read as
 * a broken button, because the page had no way to know the job was over.
 */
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

/**
 * planKnown reports the server's view of a plan's job, when the page has asked.
 *
 * Empty string means "not asked yet", which is different from "not stopped": the
 * card stays optimistic only until the answer arrives.
 */
function planKnown(jobId: string): string {
  return jobFacts.value[jobId]?.state ?? ''
}

/**
 * settlePlans asks the server about every plan whose outcome the thread does not
 * already record.
 *
 * One request per unrecorded job, and only for the newest plan: older plans in a
 * long thread are settled by the report or failure turn that followed them. The
 * call is fire-and-forget so a slow lookup never holds up the transcript.
 */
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
      // A job that is still running has to be followed, not just recorded.
      //
      // followResearch was only ever started by the page that approved the job. A
      // reload therefore dropped the connection for good: the plan card showed the
      // live state, and the report the engine later wrote never appeared, because
      // nothing was waiting for it. This is the reattach.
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

/**
 * runningResearchState is a state where the engine still owns the job.
 *
 * Separate from terminalResearchState, which also counts `awaiting_review`: that is
 * a pause for the reader, not work in progress, so it must not start a follower.
 */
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

/**
 * showResearchStatus is whether the thread has a job worth narrating.
 *
 * A failed or cancelled job keeps its line, because the reason it stopped is
 * the most useful thing on the page. A job that is done does not: its report is
 * in the thread, and "Done." under it is noise.
 */
const showResearchStatus = computed(() => {
  // A transient edit line wins: it is the work happening right now, and the job
  // state behind it is stale until the edit returns.
  if (researchStatus.value !== '') {
    return true
  }
  if (researchState.value === '') {
    return false
  }
  return researchState.value !== 'done'
})

/**
 * followResearch keeps the thread current until the job needs a decision or
 * finishes.
 *
 * It reads the job's event stream, which is what makes progress visible: the
 * stream reports each state change and each sub-question that finishes. The
 * thread is reloaded only when a turn is actually written — on a state change,
 * and on the last one — because reloading on a timer replaced the whole
 * transcript every two seconds and made the page flicker.
 *
 * The stream can drop without the job ending, so a slow poll runs alongside it
 * as the backstop. It is deliberately the slower of the two: the stream is the
 * signal, the poll only proves the job is still moving.
 */
async function followResearch(jobId: string) {
  const controller = new AbortController()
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

  async function finish() {
    if (settled) {
      return
    }
    settled = true
    controller.abort()
    // The step line describes work in progress. Leaving it set made the last
    // thing the researcher said look like a permanent line in the thread —
    // "Finished reading the corpus." sitting there under the report, reading as a
    // status that never resolves. The status component itself disappears once the
    // job is done; this clears the text too, so a later job cannot inherit it.
    researchCurrent.value = ''
    await reload()
    // Nothing to switch back to: research is the only path, and the composer
    // re-enables on its own once the job is no longer running.
  }

  const stream = followResearchEvents(
    jobId,
    (ev) => {
      if (ev.event === 'status') {
        if (typeof ev.data.state === 'string' && ev.data.state !== researchState.value) {
          researchState.value = ev.data.state
          void reload()
        }
        // `error_message` is the sentence; `error` is the redacted detail. The
        // status line is read, so it takes the sentence and never the engine text.
        const sentence =
          typeof ev.data.error_message === 'string' ? ev.data.error_message : ev.data.error
        if (typeof sentence === 'string' && sentence !== '') {
          researchStatusError.value = sentence
        }
        return
      }
      if (ev.event === 'progress') {
        researchState.value = 'harvesting'
        // Only a finished sub-question advances the counter. A step event — a
        // search starting, a shortlist being chosen — also carries `text`, but it
        // is work in progress, and counting it made "2 of 5 questions" reach 5
        // before a single question had finished.
        if (typeof ev.data.phase === 'string') {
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
      void loadConversation(id)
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

/**
 * composerLocked is whether the composer should refuse input.
 *
 * A research question cannot be typed while one is already running: there is
 * nowhere for it to go. A composer that accepts text and then does nothing is
 * the confusing part, so it is disabled outright between `planning` and `done`,
 * including while a plan waits for review — the plan is the decision at that
 * point, and the Modify plan section is how to change it.
 *
 * It re-enables when the report lands, which is when a follow-up becomes
 * meaningful. F10 adds the two follow-up actions; until then a new question
 * simply starts a new research turn in the thread.
 */
const composerLocked = computed(() => {
  if (streaming.value) {
    return true
  }
  // openJobState rather than researchState: after a reload the live state is empty,
  // and a job that is still reading left the composer enabled for a question that
  // would be refused.
  switch (openJobState.value) {
    case 'planning':
    case 'awaiting_review':
    case 'harvesting':
    case 'writing':
    case 'reviewing':
      return true
    default:
      return false
  }
})

function onSubmit(payload: { text: string }) {
  if (streaming.value) {
    stop()
    return
  }
  // A running clarification is a model call, and the submit button says "Stop" while
  // it runs. Stopping it removes the placeholders it added and puts the words back.
  if (clarifying.value) {
    clarifyAbort?.abort()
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
  // After a report the panel decides what the question is: a clarification answers
  // from the report's evidence, research further plans a new turn with no checkpoint.
  // Before a report there is only one question to ask. Ticked gaps are appended to the
  // one question string, so the server's contract is unchanged.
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
  // A comparison is a parameter of this turn: the pair scopes the search to those two
  // works and the compare-sources method tells the writer to set them beside each other.
  // It is never mixed with the added works, because the two describe different scopes.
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

/**
 * Every source cited anywhere in this conversation, one row per document.
 *
 * The dock grows as the reader asks more questions, but a book cited by three
 * answers must not appear three times: the key is the document, and the first
 * citation of it is kept so its number stays stable while the reader scans.
 */
/**
 * The conversation's cited works, deduplicated by document.
 *
 * Citation numbers are per answer: `n` is the passage number within one answer's
 * context, so the same work can be `[3]` in one answer and `[7]` in the next.
 * They are therefore never renumbered to a conversation-wide sequence — a list
 * numbered 1..n invites the reader to match marker `[4]` in the prose to entry 4,
 * and that entry is a different work whenever the answer cited fewer passages or
 * the conversation holds more than one answer. The dock is a list of works, not
 * an index of markers, so it shows no numbers at all.
 */
/**
 * conversationSources is every citation the thread has made, for the dock.
 *
 * It used to keep only the first citation per document, which undid the dock's
 * whole purpose: `citedWorks` groups by work and lists each passage's number, but
 * it was handed one citation per work, so a book cited from nine passages showed
 * a single [n]. Grouping belongs in `citedWorks`; this only flattens the
 * messages.
 */
const conversationSources = computed(() => {
  const out: CitationPayload[] = []
  for (const message of messages.value) {
    out.push(...message.citations)
  }
  return out
})

/**
 * compareTitles are the chosen works, in order, and empty when no pair is set.
 *
 * By title rather than id because that is what the request carries: the server scopes a
 * turn to focus works by title, and a work with no title is not one a comparison can
 * name. Resolved from the thread's own citations, so the title is the one the reader saw.
 */
const compareTitles = computed(() =>
  [comparePair.value.leftId, comparePair.value.rightId]
    .map((id) => conversationSources.value.find((source) => String(source.document_id) === id)?.title?.trim() ?? '')
    .filter((title) => title !== ''),
)

/**
 * compareIncomplete is one side chosen and not the other.
 *
 * A turn with one work chosen is not a comparison, and sending it would ask research
 * further to compare a work with nothing. The composer refuses to send while this is
 * true rather than silently dropping the pick.
 */
const compareIncomplete = computed(() => compareTitles.value.length === 1)

/**
 * A complete pair is a research turn, never a clarification.
 *
 * A clarification reads only the report's own works; a comparison is a new search of the
 * two works the reader chose. Choosing the pair therefore switches the action, the same
 * way adding an aim work does, rather than leaving a setting that the selected action
 * would silently ignore.
 */
watch(compareTitles, (titles) => {
  if (titles.length === 2) {
    followUpAction.value = 'further'
  }
})

/**
 * comparing is whether a pair is set, which makes the turn a comparison.
 *
 * The clarification is disabled while it is true: a clarification answers from the
 * report and never searches the pair, so allowing it would silently discard the two works
 * the reader had just chosen.
 */
const comparing = computed(() => compareTitles.value.length === 2)

/**
 * submitLabel names what the submit will do, because the segmented control beside it
 * chooses the action. It names the armed action rather than both, and the button has a
 * fixed width, so switching changes the word without changing the layout.
 */
const submitLabel = computed(() => {
  if (streaming.value || clarifying.value) {
    return 'Stop'
  }
  if (latestReportJobId.value === '') {
    return 'Ask'
  }
  return followUpAction.value === 'clarify' ? 'Clarify' : 'Research'
})

/** clarifyTooltip says what the action does, or why it is unavailable right now. */
const clarifyTooltip = computed(() =>
  comparing.value
    ? 'A comparison is a new research turn, not a clarification. Clear the pickers to answer from the report.'
    : 'Answers from the report and its cited works, in one model call. Creates no new research.',
)

/**
 * answerError turns a stream's error field into a sentence.
 *
 * The stream sends a code, not prose, so the common case has a sentence of its
 * own rather than the word "failed". Anything else is passed through, because it
 * came from `noticeFor` on the way in.
 */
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
  <div class="flex min-h-0 flex-1">
    <!-- A rail: the toggle stays visible whether the panel is open or shut, so
         there is always a way back. -->
    <div class="flex w-9 shrink-0 flex-col items-center gap-1 border-r py-2">
      <button
        type="button"
        class="hover:bg-muted rounded-md p-1.5"
        :aria-label="leftCollapsed ? 'Show conversations' : 'Hide conversations'"
        :aria-expanded="!leftCollapsed"
        @click="leftCollapsed = !leftCollapsed"
      >
        <PanelLeftOpenIcon v-if="leftCollapsed" aria-hidden="true" class="size-4" />
        <PanelLeftCloseIcon v-else aria-hidden="true" class="size-4" />
      </button>
    </div>

    <aside
      v-if="!leftCollapsed"
      aria-label="Conversations"
      class="bg-sidebar text-sidebar-foreground flex min-h-0 flex-col gap-3 border-r p-3"
      :style="{ width: `${sideWidth('left')}px` }"
    >
      <Button type="button" variant="secondary" class="w-full justify-start rounded-full" @click="startNew">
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
          <button
            type="button"
            class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm"
            :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
            @click="chooseConversation(item.id)"
          >
            {{ conversationLabel(item) }}
          </button>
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
              @click.stop="removeChat(item.id)"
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
              <button
                type="button"
                class="hover:bg-sidebar-accent w-full truncate rounded-md py-1.5 pr-16 pl-2 text-left text-sm opacity-70"
                :class="item.id === conversationId ? 'bg-sidebar-accent' : ''"
                @click="chooseConversation(item.id)"
              >
                {{ conversationLabel(item) }}
              </button>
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
                  @click.stop="removeChat(item.id)"
                >
                  <Trash2Icon class="size-4" />
                </button>
              </div>
            </div>
          </div>
        </CollapsibleContent>
      </Collapsible>
    </aside>
    <PanelResizer
      v-if="!leftCollapsed"
      side="left"
      :width="sideWidth('left')"
      @resize="(w) => setWidth('left', w)"
      @resize-end="(w) => setWidth('left', w)"
    />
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
        :collapsed="questionCollapsed"
        @update:collapsed="questionCollapsed = $event"
        @show-sources="sourcesOpen = true"
      />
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
          <TranscriptEdges @edge="onTranscriptEdge" />
          <!-- The empty state is outside ConversationContent's reading measure: its three
               bubbles span 150% of that width (max-w-6xl is 72rem against the transcript's
               48rem), so they need their own wider container rather than max-w-3xl.

               Rendered only once its own data has arrived. It used to render first with
               the fallback pair and fill in afterwards, which grew the example row from
               80px to 103px on a wide window and to 218px on a narrow one, moving the
               composer and everything below it while the reader watched. -->
          <div v-if="messages.length === 0 && startReady" class="mx-auto w-full max-w-6xl px-4 py-10">
            <NewResearchSession :suggestions="suggestions" :counts="corpusCounts" @ask="askResearch">
              <template #prompt>
                <!-- The same composer as the dock, so text, restore-after-failure and the
                     disabled states behave identically; only its placement and its submit
                     label differ. It is mounted only on the empty state, so the two never
                     exist at once and cannot share a draft. -->
                <PromptInput :draft="composerDraft" @submit="onSubmit">
                  <PromptInputTextarea
                    :disabled="composerLocked"
                    placeholder="Enter your research query or inquiry to begin the session..."
                    class="field-sizing-fixed max-h-none flex-none resize-none px-5 pt-4 pb-0"
                    :style="{ height: `${startPromptHeight}px` }"
                  />
                  <!-- One stripe spanning the box's full width, carrying the action. It
                       is a shade off the field's colour with a top border, so the typed
                       area and the action read as two bands of one box rather than a
                       field with a floating button on it. The field's own bottom padding
                       is dropped so the stripe reaches the rounded corners. -->
                  <PromptInputFooter class="bg-muted border-border relative justify-end border-t px-3 py-2">
                    <!-- The grip sits in the field's bottom-right corner, flush with the
                         border: it is about resizing the field, so it belongs to that area
                         rather than to the action row. `bottom-full` pins the button's
                         lower edge to the stripe's top border; the negative offsets cancel
                         the button's own centring (the 16px glyph inside a 28px hit area)
                         so the drawn strokes, not just the hit box, reach the corner. -->
                    <span class="absolute bottom-full -right-2 -mb-[5px]">
                      <ComposerGrip v-model:height="startPromptHeight" />
                    </span>
                    <button
                      type="submit"
                      class="bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50 font-display inline-flex items-center gap-2 rounded-md px-5 py-1.5 text-sm"
                      :disabled="composerLocked"
                      data-testid="start-research"
                    >
                      Start research
                      <CornerDownLeftIcon aria-hidden="true" class="size-4 shrink-0" />
                    </button>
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
                    :sub-questions="message.payload.sub_questions ?? []"
                    :concepts="message.payload.concepts ?? []"
                    :works="message.payload.works ?? []"
                    :scoped="message.payload.scoped ?? false"
                    :expected="message.payload.expect ?? []"
                    :relations="message.payload.relations ?? []"
                    :spent="planSpent(message.payload)"
                    :failed="planStopped(message.payload)"
                    :pending-added="isActivePlan(message.payload) ? stagedAdded : []"
                    :pending-removed="isActivePlan(message.payload) ? stagedRemoved : []"
                  />
                  <ResearchReportMessage
                    v-else-if="message.kind === 'research_report' && message.payload"
                    :payload="message.payload"
                    :citations="message.citations"
                    :content="message.content"
                    @open="openSource"
                    @copy="copyAnswer(message.content, message.citations)"
                    @export="(kind) => runExport(message.payload!, kind)"
                  />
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
           the examples instead, and two live prompt boxes would be two places to type. -->
      <div
        v-if="messages.length > 0"
        class="relative z-20 mx-auto w-full max-w-3xl shrink-0 px-4 pb-4"
        data-testid="composer-dock"
      >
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
          :error="researchStatusError"
          class="mb-2"
        />
        <!-- The plan checkpoint replaces the composer while a plan awaits review.
             The prompt input is disabled then, so it was a control that accepted
             text and did nothing; this puts the actual next action where the
             reader already looks, and it stays on screen while a long plan or
             report above it is scrolled. -->
        <ResearchModifyPlan
          v-if="activePlan"
          :method="activePlan.payload?.method ?? ''"
          :methods="researchMethods"
          :concepts="activePlan.payload?.concepts ?? []"
          :sub-questions="activePlan.payload?.sub_questions ?? []"
          :works="activePlan.payload?.works ?? []"
          :suggestions="activePlan.payload?.expect ?? []"
          :busy="streaming"
          :source-results="sourceResults"
          :source-searching="sourceSearching"
          @start="startResearch(activePlan.payload!.job_id, (activePlan.payload?.sub_questions ?? []).length)"
          @modify="(change) => applyPlanChange(activePlan!.payload!.job_id, change)"
          @search-sources="searchPlanSources"
        />
        <!-- The continue panel takes the row the plan editor uses, above the prompt, so
             the composer area has the same shape in both modes: the decision the reader
             makes before typing, then the text box. The source list is reached from the
             pinned question alone. -->
        <template v-else>
          <!-- The follow-up panel. It continues a finished report, so what it holds is
               what the next turn inherits and what it aims at — not an edit of the plan
               that produced the report. Collapsed by default: it sits under a long
               report, and the reader's first act is usually to read. -->
          <FollowUpPanel
            v-if="latestReportJobId !== ''"
            class="mb-2"
            :open-questions="stillOpen"
            :citations="conversationSources"
            :methods="researchMethods"
            :method="inheritedMethod"
            :focus-works="focusWorks"
            :focus-only="focusOnly"
            :compare-ids="comparePair"
            :source-results="followUpSources"
            :busy="clarifying || streaming"
            :aim-limit="followUpAction === 'clarify' ? tickCapClarify : 99"
            @update:method="inheritedMethod = $event"
            @update:aims="aims = $event"
            @add-work="addFocusWork"
            @remove-work="removeFocusWork"
            @search-works="searchFollowUpSources"
            @update:compare="comparePair = $event"
            @update:focus-only="focusOnly = $event"
          />
          <PromptInput
            :draft="composerDraft"
            @submit="onSubmit"
          >
            <!-- min-h-12 rather than the component's min-h-16: the action row no longer
                 carries a hint line under the buttons, so the panel is shorter overall
                 instead of that space reappearing as an empty band in the prompt.
                 The height is a ref so the grip can change it, and `flex-none` is what
                 lets an explicit height win over the base `flex-1`. -->
            <PromptInputTextarea
              :disabled="composerLocked"
              :placeholder="composerHint"
              class="field-sizing-fixed max-h-none flex-none resize-none"
              :style="{ height: `${dockPromptHeight}px` }"
            />
            <!-- justify-between until there is an action row to sit opposite the button; with
                 one child it would leave the submit at the composer's left edge. -->
            <PromptInputFooter :class="['relative', latestReportJobId === '' ? 'justify-end' : '']">
              <!-- The grip sits in the field's bottom-right corner, the same place it holds
                   on the start screen: `bottom-full` pins its lower edge to this row's top,
                   which is the field's bottom border. -->
              <span class="absolute bottom-full -right-2 -mb-[5px]">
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
                  <div class="divide-border border-border bg-background grid h-7 w-[25rem] shrink-0 grid-cols-2 divide-x overflow-hidden rounded-full border" role="radiogroup" aria-label="Follow-up action">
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
                size="sm"
                class="bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50 font-display inline-flex h-7 w-[12.5rem] shrink-0 items-center justify-center gap-2 rounded-full pl-5 pr-4 text-sm"
              /></PromptInputFooter>
          </PromptInput>
        </template>
      </div>
    </section>
    <!-- The thread's one source list, opened by the button under the pinned question. -->
    <SourcesModal
      :citations="conversationSources"
      :open="sourcesOpen"
      @update:open="sourcesOpen = $event"
      @open-source="openSource"
    />
    <PanelResizer
      v-if="sourceOpen"
      side="right"
      :width="sideWidth('right')"
      @resize="(w) => setWidth('right', w)"
      @resize-end="(w) => setWidth('right', w)"
    />
    <aside
      v-if="sourceOpen"
      aria-label="Source"
      class="bg-background fixed inset-y-0 right-0 z-40 flex w-full max-w-md min-h-0 flex-col border-l shadow-xl lg:static lg:inset-auto lg:z-auto lg:max-w-none lg:shrink-0 lg:shadow-none"
      :style="{ width: `min(${sideWidth('right')}px, 100vw)` }"
    >
      <div class="flex items-center justify-between gap-2 border-b px-4 py-2">
        <p class="text-sm font-medium">Source</p>
      </div>
      <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 py-3">
        <ReaderPanel
          :document-id="location!.documentId"
          :chunk-id="location!.chunkId"
          :section-path="location!.sectionPath"
          :char-start="location!.charStart"
          :char-end="location!.charEnd"
          :start-ms="location!.startMs"
        />
      </div>
    </aside>
    <!-- The rail sits at the window's outer edge, mirroring the conversations
         rail on the left. The toggle is outside the pane, so it survives the
         pane being closed. -->
    <div class="flex w-9 shrink-0 flex-col items-center gap-1 border-l py-2">
      <button
        type="button"
        class="hover:bg-muted rounded-md p-1.5 disabled:opacity-40"
        :aria-label="sourceOpen ? 'Hide source panel' : 'Show source panel'"
        :aria-expanded="sourceOpen"
        :disabled="location === null"
        :title="location === null ? 'Open a citation to see its source' : undefined"
        @click="toggleSourcePanel"
      >
        <PanelRightOpenIcon v-if="!sourceOpen" aria-hidden="true" class="size-4" />
        <PanelRightCloseIcon v-else aria-hidden="true" class="size-4" />
      </button>
    </div>
  </div>
</template>
