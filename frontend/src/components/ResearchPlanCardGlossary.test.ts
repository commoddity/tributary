// @vitest-environment jsdom
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ResearchPlanCard from './ResearchPlanCard.vue'

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
  localStorage.clear()
})

afterEach(() => {
  vi.unstubAllGlobals()
})

const baseProps = {
  subQuestions: [{ id: 'sq1', text: 'How did it change?' }],
  concepts: [{ id: 'c1', term: 'FRELIMO', kind: 'actor', sense: 'The Mozambique Liberation Front' }],
  relations: [],
}

describe('ResearchPlanCard blue header and glossary', () => {
  it('shows the blue guide under the intro and explains each plan section on active plans', () => {
    const wrapper = mount(ResearchPlanCard, { props: baseProps })
    const guide = wrapper.get('[data-testid="research-plan-guide"]')
    expect(guide.classes()).toContain('bg-blue-50/70')
    const text = guide.text()
    expect(text).toContain('This plan is a draft you can steer')
    expect(text).toContain('What I will investigate')
    expect(text).toContain('Key terms')
    expect(text).toContain('The ideas in play')
    expect(text).toContain('How the ideas connect')
    expect(text).toContain('Focus Works (optional)')
    expect(wrapper.text().indexOf('Read the plan below')).toBeLessThan(
      wrapper.text().indexOf('This plan is a draft you can steer'),
    )
  })

  it('hides the blue guide once the plan is spent or failed', () => {
    expect(mount(ResearchPlanCard, { props: { ...baseProps, spent: true } }).find('[data-testid="research-plan-guide"]').exists()).toBe(false)
    expect(mount(ResearchPlanCard, { props: { ...baseProps, failed: true } }).find('[data-testid="research-plan-guide"]').exists()).toBe(false)
  })

  it('collapses the blue guide and remembers the choice across mounts', async () => {
    const first = mount(ResearchPlanCard, { props: baseProps })
    const trigger = first.get('[data-testid="research-plan-guide-trigger"]')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(first.find('[data-testid="research-plan-guide-body"]').exists()).toBe(true)
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(localStorage.getItem('tributary.plan.guide_open')).toBe('false')
    first.unmount()

    const second = mount(ResearchPlanCard, { props: baseProps })
    expect(second.get('[data-testid="research-plan-guide-trigger"]').attributes('aria-expanded')).toBe('false')
    second.unmount()
  })

  it('renders Key terms between the guide and the questions, and on spent plans too', () => {
    const glossary = [
      { term: 'FRELIMO', definition: 'The Mozambique Liberation Front.' },
      { term: 'RENAMO', definition: 'Mozambican National Resistance.' },
    ]
    const wrapper = mount(ResearchPlanCard, { props: { ...baseProps, glossary, spent: true } })
    const terms = wrapper.get('[data-testid="research-plan-glossary"]')
    expect(terms.text()).toContain('Key terms')
    expect(terms.text()).toContain('FRELIMO')
    expect(terms.text()).toContain('The Mozambique Liberation Front.')
    const full = wrapper.text()
    expect(full.indexOf('This plan is complete and can no longer be modified.')).toBeLessThan(full.indexOf('Key terms'))
    expect(full).not.toContain('Read the plan below')
    expect(full.indexOf('Key terms')).toBeLessThan(full.indexOf('What I will investigate'))
  })

  it('hides Key terms when the plan has no glossary entries', () => {
    const wrapper = mount(ResearchPlanCard, { props: baseProps })
    expect(wrapper.find('[data-testid="research-plan-glossary"]').exists()).toBe(false)
  })
})
