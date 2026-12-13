// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ResearchStatus from './ResearchStatus.vue'

describe('ResearchStatus', () => {
  it('counts sub-questions while harvesting', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 2, total: 6 } })
    expect(wrapper.text()).toContain('2 of 6')
    const bar = wrapper.get('[data-testid="research-progress-dots"]')
    expect(bar.attributes('aria-valuenow')).toBe('2')
    expect(bar.attributes('aria-valuemax')).toBe('6')
  })

  it('names the question it is working on', () => {
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 5, current: 'What independence changed' },
    })
    expect(wrapper.get('[data-testid="research-status-current"]').text()).toContain('What independence changed')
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
      ['reviewing', 'Checking its own report'],
      ['done', 'Done'],
      ['cancelled', 'Cancelled'],
    ]
    for (const [state, expected] of cases) {
      const wrapper = mount(ResearchStatus, { props: { state } })
      expect(wrapper.text()).toContain(expected)
    }
  })

  it('shows a moving mark only while work is happening', () => {
    const running = mount(ResearchStatus, { props: { state: 'harvesting' } })
    expect(running.find('.animate-spin').exists()).toBe(true)
    const stopped = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    expect(stopped.find('.animate-spin').exists()).toBe(false)
  })

  it('keeps the step bar while an edit is applied', () => {
    for (const state of ['editing', 'switching', 'planning', 'writing', 'reviewing']) {
      const wrapper = mount(ResearchStatus, { props: { state, finished: 1, total: 5 } })
      const bar = wrapper.get('[data-testid="research-progress-dots"]')
      expect(bar.attributes('aria-valuemax')).toBe('5')
      expect(bar.attributes('aria-valuenow')).toBe('1')
    }
  })

  it('says a modification is being applied, then reading', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'editing', total: 3 } })
    expect(wrapper.text()).toContain('Applying your change to the plan')
    expect(wrapper.text()).not.toContain('then reading the corpus')
  })

  it('reserves room for two lines and anchors the block to its bottom', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'planning' } })
    const root = wrapper.get('[data-testid="research-status"]')
    expect(root.classes()).toContain('min-h-[5.75rem]')
    expect(root.classes()).toContain('justify-end')
  })

  it('holds the same height with and without a current question, so nothing shifts', () => {
    const withQuestion = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 4, current: 'What independence changed' },
    })
    const withoutQuestion = mount(ResearchStatus, { props: { state: 'harvesting', finished: 1, total: 4 } })
    expect(withoutQuestion.find('[data-testid="research-status-current"]').exists()).toBe(false)
    expect(withQuestion.get('[data-testid="research-status"]').classes()).toContain('min-h-[5.75rem]')
    expect(withoutQuestion.get('[data-testid="research-status"]').classes()).toContain('min-h-[5.75rem]')
  })

  it('reserves nothing once the job has stopped, so a failure sits where it happened', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    const root = wrapper.get('[data-testid="research-status"]')
    expect(root.classes()).not.toContain('min-h-[5.75rem]')
    expect(root.classes()).not.toContain('justify-end')
  })

  it('shows a moving bar while the plan size is unknown', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'planning' } })
    expect(wrapper.find('[data-testid="research-progress-indeterminate"]').exists()).toBe(true)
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
})
