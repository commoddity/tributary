import { ref } from 'vue'

import bundledIcon from '@/assets/brand-icon.svg'
import bundledFull from '@/assets/brand-full.svg'

export type BrandingUrls = {
	full: string
	icon: string
	bundled: boolean
}

export type SiteMeta = {
	name: string
	description: string
	imagePath: string
}

export const defaultSiteName = 'Research'

export const branding = ref<BrandingUrls>({
	full: bundledFull,
	icon: bundledIcon,
	bundled: true,
})

/** brandingSettled reports whether the instance's own mark has been resolved, so
 *  a screen can wait for it rather than flashing the bundled one first. */
export const brandingSettled = ref(false)

export const site = ref<SiteMeta>({
	name: defaultSiteName,
	description: 'Search a corpus and ask questions with cited answers.',
	imagePath: '/v1/branding/favicon',
})

let objectUrls: string[] = []

export function revokeBrandingUrls(): void {
	for (const url of objectUrls) {
		URL.revokeObjectURL(url)
	}
	objectUrls = []
}

export async function loadBranding(fetchImpl: typeof fetch = fetch): Promise<BrandingUrls> {
	revokeBrandingUrls()
	const [full, icon] = await Promise.all([readLogo(fetchImpl, 'full'), readLogo(fetchImpl, 'icon')])
	void loadSiteMeta(fetchImpl)
	brandingSettled.value = true
	if (!full || !icon) {
		branding.value = { full: bundledFull, icon: bundledIcon, bundled: true }
		return branding.value
	}
	branding.value = { full: full.url, icon: icon.url, bundled: false }
	return branding.value
}

/** loadSiteMeta fills the instance's own name so no surface shows the product's. */
export async function loadSiteMeta(fetchImpl: typeof fetch = fetch): Promise<SiteMeta> {
	try {
		const res = await fetchImpl('/v1/branding/meta')
		if (res.status !== 200) {
			return site.value
		}
		const body = (await res.json()) as { name?: string; description?: string; image_path?: string }
		site.value = {
			name: body.name?.trim() || defaultSiteName,
			description: body.description?.trim() || site.value.description,
			imagePath: body.image_path || '/v1/branding/favicon',
		}
	} catch {
		return site.value
	}
	return site.value
}

type LoadedLogo = { url: string }

async function readLogo(fetchImpl: typeof fetch, variant: 'full' | 'icon'): Promise<LoadedLogo | null> {
	try {
		const res = await fetchImpl(`/v1/branding/logo?variant=${variant}`)
		if (res.status !== 200) {
			return null
		}
		const blob = await res.blob()
		const url = URL.createObjectURL(blob)
		objectUrls.push(url)
		return { url }
	} catch {
		return null
	}
}
