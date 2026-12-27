export type MethodReportView = 'comparison' | 'timeline' | 'simple' | 'prose'

export type ShippedMethod = {
  name: string
  hue: string
  showsPlan: boolean
  reportView: MethodReportView
  startPlaceholder: string
  followUpPlaceholder: string
}

export const SHIPPED_METHODS: ShippedMethod[] = [
  {
    name: 'simple-retrieval',
    hue: 'retrieval',
    showsPlan: false,
    reportView: 'simple',
    startPlaceholder:
      'Describe the question you would like answered: what do you want to retrieve, look up or find in the corpus...',
    followUpPlaceholder: 'Ask a follow-up — it answers directly from the corpus without a plan.',
  },
  {
    name: 'literature-review',
    hue: 'survey',
    showsPlan: true,
    reportView: 'prose',
    startPlaceholder:
      'Describe the research plan you would like to begin: what do you want to learn, research, analyze, retrieve or deconstruct...',
    followUpPlaceholder: 'Ask a follow-up in this thread — it will plan a new research turn.',
  },
  {
    name: 'compare-sources',
    hue: 'compare',
    showsPlan: true,
    reportView: 'comparison',
    startPlaceholder:
      'Describe the comparison you would like to begin: what do you want to compare, contrast or set beside other sources...',
    followUpPlaceholder: 'Ask a follow-up — it will plan a new research turn comparing the sources.',
  },
  {
    name: 'build-a-timeline',
    hue: 'timeline',
    showsPlan: true,
    reportView: 'timeline',
    startPlaceholder:
      'Describe the timeline you would like to begin: what do you want to trace, order or follow over time...',
    followUpPlaceholder: 'Ask a follow-up — it will plan a new research turn ordered by period.',
  },
]

export function shippedMethod(name?: string): ShippedMethod | undefined {
  const key = (name ?? '').trim()
  return SHIPPED_METHODS.find((method) => method.name === key)
}
