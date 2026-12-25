// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

import type { ChatMessage } from '@/composables/useConversation'
import { useResearchScope } from '@/composables/useResearchScope'
import type { ResearchTurnPayload } from '@/lib/api'

function planMessage(jobId: string, extra: Partial<ResearchTurnPayload> = {}): ChatMessage {
  return {
    id: `m-${jobId}`,
    role: 'assistant',
    content: '',
    citations: [],
    warning: '',
    error: '',
    phase: '',
    streaming: false,
    kind: 'research_plan',
    payload: {
      job_id: jobId,
      method: 'literature-review',
      concepts: [
        { id: 'w1', term: 'Book One', kind: 'work' },
        { id: 'w2', term: 'Book Two', kind: 'work' },
      ],
      relations: [],
      ...extra,
    },
  }
}

function makeScope() {
  const messages = ref<ChatMessage[]>([])
  const activePlan = ref<ChatMessage | null>(null)
  const jobScopes = ref<Record<string, ResearchTurnPayload['scope']>>({})
  const researchJobId = ref('')
  const journalismCount = ref(5)
  const showToast = vi.fn()
  const addFocusWork = vi.fn()
  const removeFocusWork = vi.fn()
  const openSidebar = vi.fn()
  const scope = useResearchScope({
    messages,
    activePlan,
    jobScopes,
    researchJobId,
    journalismCount,
    showToast,
    addFocusWork,
    removeFocusWork,
    openSidebar,
  })
  return {
    scope,
    messages,
    activePlan,
    jobScopes,
    researchJobId,
    journalismCount,
    showToast,
    addFocusWork,
    removeFocusWork,
    openSidebar,
  }
}

