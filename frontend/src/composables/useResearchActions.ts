import { nextTick, ref, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { APIError, type ResearchTurnPayload } from '@/lib/api'
import {
  approveResearch,
  clarifyResearch,
  compileResearch,
  createResearch,
  editResearch,
  getResearch,
  planningStatus,
  savePlan,
  clearResearchCheckpoint,
  type ResearchJob,
} from '@/lib/research'
import { planningStatusText } from '@/lib/research-narration'
import { resetFlavourHistory } from '@/lib/research-flavour'
import { applyPlanDiff as applyDiff, type PlanModificationEvent } from '@/lib/plan-diff'
import { downloadExport, exportURL, type ExportKind } from '@/lib/export'
import type { useResearchRun } from '@/composables/useResearchRun'

type Run = Pick<
  ReturnType<typeof useResearchRun>,
  | 'researchState'
  | 'researchJobId'
  | 'researchStatus'
  | 'researchStatusError'
  | 'researchFinished'
  | 'researchTotal'
  | 'researchDoneSubs'
  | 'researchFacts'
  | 'researchReviewRounds'
  | 'researchStartedAt'
  | 'researchQuestion'
  | 'startedQuestions'
  | 'enterRunningResearch'
>

export type ResearchActionsDeps = {
  messages: Ref<ChatMessage[]>
  conversationId: Ref<string>
  streaming: Ref<boolean>
  clarifying: Ref<boolean>
  planningStatusLines: Ref<string[]>
  planningStatusPending: Ref<boolean>
  submittedMethod: Ref<string>
  liveJobId: Ref<string>
  activePlan: Ref<ChatMessage | null>
  researchMethods: Ref<{ name: string; needs_range?: boolean; works_mode?: string }[]>
  scopeMethod: Ref<string>
  scopeKindsOn: Ref<string[]>
  scopeNewsMode: Ref<'all' | 'only' | 'exclude'>
  scopeAllTime: Ref<boolean>
  scopeFrom: Ref<string>
  scopeTo: Ref<string>
  scopeWorks: Ref<string[]>
  scopeFocusOnly: Ref<boolean>
  journalismCount: Ref<number>
  stagedAdded: Ref<string[]>
  stagedRemoved: Ref<string[]>
  planStagedExcluded: Ref<string[]>
  latestReportJobId: Ref<string>
  usableFlavourLines: (lines: string[] | undefined) => string[]
  run: Run
  router: { replace: (to: { path: string; query: Record<string, string> }) => unknown | Promise<unknown> }
  loadConversation: (id: string, options?: { force?: boolean }) => Promise<void>
  refreshConversations: () => Promise<void>
  collapseSidePanels: () => void
  raise: (err: unknown, fallback: string) => void
  restoreComposer: (text: string) => void
  clearPlanStage: (jobId: string) => void
  startPlanFinishing: () => void
  turnRevealKeys: () => Set<string>
  suppressExistingTurnReveals: (keys?: Set<string>) => void
  openResumeChoice: (jobId: string, job: ResearchJob) => Promise<'resume' | 'fresh' | null>
  followResearch: (jobId: string, preExistingTurnKeys?: Set<string>) => Promise<void>
  setLoadingThread: (loading: boolean) => void
  setClarifyAbort: (controller: AbortController | null) => void
}

export function useResearchActions(deps: ResearchActionsDeps) {
  const {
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
    run,
    router,
    loadConversation,
    refreshConversations,
    collapseSidePanels,
    raise,
    restoreComposer,
    clearPlanStage,
    startPlanFinishing,
    turnRevealKeys,
    suppressExistingTurnReveals,
    openResumeChoice,
    followResearch,
    setLoadingThread,
    setClarifyAbort,
  } = deps

  const {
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
  } = run

  const exporting = ref(false)
  const compiling = ref(false)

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
    setClarifyAbort(controller)
    const askedId = `pending-${Date.now()}`
    const answerId = `${askedId}-answer`
    messages.value.push(
      { id: askedId, role: 'user', content: question, citations: [], warning: '', error: '', phase: '', streaming: false, pending: true },
      { id: answerId, role: 'assistant', content: '', citations: [], warning: '', error: '', phase: '', streaming: true, pending: true },
    )
    let refusal: unknown = null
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
    setClarifyAbort(null)
    if (conversationId.value) {
      setLoadingThread(true)
      await loadConversation(conversationId.value, { force: true })
      suppressExistingTurnReveals()
      await nextTick()
      setLoadingThread(false)
    }
    if (!stored) {
      messages.value = messages.value.filter((message) => message.id !== askedId && message.id !== answerId)
      restoreComposer(question)
    } else {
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
    const firstQuestion = followUpOf === ''
    if (firstQuestion) {
      collapseSidePanels()
    }
    streaming.value = true
    researchQuestion.value = question
    const method = chosenMethodFor(firstQuestion, requestedMethod)
    submittedMethod.value = method
    submittedMethod.value = method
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
    } as never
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
        void router.replace({ path: '/', query: { conversation_id: conversationId.value } })
      }
      await refreshConversations()
      await followResearch(job.id, turnsBeforeAsk)
    } catch (err) {
      raise(err, 'The research job could not be started.')
      messages.value = messages.value.filter((message) => !message.pending)
      restoreComposer(question)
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
      researchStartedAt.value = Date.now()
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
      await followResearch(jobId)
    } catch (err) {
      raise(err, 'The plan could not be approved.')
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
    stagedAdded.value = [...change.addedSources]
    stagedRemoved.value = [...(change.removedSources ?? [])]
    planStagedExcluded.value = [...(change.excludedSources ?? [])]
    try {
      const current = await getResearch(jobId)
      researchTotal.value = current.plan?.sub_questions?.length ?? researchTotal.value
      const staged = applyDiff(current, change)
      if (staged !== null) {
        const job = await savePlan(jobId, current.plan_revision ?? 1, staged)
        researchState.value = job.state
        if (conversationId.value) {
          await loadConversation(conversationId.value, { force: true })
        }
      }
      if (change.instruction.trim() !== '') {
        const method = staged !== null && change.method !== '' ? '' : change.method
        const { job } = await editResearch(jobId, change.instruction, method)
        researchState.value = job.state
        if (conversationId.value) {
          await loadConversation(conversationId.value, { force: true })
        }
      }
      stagedAdded.value = []
      stagedRemoved.value = []
      clearPlanStage(jobId)
      researchStatus.value = ''
    } catch (err) {
      raise(err, 'The plan could not be changed.')
    } finally {
      researchStatus.value = ''
      streaming.value = false
    }
  }

  return {
    exporting,
    compiling,
    runExport,
    compileThread,
    askClarification,
    chosenMethodFor,
    askResearch,
    runApproval,
    startResearch,
    applyFocusStage,
    submitPlanResearch,
    applyPlanChange,
  }
}
