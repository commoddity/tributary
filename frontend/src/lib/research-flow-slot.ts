export type ResearchFlowMessage = {
  role?: string
  kind?: string
  payload?: { job_id?: string } | null
}

export function researchFlowSlot(
  messages: ResearchFlowMessage[],
  jobId: string,
  holdCurrentReport = false,
): 'start' | 'end' | number {
  const placed = holdCurrentReport
    ? messages.filter(
        (message) => !(message.kind === 'research_report' && message.payload?.job_id === jobId),
      )
    : messages
  const reportIndex = placed.findIndex(
    (message) => message.kind === 'research_report' && message.payload?.job_id === jobId,
  )
  if (reportIndex >= 0) {
    const continued = placed.slice(reportIndex + 1).some((message) => message.role === 'user')
    if (!continued) return reportIndex
  }
  if (placed.some((message) => message.kind === 'research_report')) return 'end'
  return 'start'
}