describe('useResearchScope', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('builds method blurbs from each method description or when_to_use', () => {
    const { scope } = makeScope()
    scope.researchMethods.value = [
      { name: 'a', description: 'Alpha.', when_to_use: 'unused' },
      { name: 'b', description: '', when_to_use: 'Beta.' },
      { name: 'c' },
    ]
    expect(scope.methodBlurbs.value).toEqual({ a: 'Alpha.', b: 'Beta.' })
  })

  it('saves a scope choice, keeping kinds only for chosen works', () => {
    const { scope } = makeScope()
    scope.saveScope({
      method: 'compare-sources',
      selectedKinds: ['book'],
      newsMode: 'exclude',
      works: ['Book A'],
      workKinds: { 'Book A': 'book', 'Dropped': 'article' },
      focusOnly: true,
      allTime: false,
      publishedAfter: '1990-01-01T00:00:00.000Z',
      publishedBefore: '2010-12-31T23:59:59.999Z',
    })
    expect(scope.scopeMethod.value).toBe('compare-sources')
    expect(scope.scopeKindsOn.value).toEqual(['book'])
    expect(scope.scopeNewsMode.value).toBe('exclude')
    expect(scope.scopeWorks.value).toEqual(['Book A'])
    expect(scope.scopeFocusOnly.value).toBe(true)
    expect(scope.scopeAllTime.value).toBe(false)
    expect(scope.scopeWorkKinds.value).toEqual({ 'Book A': 'book' })
    expect(scope.scopeDraftWorks.value).toEqual(['Book A'])
    expect(scope.scopeDraftWorkKinds.value).toEqual({ 'Book A': 'book' })
  })

  it('forces news mode to all when the corpus has no journalism', () => {
    const { scope, journalismCount } = makeScope()
    journalismCount.value = 0
    scope.saveScope({
      method: 'literature-review',
      selectedKinds: [],
      newsMode: 'only',
      works: [],
      workKinds: {},
      focusOnly: false,
    })
    expect(scope.scopeNewsMode.value).toBe('all')
  })

  it('reads thread scope from the newest plan turn, else the job scope', () => {
    const { scope, messages, jobScopes, researchJobId } = makeScope()
    messages.value = [
      planMessage('job-1', { scope: { kinds: ['book'], news_mode: 'exclude' } }),
    ]
    expect(scope.threadScope.value).toEqual({ kinds: ['book'], news_mode: 'exclude' })
    expect(scope.threadScopeKinds.value).toEqual(['book'])
    expect(scope.threadNewsMode.value).toBe('exclude')
    messages.value = []
    researchJobId.value = 'job-2'
    jobScopes.value = { 'job-2': { kinds: ['article'], include_journalism: false } }
    expect(scope.threadScopeKinds.value).toEqual(['article'])
    expect(scope.threadNewsMode.value).toBe('exclude')
  })

  it('stages a thread method only when it differs from the active plan method', () => {
    const { scope, activePlan } = makeScope()
    activePlan.value = planMessage('job-1')
    scope.stageThreadMethod('literature-review')
    expect(scope.planStagedMethod.value).toBe('')
    scope.stageThreadMethod('compare-sources')
    expect(scope.planStagedMethod.value).toBe('compare-sources')
  })

  it('stages plan additions with their media kind and persists them', () => {
    const { scope, activePlan } = makeScope()
    activePlan.value = planMessage('job-1')
    scope.stagePlanAddition('New Book', 'Book')
    expect(scope.planStagedSources.value).toEqual(['New Book'])
    expect(scope.planStagedKinds.value).toEqual({ 'new book': 'book' })
    const stored = localStorage.getItem('tributary.plan_staged.job-1')
    expect(stored).toContain('New Book')
  })

  it('refuses a plan addition once the plan holds the maximum sources', () => {
    const { scope, activePlan, showToast } = makeScope()
    const concepts = Array.from({ length: 32 }, (_, i) => ({
      id: `w${i}`,
      term: `Work ${i}`,
      kind: 'work',
    }))
    activePlan.value = planMessage('job-1', { concepts })
    scope.stagePlanAddition('Extra Work')
    expect(scope.planStagedSources.value).toEqual([])
    expect(showToast).toHaveBeenCalledTimes(1)
    expect(showToast.mock.calls[0]?.[0]?.message).toContain('32')
  })

  it('allows replacing a source at the cap when one is staged for removal', () => {
    const { scope, activePlan } = makeScope()
    const concepts = Array.from({ length: 32 }, (_, i) => ({
      id: `w${i}`,
      term: `Work ${i}`,
      kind: 'work',
    }))
    activePlan.value = planMessage('job-1', { concepts })
    scope.removePlanWorkFromCard('Work 0')
    expect(scope.planStagedRemoved.value).toEqual(['Work 0'])
    scope.stagePlanAddition('Replacement')
    expect(scope.planStagedSources.value).toEqual(['Replacement'])
  })

  it('reduces plan staging mutations across add, exclude, remove, and focus', () => {
    const { scope, activePlan } = makeScope()
    activePlan.value = planMessage('job-1')
    scope.stagePlanAddition('Book A', 'book')
    scope.stagePlanExclusion('Book A')
    expect(scope.planStagedSources.value).toEqual([])
    expect(scope.planStagedExcluded.value).toEqual(['Book A'])
    expect(scope.planStagedKinds.value).toEqual({})
    scope.stagePlanExclusion('Book A')
    expect(scope.planStagedExcluded.value).toEqual([])
    scope.stagePlanFocusOnly(true)
    expect(scope.planStagedFocusOnly.value).toBe(true)
    scope.removePlanWorkFromCard('Book Two')
    expect(scope.planStagedRemoved.value).toEqual(['Book Two'])
    expect(scope.dockOpen.value).toBe(true)
  })

  it('stages sidebar works into the setup draft or delegates by active target', () => {
    const { scope, addFocusWork, removeFocusWork } = makeScope()
    scope.activeAddTarget.value = 'setup'
    scope.addWorkFromSidebar('Draft Book', 'book')
    expect(scope.scopeDraftWorks.value).toEqual(['Draft Book'])
    expect(scope.scopeDraftWorkKinds.value).toEqual({ 'Draft Book': 'book' })
    scope.removeWorkFromSidebar('Draft Book')
    expect(scope.scopeDraftWorks.value).toEqual([])
    expect(scope.scopeDraftWorkKinds.value).toEqual({})
    scope.activeAddTarget.value = 'continue'
    scope.addWorkFromSidebar('Focus Book')
    expect(addFocusWork).toHaveBeenCalledWith('Focus Book')
    scope.removeWorkFromSidebar('Focus Book')
    expect(removeFocusWork).toHaveBeenCalledWith('Focus Book')
    scope.activeAddTarget.value = 'plan'
    scope.addWorkFromSidebar('Plan Book', 'book')
    expect(scope.planStagedSources.value).toEqual(['Plan Book'])
  })

  it('copies saved works into the setup draft when opening the sidebar for setup', () => {
    const { scope, openSidebar } = makeScope()
    scope.scopeWorks.value = ['Saved']
    scope.scopeWorkKinds.value = { Saved: 'book' }
    scope.openRightBrowseFor('setup')
    expect(scope.activeAddTarget.value).toBe('setup')
    expect(scope.scopeDraftWorks.value).toEqual(['Saved'])
    expect(scope.scopeDraftWorkKinds.value).toEqual({ Saved: 'book' })
    expect(openSidebar).toHaveBeenCalledTimes(1)
  })

  it('counts the projected sources once staged additions and removals land', () => {
    const { scope, activePlan } = makeScope()
    activePlan.value = planMessage('job-1')
    scope.stagePlanAddition('Book Three')
    scope.removePlanWorkFromCard('Book One')
    expect(scope.currentPlanSourceCount()).toBe(2)
  })

  it('adds a plan work from the card and closes the dock', () => {
    const { scope, activePlan } = makeScope()
    activePlan.value = planMessage('job-1')
    scope.dockOpen.value = true
    scope.addPlanWorkFromCard('job-1', 'Card Book')
    expect(scope.planStagedSources.value).toEqual(['Card Book'])
    expect(scope.dockOpen.value).toBe(false)
  })
})
