export const pointerQuery = '(pointer: coarse)'
export const narrowQuery = '(max-width: 48rem)'

export type ViewportAnswers = {
	coarsePointer: boolean
	narrow: boolean
}

export function isPhoneViewport(answers: ViewportAnswers): boolean {
	return answers.coarsePointer && answers.narrow
}

export type MediaLike = {
	matches: boolean
	addEventListener?: (type: 'change', listener: () => void) => void
	removeEventListener?: (type: 'change', listener: () => void) => void
}

export function phoneNow(matchMedia: (query: string) => MediaLike): boolean {
	return isPhoneViewport({
		coarsePointer: matchMedia(pointerQuery).matches,
		narrow: matchMedia(narrowQuery).matches,
	})
}

export function watchPhoneViewport(
	matchMedia: (query: string) => MediaLike,
	onChange: (phone: boolean) => void,
): () => void {
	const pointer = matchMedia(pointerQuery)
	const width = matchMedia(narrowQuery)
	const update = () => onChange(isPhoneViewport({ coarsePointer: pointer.matches, narrow: width.matches }))
	update()
	pointer.addEventListener?.('change', update)
	width.addEventListener?.('change', update)
	return () => {
		pointer.removeEventListener?.('change', update)
		width.removeEventListener?.('change', update)
	}
}
