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
    expect(text).toContain('one report')
  })

  it('says what the review is actually doing, and on which version', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'reviewing', revision: 2 } })
    const text = wrapper.text()
    expect(text).toContain('Checking version 2 of the report')
    expect(text).toContain('claims the sources do not carry')
  })

  it('names the question a progress node stands for', () => {
    const questions = ['What changed in 1867', 'Who held the land', 'Why it ended']
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 3, questions },
    })
    const node = wrapper.get('[data-testid="research-progress-node-2"]')
    expect(node.attributes('aria-label')).toBe('Who held the land')
  })

  it('falls back to a number when the plan lines are not to hand', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'harvesting', finished: 0, total: 2 } })
    const node = wrapper.get('[data-testid="research-progress-node-1"]')
    expect(node.attributes('aria-label')).toBe('Question 1 of 2')
  })

  it('shows the question being answered, not the search string', () => {
    const questions = ['What changed in 1867', 'Who held the land']
    const wrapper = mount(ResearchStatus, {
      props: {
        state: 'harvesting',
        finished: 1,
        total: 2,
        current: 'Searching for "land tenure 1867"',
        questions,
      },
    })
    const shown = wrapper.get('[data-testid="research-status-current"]').text()
    expect(shown).toBe('Who held the land')
    expect(shown).not.toContain('Searching for')
  })

  it('holds the detail to one clamped line, with the whole question in its title', () => {
    const question = 'What does the record show about party congresses and purges as instruments of internal discipline?'
    const wrapper = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 4, current: question },
    })
    const line = wrapper.get('[data-testid="research-status-current"]')
    expect(line.classes()).toContain('line-clamp-1')
    expect(line.attributes('title')).toBe(question)
  })

  it('left-aligns the detail with the bar rather than indenting it', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'reviewing' } })
    const line = wrapper.get('[data-testid="research-status-current"]')
    expect(line.classes()).not.toContain('pl-5')
    expect(line.classes()).not.toContain('text-center')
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

  it('holds every row to one line, so the block cannot change height', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'planning' } })
    const root = wrapper.get('[data-testid="research-status"]')
    expect(root.classes()).toContain('justify-end')
    expect(wrapper.get('[data-testid="research-status"] p').classes()).not.toContain('min-h-[2.5rem]')
    const label = wrapper.find('[data-testid="research-status"] p .line-clamp-1')
    expect(label.exists()).toBe(true)
    expect(wrapper.get('[data-testid="research-status-current-box"]').classes()).not.toContain('min-h-[2.5rem]')
  })

  it('holds the same rows with and without a current question, so nothing shifts', () => {
    const withQuestion = mount(ResearchStatus, {
      props: { state: 'harvesting', finished: 1, total: 4, current: 'What independence changed' },
    })
    const withoutQuestion = mount(ResearchStatus, { props: { state: 'harvesting', finished: 1, total: 4 } })
    expect(withoutQuestion.find('[data-testid="research-status-current"]').exists()).toBe(false)
    for (const wrapper of [withQuestion, withoutQuestion]) {
      expect(wrapper.get('[data-testid="research-status"] p').classes()).not.toContain('min-h-[2.5rem]')
      expect(wrapper.get('[data-testid="research-status-current-box"]').classes()).not.toContain('min-h-[2.5rem]')
    }
  })

  it('reserves nothing once the job has stopped, so a failure sits where it happened', () => {
    const wrapper = mount(ResearchStatus, { props: { state: 'failed', error: 'no_evidence' } })
    const root = wrapper.get('[data-testid="research-status"]')
    expect(root.classes()).not.toContain('justify-end')
    expect(wrapper.find('[data-testid="research-status-current-box"]').exists()).toBe(false)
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
