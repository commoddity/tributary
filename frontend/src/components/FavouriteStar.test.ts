// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import FavouriteStar from './FavouriteStar.vue'

describe('FavouriteStar', () => {
  it('reads Favourite until the work is favourited, then Favourited', () => {
    const idle = mount(FavouriteStar)
    expect(idle.text()).toBe('Favourite')
    const active = mount(FavouriteStar, { props: { active: true } })
    expect(active.text()).toBe('Favourited')
  })

  it('is amber rather than bright yellow in both states', () => {
    const idle = mount(FavouriteStar).get('svg')
    const active = mount(FavouriteStar, { props: { active: true } })
    const activeStar = active.get('svg')
    expect(activeStar.classes().join(' ')).toContain('amber')
    expect(activeStar.classes().join(' ')).not.toContain('yellow')
    expect(idle.classes().join(' ')).not.toContain('yellow')
    expect(active.get('button').classes().join(' ')).toContain('amber')
    expect(active.get('button').classes().join(' ')).not.toContain('yellow')
  })

  it('keeps the icon only in compact mode, with an accessible name', () => {
    const compact = mount(FavouriteStar, { props: { compact: true, active: true } })
    expect(compact.text()).toBe('')
    expect(compact.get('button').attributes('aria-label')).toBe('Remove from favourites')
  })
})
