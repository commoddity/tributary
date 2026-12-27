import type { ReportContradiction } from './report-view'

export type ContinueModalSectionSectionKind = 'disagreements' | 'open_questions'

export type ContinueReportConfig = {
  disagreementsHeading: string
  disagreementsNote: string
  disagreementsReportNote: string
  openQuestionsHeading: string
  openQuestionsNote: string
  openQuestionsReportNote: string
  /** pairLabel formats a contradiction heading as a pair of named entities. */
  pairLabel: ((item: ReportContradiction, workA: string, workB: string) => string) | null
  /** whether the focus-works block is offered in the Continue report panel. */
  showFocusWorks: boolean
}

const DEFAULT_PAIR_LABEL = (_item: ReportContradiction, workA: string, workB: string): string => {
  const a = workA.trim()
  const b = workB.trim()
  if (a !== '' && b !== '') return `${a} and ${b}`
  return a || b
}

const CONFIGS: Record<string, ContinueReportConfig> = {
  'literature-review': {
    disagreementsHeading: 'Where the sources disagree',
    disagreementsNote:
      'Left open on purpose: the passages conflict and neither settles the other. Add one to carry it into the next research turn.',
    disagreementsReportNote:
      'Left open on purpose: the passages conflict and neither settles the other.',
    openQuestionsHeading: 'Still open',
    openQuestionsNote:
      'Questions this pass could not answer with the sources it read. Add one to carry it into the next research turn.',
    openQuestionsReportNote:
      'Questions this pass could not answer with the sources it read.',
    pairLabel: DEFAULT_PAIR_LABEL,
    showFocusWorks: true,
  },
  'compare-sources': {
    disagreementsHeading: 'Where the works disagree',
    disagreementsNote:
      'Left open on purpose: the works conflict and neither settles the other. Add one to carry it into the next research turn.',
    disagreementsReportNote:
      'Left open on purpose: the works conflict and neither settles the other.',
    openQuestionsHeading: 'Still open',
    openQuestionsNote:
      'Questions this comparison could not answer with the works it read. Add one to carry it into the next research turn.',
    openQuestionsReportNote:
      'Questions this comparison could not answer with the works it read.',
    pairLabel: (_item, workA, workB) => {
      const a = workA.trim()
      const b = workB.trim()
      if (a !== '' && b !== '') return `Where ${a} and ${b} disagree`
      if (a !== '') return `Where ${a} and another work disagree`
      if (b !== '') return `Where ${b} and another work disagree`
      return 'Where the works disagree'
    },
    showFocusWorks: true,
  },
  'build-a-timeline': {
    disagreementsHeading: 'Where the periods disagree',
    disagreementsNote:
      'Left open on purpose: the periods conflict and neither settles the other. Add one to carry it into the next research turn.',
    disagreementsReportNote:
      'Left open on purpose: the periods conflict and neither settles the other.',
    openQuestionsHeading: 'Periods the evidence leaves open',
    openQuestionsNote:
      'Questions and gaps these periods could not answer from the evidence. Add one to carry it into the next research turn.',
    openQuestionsReportNote:
      'Questions and gaps these periods could not answer from the evidence.',
    pairLabel: (_item, workA, workB) => {
      const a = workA.trim()
      const b = workB.trim()
      if (a !== '' && b !== '') return `Where ${a} and ${b} disagree`
      if (a !== '') return `Where ${a} and another period disagree`
      if (b !== '') return `Where ${b} and another period disagree`
      return 'Where the periods disagree'
    },
    showFocusWorks: true,
  },
  'simple-retrieval': {
    disagreementsHeading: 'Where the works disagree',
    disagreementsNote:
      'Left open on purpose: the passages conflict and neither settles the other. Add one to carry it into the next research turn.',
    disagreementsReportNote:
      'Left open on purpose: the passages conflict and neither settles the other.',
    openQuestionsHeading: 'Still open',
    openQuestionsNote:
      'Questions this answer could not settle with the works it read. Add one to carry it into the next research turn.',
    openQuestionsReportNote:
      'Questions this answer could not settle with the works it read.',
    pairLabel: (_item, workA, workB) => {
      const a = workA.trim()
      const b = workB.trim()
      if (a !== '' && b !== '') return `Where ${a} and ${b} disagree`
      if (a !== '') return `Where ${a} and another work disagree`
      if (b !== '') return `Where ${b} and another work disagree`
      return 'Where the works disagree'
    },
    showFocusWorks: false,
  },
}

/** continueReportConfig reads the Continue report panel's copy and controls off the
 * report's method. An unknown or absent method keeps the shared literature-review shape. */
export function continueReportConfig(method: string | undefined): ContinueReportConfig {
  return CONFIGS[method ?? ''] ?? CONFIGS['literature-review']!
}

export function continueReportConfigMethods(): string[] {
  return Object.keys(CONFIGS)
}
