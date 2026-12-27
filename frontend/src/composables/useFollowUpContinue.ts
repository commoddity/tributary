import { computed, ref, watch, type Ref } from 'vue'

import { useOwnedPanel } from '@/composables/useOwnedPanel'
import { saveOpenQuestionEdits } from '@/lib/research'

import { continueReportConfig } from '@/lib/continue-modal-config'
import { aimKind, type ContinueTarget } from '@/lib/follow-up-aims'
import type { CitationPayload, ResearchTurnPayload } from '@/lib/api'
import { methodShowsPlan } from '@/lib/method-label'

export function useFollowUpContinue(deps: {
  messages: Ref<{
    id: string
    role: 'user' | 'assistant'
    content: string
    citations: CitationPayload[]
    kind?: string
    payload?: ResearchTurnPayload
  }[]>
  hidden: () => boolean
  activePlan: Ref<{ payload?: ResearchTurnPayload } | null>
  dockOpen: Ref<boolean>
  /** sourceOpen is the right reader panel, which this modal may open and must close. */
  sourceOpen: Ref<boolean>
  closeSource: () => void
  /** raise surfaces a failed save to the reader. */
  raise?: (message: string) => void
}) {
  const { messages, hidden, activePlan, dockOpen, sourceOpen, closeSource } = deps

  const followUpAction = ref<'clarify' | 'further'>('further')
  const aims = ref<string[]>([])
  const focusWorks = ref<string[]>([])
  const focusOnly = ref(false)
  const continueSidebarOpen = ref(false)
  const savedContinueOpen = ref(false)
  const editedQuestions = ref<Record<string, string>>({})
  const dismissedQuestions = ref<string[]>([])
  const continueTarget = ref<ContinueTarget | null>(null)

  const { claim: claimPanel, release: releasePanel } = useOwnedPanel({
    panelOpen: sourceOpen,
    modalOpen: dockOpen,
    closePanel: closeSource,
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

  const followUpReport = computed(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.job_id) {
        return message.payload
      }
    }
    return undefined
  })

  const latestReportMethod = computed(() => followUpReport.value?.method ?? '')
  const isSimpleRetrievalReport = computed(
    () => latestReportMethod.value !== '' && !methodShowsPlan(latestReportMethod.value),
  )

  const stillOpen = computed(() => {
    const payload = followUpReport.value
    return (payload?.open_questions ?? [])
      .filter((question) => !dismissedQuestions.value.includes(question))
      .map((question) => editedQuestions.value[question] ?? question)
  })

  /** The report's own question list, before any reader edit. */
  const originalOpenQuestions = computed(() => followUpReport.value?.open_questions ?? [])
  const reportGaps = computed(() => followUpReport.value?.contradictions ?? [])

  const dockContext = computed<'none' | 'setup' | 'plan' | 'continue'>(() => {
    if (hidden()) return 'none'
    if (activePlan.value !== null) return 'plan'
    if (latestReportJobId.value !== '') {
      if (!isSimpleRetrievalReport.value) return 'continue'
      return stillOpen.value.length > 0 || reportGaps.value.length > 0 ? 'continue' : 'none'
    }
    return 'setup'
  })

  const reportCitations = computed<CitationPayload[]>(() => {
    for (let i = messages.value.length - 1; i >= 0; i--) {
      const message = messages.value[i]
      if (message?.kind === 'research_report' && message.payload?.job_id) {
        return message.citations
      }
    }
    return []
  })

  async function persistOpenQuestions() {
    const job = latestReportJobId.value
    if (job === '') return
    try {
      const saved = await saveOpenQuestionEdits(job, {
        edited: editedQuestions.value,
        dismissed: dismissedQuestions.value,
      })
      editedQuestions.value = saved.edited
      dismissedQuestions.value = saved.dismissed
    } catch {
      deps.raise?.('The question change could not be saved.')
    }
  }

  function editOpenQuestion(from: string, to: string) {
    const trimmed = to.trim()
    if (trimmed === '') return
    editedQuestions.value = { ...editedQuestions.value, [from]: trimmed }
    aims.value = aims.value.map((aim) => (aim === from ? trimmed : aim))
    void persistOpenQuestions()
  }

  function dismissOpenQuestion(question: string) {
    dismissedQuestions.value = [...new Set([...dismissedQuestions.value, question])]
    const next = { ...editedQuestions.value }
    delete next[question]
    editedQuestions.value = next
    aims.value = aims.value.filter((aim) => aim !== question && aim !== next[question])
    void persistOpenQuestions()
  }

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

  watch(
    followUpReport,
    (payload) => {
      aims.value = []
      focusWorks.value = []
      focusOnly.value = false
      followUpAction.value = 'further'
      editedQuestions.value = { ...(payload?.open_questions_edited ?? {}) }
      dismissedQuestions.value = [...(payload?.open_questions_dismissed ?? [])]
      continueTarget.value = null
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

  /** The continue modal is the panel's parent while it is the one that opened it. */
  function openContinuePanel() {
    claimPanel()
    continueSidebarOpen.value = true
  }

  function openContinueFromReport(target?: ContinueTarget) {
    followUpAction.value = 'further'
    continueSidebarOpen.value = false
    continueTarget.value = target ?? null
    dockOpen.value = true
  }

  function saveAndCloseContinue() {
    dockOpen.value = false
    continueSidebarOpen.value = false
    releasePanel()
  }

  const continueDockDisabled = computed(
    () => dockContext.value === 'continue' && followUpAction.value === 'clarify',
  )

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

  watch(dockOpen, (open) => {
    if (!open) continueSidebarOpen.value = false
  })

  const addTarget = computed<'setup' | 'plan' | 'continue' | ''>(() => {
    if (
      dockContext.value === 'continue' &&
      followUpAction.value === 'further' &&
      continueReportConfig(latestReportMethod.value).showFocusWorks
    ) {
      return 'continue'
    }
    if (dockContext.value === 'plan') return 'plan'
    if (dockContext.value === 'setup') return 'setup'
    return ''
  })

  return {
    dockContext,
    followUpAction,
    aims,
    focusWorks,
    focusOnly,
    continueSidebarOpen,
    openContinuePanel,
    editedQuestions,
    dismissedQuestions,
    originalOpenQuestions,
    editOpenQuestion,
    dismissOpenQuestion,
    savedContinueOpen,
    latestReportJobId,
    followUpReport,
    latestReportMethod,
    isSimpleRetrievalReport,
    stillOpen,
    reportGaps,
    reportCitations,
    aimsBlock,
    questionText,
    addFocusWork,
    removeFocusWork,
    openContinueFromReport,
    continueTarget,
    saveAndCloseContinue,
    continueDockDisabled,
    addTarget,
  }
}
