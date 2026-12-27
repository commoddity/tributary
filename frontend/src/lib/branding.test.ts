// @vitest-environment jsdom

import { afterEach, describe, expect, it, vi } from 'vitest'

import bundledIcon from '@/assets/brand-icon.svg'
import bundledFull from '@/assets/brand-full.svg'
import { branding, loadBranding, revokeBrandingUrls } from './branding'

afterEach(() => {
	revokeBrandingUrls()
	vi.unstubAllGlobals()
	branding.value = { ...branding.value, bundled: true }
})

describe('loadBranding', () => {
	it('falls back to bundled logos when the logo endpoint is 404', async () => {
		const fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 404 }))
		const urls = await loadBranding(fetchMock)
		expect(urls.bundled).toBe(true)
		expect(urls.full).toBe(bundledFull)
		expect(urls.icon).toBe(bundledIcon)
	})

	it('uses object URLs when the logo endpoint returns images', async () => {
		const createObjectURL = vi.fn((blob: Blob) => `blob:${blob.type || 'svg'}`)
		vi.stubGlobal('URL', { createObjectURL, revokeObjectURL: vi.fn() })
		const fetchMock = vi.fn().mockImplementation(async (input: string) => {
			const variant = input.includes('icon') ? 'icon' : 'full'
			return new Response(new Blob([variant], { type: 'image/svg+xml' }), {
				status: 200,
				headers: { 'Content-Type': 'image/svg+xml' },
			})
		})
		const urls = await loadBranding(fetchMock)
		expect(urls.bundled).toBe(false)
		expect(urls.full).toMatch(/^blob:/)
		expect(urls.icon).toMatch(/^blob:/)
		expect(fetchMock).toHaveBeenCalledWith('/v1/branding/logo?variant=full')
		expect(fetchMock).toHaveBeenCalledWith('/v1/branding/logo?variant=icon')
	})

	it('revokes previous object URLs on reload so new logos are not cached', async () => {
		let counter = 0
		const createObjectURL = vi.fn(() => `blob:logo-${++counter}`)
		const revokeObjectURL = vi.fn()
		vi.stubGlobal('URL', { createObjectURL, revokeObjectURL })
		const fetchMock = vi.fn().mockImplementation(
			async () => new Response(new Blob(['x'], { type: 'image/png' }), { status: 200 }),
		)
		const first = await loadBranding(fetchMock)
		expect(first.full).toBe('blob:logo-1')
		await loadBranding(fetchMock)
		expect(revokeObjectURL).toHaveBeenCalledWith('blob:logo-1')
		expect(revokeObjectURL).toHaveBeenCalledWith('blob:logo-2')
	})
})
