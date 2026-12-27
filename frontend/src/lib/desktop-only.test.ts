// @vitest-environment jsdom

import { describe, expect, it, vi } from 'vitest'

import { isPhoneViewport, narrowQuery, phoneNow, pointerQuery, watchPhoneViewport } from './desktop-only'

function matchMediaFor(answers: Record<string, boolean>) {
	return vi.fn((query: string) => ({ matches: answers[query] ?? false }))
}

describe('isPhoneViewport', () => {
	it.each([
		{ name: 'coarse and narrow is a phone', coarsePointer: true, narrow: true, want: true },
		{ name: 'a narrow desktop window is not a phone', coarsePointer: false, narrow: true, want: false },
		{ name: 'a wide tablet is not a phone', coarsePointer: true, narrow: false, want: false },
		{ name: 'a desktop is not a phone', coarsePointer: false, narrow: false, want: false },
	])('$name', ({ coarsePointer, narrow, want }) => {
		expect(isPhoneViewport({ coarsePointer, narrow })).toBe(want)
	})
})

describe('phoneNow', () => {
	it('asks both queries', () => {
		const matchMedia = matchMediaFor({ [pointerQuery]: true, [narrowQuery]: true })
		expect(phoneNow(matchMedia)).toBe(true)
		expect(matchMedia).toHaveBeenCalledWith(pointerQuery)
		expect(matchMedia).toHaveBeenCalledWith(narrowQuery)
	})
})

describe('watchPhoneViewport', () => {
	it('reports once immediately, then on each change, and removes both listeners', () => {
		const listeners: Record<string, (() => void)[]> = { [pointerQuery]: [], [narrowQuery]: [] }
		const state: Record<string, boolean> = { [pointerQuery]: true, [narrowQuery]: true }
		const matchMedia = vi.fn((query: string) => ({
			get matches() {
				return state[query] ?? false
			},
			addEventListener: (_type: 'change', listener: () => void) => {
				listeners[query]?.push(listener)
			},
			removeEventListener: (_type: 'change', listener: () => void) => {
				listeners[query] = (listeners[query] ?? []).filter((entry) => entry !== listener)
			},
		}))
		const seen: boolean[] = []
		const stop = watchPhoneViewport(matchMedia, (phone) => seen.push(phone))
		expect(seen).toEqual([true])

		state[narrowQuery] = false
		for (const listener of listeners[narrowQuery] ?? []) listener()
		expect(seen).toEqual([true, false])

		state[narrowQuery] = true
		for (const listener of listeners[narrowQuery] ?? []) listener()
		expect(seen).toEqual([true, false, true])

		stop()
		expect(listeners[pointerQuery]).toHaveLength(0)
		expect(listeners[narrowQuery]).toHaveLength(0)
	})
})
