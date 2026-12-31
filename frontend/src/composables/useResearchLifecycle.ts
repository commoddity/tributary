import { ref, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { followResearchEvents, getResearch, stopResearch, type ResearchEvent, type ResearchJob } from '@/lib/research'
import { runningResearchState, terminalResearchState } from '@/lib/plan-diff'
import type { useResearchRun } from '@/composables/useResearchRun'

type Run = Pick<
  ReturnType<typeof useResearchRun>,
  | 'researchState'
  | 'researchJobId'
  | 'researchStatus'
  | 'researchStatusError'
  | 'researchCurrent'
  | 'researchFinished'
  | 'researchTotal'
  | 'researchDoneSubs'
  | 'researchFacts'
  | 'researchReviewRounds'
  | 'researchCheckpoint'
  | 'researchCoverage'
  | 'jobFacts'
  | 'researchJobToCancel'
  | 'applyStatusEvent'
  | 'applyProgressEvent'
>

export type ResearchLifecycleDeps = {
  messages: Ref<ChatMessage[]>
  conversationId: Ref<string>
  streaming: Ref<boolean>
  clarifying: Ref<boolean>
  dockOpen: Ref<boolean>
  liveJobId: Ref<string>
  clarifyAbort: () => AbortController | null
  stop: () => void
  loadConversation: (id: string, options?: { force?: boolean }) => Promise<void>
  raise: (err: unknown, fallback: string) => void
  suppressExistingTurnReveals: (keys?: Set<string>) => void
  startReportFinishing: () => void
  startResearch: (jobId: string, total?: number, checkpoint?: 'resume' | 'fresh') => Promise<void>
  run: Run
}

export function useResearchLifecycle(deps: ResearchLifecycleDeps) {
  const {
    messages,
    conversationId,
    streaming,
    clarifying,
    dockOpen,
    liveJobId,
    clarifyAbort,
    stop,
    loadConversation,
    raise,
    suppressExistingTurnReveals,
    startReportFinishing,
    startResearch,
    run,
  } = deps

  const {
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
  } = run

  let researchFollowAbort: AbortController | null = null
  const confirmCancelResearch = ref(false)

  function requestStop() {
    if (clarifying.value) {
      clarifyAbort()?.abort()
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

  const resumeChoiceOpen = ref(false)
  let resumeChoiceResolve: ((choice: 'resume' | 'fresh' | null) => void) | null = null
  const resumeChoiceDescription = ref('')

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
      researchCheckpoint.value = job.checkpoint ?? ''
      researchCoverage.value = job.coverage ?? null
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

  function openPlanDockFor(jobId: string) {
    const plan = messages.value
      .slice()
      .reverse()
      .find((message) => message.kind === 'research_plan' && message.payload?.job_id === jobId)
    if (!plan?.payload) return
    jobFacts.value = {
      ...jobFacts.value,
      [jobId]: { state: 'awaiting_review', error: '', reviewRounds: jobFacts.value[jobId]?.reviewRounds ?? 0 },
    }
    dockOpen.value = true
  }

  const FOLLOW_POLL_INTERVAL_MS = 4000
  const FOLLOW_STALE_AFTER_MS = 5 * 60 * 1000

  async function followResearch(jobId: string, preExistingTurnKeys?: Set<string>) {
    const controller = new AbortController()
    researchFollowAbort = controller
    let settled = false
    let lastActivityAt = Date.now()

    async function reload() {
      if (conversationId.value) {
        await loadConversation(conversationId.value, { force: true })
      }
    }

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
      (ev: ResearchEvent) => {
        lastActivityAt = Date.now()
        if (applyStatusEvent(ev)) return
        if (applyProgressEvent(ev)) return
        if (ev.event === 'checkpoint') {
          if (typeof ev.data.checkpoint === 'string') {
            researchCheckpoint.value = ev.data.checkpoint
          } else if (typeof ev.data.phase === 'string') {
            researchCheckpoint.value = ev.data.phase
          }
          if (ev.data.coverage && typeof ev.data.coverage === 'object') {
            researchCoverage.value = ev.data.coverage as import('@/lib/research').ResearchCoverage
          }
          if (typeof ev.data.state === 'string') {
            researchState.value = ev.data.state
            void finish()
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
      while (!settled && !controller.signal.aborted) {
        await new Promise((resolve) => setTimeout(resolve, FOLLOW_POLL_INTERVAL_MS))
        if (settled) {
          break
        }
        let job
        try {
          job = await getResearch(jobId)
        } catch {
          if (Date.now() - lastActivityAt >= FOLLOW_STALE_AFTER_MS) {
            await finish()
            break
          }
          continue
        }
        lastActivityAt = Date.now()
        researchState.value = job.state
        researchCheckpoint.value = job.checkpoint ?? ''
        researchCoverage.value = job.coverage ?? null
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
          break
        }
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

  return {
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
  }
}
