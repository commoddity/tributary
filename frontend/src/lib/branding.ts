import { ref } from 'vue'

import bundledIcon from '@/assets/tributary-icon.svg'
import bundledFull from '@/assets/tributary.svg'

export type BrandingUrls = {
	full: string
	icon: string
	bundled: boolean
}

export const branding = ref<BrandingUrls>({
	full: bundledFull,
	icon: bundledIcon,
	bundled: true,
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
	const full = await readLogo(fetchImpl, 'full')
	const icon = await readLogo(fetchImpl, 'icon')
	if (!full || !icon) {
		branding.value = { full: bundledFull, icon: bundledIcon, bundled: true }
		return branding.value
	}
	branding.value = { full: full.url, icon: icon.url, bundled: false }
	return branding.value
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
