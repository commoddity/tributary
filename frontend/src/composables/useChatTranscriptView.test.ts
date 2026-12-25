import { describe, expect, it } from 'vitest'
import { ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useChatTranscriptView } from '@/composables/useChatTranscriptView'

function makeView(overrides: Record<string, unknown> = {}) {
  const deps = {
    activePlan: ref<ChatMessage | null>(null),
    pinnedQuestion: ref(''),
    followUpReport: ref<{ question?: string } | undefined>(undefined),
    composerText: ref(''),
    addTarget: ref<'setup' | 'plan' | 'continue' | ''>(''),
    focusWorks: ref<string[]>([]),
    scopeDraftWorks: ref<string[]>([]),
    planStagedPendingAdded: ref<string[]>([]),
    planStagedExcluded: ref<string[]>([]),
    ...overrides,
  }
  const view = useChatTranscriptView(deps as never)
  return { view, deps }
}

describe('useChatTranscriptView', () => {
  it('seeds the relevance query from the active plan question, sub-questions, and concepts', () => {
    const { view, deps } = makeView()
    deps.activePlan.value = {
      id: 'p1',
      payload: {
        question: 'What changed?',
        sub_questions: [{ text: 'Who did it?' }],
        concepts: [{ term: 'trade' }],
      },
    } as ChatMessage
    expect(view.sidebarRelevanceQuery.value).toBe('What changed? Who did it? trade')
  })

  it('falls back to the newest report question, then pinned question, then draft', () => {
    const { view, deps } = makeView()
    deps.followUpReport.value = { question: 'Report question' }
    expect(view.sidebarRelevanceQuery.value).toBe('Report question')
    deps.followUpReport.value = undefined
    deps.pinnedQuestion.value = 'Pinned'
    expect(view.sidebarRelevanceQuery.value).toBe('Pinned')
    deps.pinnedQuestion.value = ''
    deps.composerText.value = 'Draft'
    expect(view.sidebarRelevanceQuery.value).toBe('Draft')
  })

  it('bounds the relevance query to 1500 characters', () => {
    const { view, deps } = makeView()
    deps.pinnedQuestion.value = 'x'.repeat(2000)
    expect(view.sidebarRelevanceQuery.value).toHaveLength(1500)
  })

  it('gathers plan held work concepts, in-corpus works, and staged additions uniquely', () => {
    const { view, deps } = makeView()
    deps.activePlan.value = {
      id: 'p1',
      payload: {
        concepts: [{ kind: 'work', term: 'Book A' }, { kind: 'actor', term: 'Person' }],
        works: [{ title: 'Book B', in_corpus: true }, { title: 'Book C', in_corpus: false }],
      },
    } as ChatMessage
    deps.planStagedPendingAdded.value = ['book a', 'Book D']
    expect(view.planFocusTitles.value).toEqual(['Book A', 'Book B', 'Book D'])
  })

  it('resolves staged titles by add target', () => {
    const { view, deps } = makeView()
    deps.addTarget.value = 'continue'
    deps.focusWorks.value = ['Focus']
    expect(view.addedTitles.value).toEqual(['Focus'])
    deps.addTarget.value = 'setup'
    deps.scopeDraftWorks.value = ['Draft']
    expect(view.addedTitles.value).toEqual(['Draft'])
    deps.addTarget.value = ''
    expect(view.addedTitles.value).toEqual([])
  })

  it('merges excluded works from the active plan and staged exclusions uniquely', () => {
    const { view, deps } = makeView()
    deps.addTarget.value = 'plan'
    deps.activePlan.value = {
      id: 'p1',
      payload: { excluded_works: ['Book A'] },
    } as ChatMessage
    deps.planStagedExcluded.value = ['book a', 'Book B']
    expect(view.excludedTitles.value).toEqual(['Book A', 'Book B'])
  })

  it('returns no excluded titles outside the plan add target', () => {
    const { view, deps } = makeView()
    deps.addTarget.value = 'setup'
    deps.planStagedExcluded.value = ['Book B']
    expect(view.excludedTitles.value).toEqual([])
  })
})
