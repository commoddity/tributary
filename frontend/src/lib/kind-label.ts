/**
 * kindLabel is the reader-facing name of a work kind: the API speaks in slugs,
 * and a slug in a pill reads as a database value rather than a choice.
 */
const NAMES: Record<string, string> = {
  article: 'Articles',
  book: 'Books',
  podcast_episode: 'Podcast episodes',
  video: 'Videos',
  report: 'Reports',
  documentary: 'Documentaries',
}

export function kindLabel(kind: string): string {
  const known = NAMES[kind]
  if (known) return known
  const words = kind.replace(/_/g, ' ').trim()
  if (words === '') return kind
  const capitalised = words.charAt(0).toUpperCase() + words.slice(1)
  return capitalised.endsWith('s') ? capitalised : `${capitalised}s`
}
