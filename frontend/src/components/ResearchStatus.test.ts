// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import ResearchStatus from './ResearchStatus.vue'

describe('ResearchStatus', () => {
  it('lays the flow out as plan, sub-questions, write, and review', () => {
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 2, total: 3, questions: ['a', 'b', 'c'] },
    })
    const bar = wrapper.get('[data-testid="research-progress-dots"]')
    expect(bar.attributes('aria-valuemax')).toBe('6')
    expect(wrapper.find('[data-testid="research-progress-node-plan"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-progress-node-sub-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-progress-node-sub-3"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-progress-node-write"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="research-progress-node-review"]').exists()).toBe(true)
  })

  it('names the real error instead of a generic failure', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    expect(wrapper.text()).toContain('no_evidence')
    expect(wrapper.get('[data-testid="research-status"]').attributes('role')).toBe('alert')
  })

  it('uses plain labels for the other states', () => {
    const cases: [string, string][] = [
      ['planning', 'Working out how to answer'],
      ['writing', 'Writing the report'],
      ['reviewing', 'Checking version 1 of the report'],
      ['done', 'Done'],
      ['cancelled', 'Cancelled'],
    ]
    for (const [state, expected] of cases) {
      const wrapper = mount(ResearchStatus, { props: { state } })
      expect(wrapper.text()).toContain(expected)
    }
  })

  it('says a rewrite is a new version rather than the same turn again', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'writing', revision: 2 } })
    const text = wrapper.text()
    expect(text).toContain('Rewriting the report')
    expect(text).toContain('version 2')
  })

  it('says what the review is actually doing, and on which version', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'reviewing', revision: 2 } })
    const text = wrapper.text()
    expect(text).toContain('Checking version 2 of the report')
  })

  it('labels a sub-question node with its question text', () => {
    const questions = ['What changed in 1867', 'Who held the land', 'Why it ended']
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 3, questions },
    })
    const node = wrapper.get('[data-testid="research-progress-node-sub-2"]')
    expect(node.attributes('aria-label')).toBe('Sub-question 2')
  })

  it('opens a tooltip carrying the node detail', () => {
    const questions = ['What changed in 1867', 'Who held the land']
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 2, questions },
    })
    const node = wrapper.get('[data-testid="research-progress-node-sub-2"]')
    expect(node.attributes('aria-description')).toBe('Who held the land')
  })

  it('numbers each node tooltip title to match the completed phase rows', async () => {
    const wrapper = mount(ResearchStatus, {
      props: {
        state: 'harvesting',
        finished: 2,
        total: 3,
        questions: ['a', 'b', 'c'],
        question: 'What happened?',
      },
      global: {
        stubs: {
          Tooltip: { template: '<div><slot /></div>' },
          TooltipProvider: { template: '<div><slot /></div>' },
          TooltipTrigger: { template: '<div><slot /></div>' },
          TooltipContent: { template: '<div><slot /></div>' },
        },
      },
    })
    const keys = ['plan', 'sub-1', 'sub-2', 'sub-3', 'write', 'review']
    const tips = wrapper.findAll('[data-testid^="research-progress-node-tip-"]')
    expect(tips.length).toBe(keys.length)
    for (const [index, tip] of tips.entries()) {
      expect(tip.find('.font-medium').text()).toMatch(new RegExp(`^${index + 1}\\. `))
    }
    wrapper.unmount()
  })

  it('falls back to a number when the plan lines are not to hand', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 0, total: 2 } })
    const node = wrapper.get('[data-testid="research-progress-node-sub-1"]')
    expect(node.attributes('aria-label')).toBe('Sub-question 1')
  })

  it('shows the flow bar and no spinner while work is happening', () => {
    const running = mount(ResearchStatus, { props: { state: 'harvesting' } })
    expect(running.find('.animate-spin').exists()).toBe(false)
    expect(running.find('[data-testid="research-progress-dots"]').exists()).toBe(true)
    const stopped = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    expect(stopped.find('[data-testid="research-progress-dots"]').exists()).toBe(false)
  })

  it('keeps the flow bar while an edit is applied', () => {
    for (const state of ['editing', 'switching', 'planning', 'writing', 'reviewing']) {
      const wrapper = mount(ResearchStatus, { props: { state, finished: 1, total: 5 } })
      const bar = wrapper.get('[data-testid="research-progress-dots"]')
      expect(bar.attributes('aria-valuemax')).toBe('8')
      expect(Number(bar.attributes('aria-valuenow'))).toBeGreaterThanOrEqual(0)
    }
  })

  it('says a modification is being applied, then reading', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'editing', total: 3 } })
    expect(wrapper.text()).toContain('Applying your change to the plan')
    expect(wrapper.text()).not.toContain('then reading the corpus')
  })

  it('shows every status row in full, so nothing is cut off', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'planning' } })
    const root = wrapper.get('[data-testid="research-status"]')
    expect(root.classes()).toContain('justify-end')
    expect(wrapper.get('[data-testid="research-status"] p').classes()).not.toContain('min-h-[2.5rem]')
    const label = wrapper.get('[data-testid="research-status"] p').text()
    expect(label).toContain('Working out how to answer this')
  })

  it('shows method-specific planning text', () => {
    const wrapper = mount(ResearchStatus, {
      props: { state: 'planning', method: 'literature-review' },
    })
    expect(wrapper.get('[data-testid="research-status"] p').text()).toContain(
      'Building the in-depth research plan and sketching questions',
    )
  })

  it('shows the label with nothing else shifting when the job runs', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 1, total: 4 } })
    expect(wrapper.find('[data-testid="research-status-current"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="research-status-flavour"]').exists()).toBe(false)
  })

  it('reserves nothing once the job has stopped, so a failure sits where it happened', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    const root = wrapper.get('[data-testid="research-status"]')
    expect(root.classes()).not.toContain('justify-end')
  })

  it('hides the flow bar until the plan size is known', () => {
    const unknown = mount(ResearchStatus, { props: { state: 'planning' } })
    expect(unknown.find('[data-testid="research-progress-dots"]').exists()).toBe(false)
    const known = mount(ResearchStatus, { props: { state: 'planning', total: 3 } })
    expect(known.find('[data-testid="research-progress-node-plan"]').exists()).toBe(true)
    expect(known.find('[data-testid="research-progress-node-sub-3"]').exists()).toBe(true)
    expect(known.find('[data-testid="research-progress-node-write"]').exists()).toBe(true)
    expect(known.find('[data-testid="research-progress-node-review"]').exists()).toBe(true)
  })

  it('shows no bar once the job has stopped', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence', total: 5 } })
    expect(wrapper.find('[data-testid="research-progress-dots"]').exists()).toBe(false)
  })

  it('lets the bar fill the width it is given', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 1, total: 4 } })
    const bar = wrapper.get('[data-testid="research-progress-dots"]')
    expect(bar.classes()).toContain('w-full')
    expect(bar.classes()).not.toContain('w-40')
    const track = bar.get('span')
    expect(track.classes()).toContain('h-2')
  })

  it('shows elapsed and remaining time once the job has a start', async () => {
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 4, startedAt: Date.now() - 30000 },
    })
    const estimate = wrapper.get('[data-testid="research-status-estimate"]')
    expect(estimate.text()).toContain('elapsed')
    expect(estimate.text()).toContain('left')
  })

  it('estimates from the observed pace instead of staying pinned at a few seconds', async () => {
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 12, total: 18, startedAt: Date.now() - 762000 },
    })
    const estimate = wrapper.get('[data-testid="research-status-estimate"]')
    expect(estimate.text()).toContain('12m 42s elapsed')
    expect(estimate.text()).not.toContain('~5s left')
    expect(estimate.text()).toMatch(/~[1-9]\d*[ms]/)
  })

  it('allows for the full write and review tail instead of showing under a minute left', async () => {
    const fresh = mount(ResearchStatus, {
      props: { state: 'writing', revision: 1, startedAt: Date.now() - 200000 },
    })
    expect(fresh.get('[data-testid="research-status-estimate"]').text()).toContain('~7m 52s left')

    const reviewing = mount(ResearchStatus, {
      props: { state: 'reviewing', revision: 1, startedAt: Date.now() - 300000 },
    })
    expect(reviewing.get('[data-testid="research-status-estimate"]').text()).toContain('~3m 47s left')

    const rewriting = mount(ResearchStatus, {
      props: { state: 'writing', revision: 2, startedAt: Date.now() - 400000 },
    })
    expect(rewriting.get('[data-testid="research-status-estimate"]').text()).toContain('~2m 51s left')

    const finalReview = mount(ResearchStatus, {
      props: { state: 'reviewing', revision: 2, startedAt: Date.now() - 500000 },
    })
    expect(finalReview.get('[data-testid="research-status-estimate"]').text()).toContain('~56s left')
  })

  it('counts the writing phase down instead of pinning the estimate at the start value', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mount(ResearchStatus, {
        props: { state: 'writing', revision: 2, startedAt: Date.now() },
      })
      expect(wrapper.get('[data-testid="research-status-estimate"]').text()).toContain('~2m 51s left')
      vi.advanceTimersByTime(100_000)
      await wrapper.vm.$nextTick()
      expect(wrapper.get('[data-testid="research-status-estimate"]').text()).toContain('~1m 11s left')
      vi.advanceTimersByTime(100_000)
      await wrapper.vm.$nextTick()
      expect(wrapper.get('[data-testid="research-status-estimate"]').text()).toContain('taking longer than expected')
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })
})
