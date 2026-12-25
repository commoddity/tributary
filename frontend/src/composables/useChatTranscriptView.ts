import { computed, type Ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { planStageHas } from '@/composables/usePlanStage'

export type ChatTranscriptViewDeps = {
  activePlan: Ref<ChatMessage | null>
  pinnedQuestion: Ref<string>
  followUpReport: Ref<{ question?: string } | undefined>
  composerText: Ref<string>
  addTarget: Ref<'setup' | 'plan' | 'continue' | ''>
  focusWorks: Ref<string[]>
  scopeDraftWorks: Ref<string[]>
  planStagedPendingAdded: Ref<string[]>
  planStagedExcluded: Ref<string[]>
}

export function useChatTranscriptView(deps: ChatTranscriptViewDeps) {
  const {
    activePlan,
    pinnedQuestion,
    followUpReport,
    composerText,
    addTarget,
    focusWorks,
    scopeDraftWorks,
    planStagedPendingAdded,
    planStagedExcluded,
  } = deps

  function clipRelevanceQuery(text: string): string {
    const clean = text.replace(/\s+/g, ' ').trim()
    return clean.length > 1500 ? clean.slice(0, 1500).trimEnd() : clean
  }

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

  const planFocusTitles = computed<string[]>(() => {
    const payload = activePlan.value?.payload
    if (!payload) return []
    const held = (payload.concepts ?? [])
      .filter((concept) => (concept.kind ?? '').toLowerCase().trim() === 'work')
      .map((concept) => concept.term ?? '')
    const works = (payload.works ?? []).filter((work) => work.in_corpus).map((work) => work.title)
    return mergeUniqueTitles([...held, ...works, ...planStagedPendingAdded.value])
  })

  const addedTitles = computed<string[]>(() => {
    if (addTarget.value === 'continue') return focusWorks.value
    if (addTarget.value === 'plan') return planFocusTitles.value
    if (addTarget.value === 'setup') return scopeDraftWorks.value
    return []
  })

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

  return {
    sidebarRelevanceQuery,
    planFocusTitles,
    addedTitles,
    excludedTitles,
  }
}
