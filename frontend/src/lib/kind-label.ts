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

const SINGLE: Record<string, string> = {
  article: 'Article',
  book: 'Book',
  podcast_episode: 'Podcast episode',
  video: 'Video',
  report: 'Report',
  documentary: 'Documentary',
  other: 'Other',
}

/** kindName is the singular reader-facing label, e.g. the Read tab's Media badge. */
export function kindName(kind: string): string {
  const known = SINGLE[kind.trim().toLowerCase()]
  if (known) return known
  const words = kind.replace(/_/g, ' ').trim()
  if (words === '') return kind
  return words.charAt(0).toUpperCase() + words.slice(1)
}

/** kindBadgeClass is the shared subtle colour standard for kind badges. */
export function kindBadgeClass(kind: string): string {
  switch (kind.trim().toLowerCase()) {
    case 'article':
      return 'border-orange-300/70 bg-orange-100 text-orange-900 dark:border-orange-400/40 dark:bg-orange-500/15 dark:text-orange-300'
    case 'book':
      return 'border-purple-300/70 bg-purple-100 text-purple-900 dark:border-purple-400/40 dark:bg-purple-500/15 dark:text-purple-300'
    default:
      return 'border-border bg-muted text-muted-foreground'
  }
}

/** kindPillActiveClass is the selected style for a media-type toggle pill. */
export function kindPillActiveClass(kind: string): string {
  const normalised = kind.trim().toLowerCase()
  if (normalised === 'article' || normalised === 'book') {
    return kindBadgeClass(kind)
  }
  return 'bg-foreground text-background border-foreground'
}
