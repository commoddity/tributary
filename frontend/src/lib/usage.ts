import { authHeaders } from './api'

export type UsageMe = {
  daily_quick_limit: number
  daily_quick_used: number
  daily_research_limit: number
  daily_research_used: number
  research_plans_today: number
  research_plans_all_time: number
}

export async function getUsageMe(): Promise<UsageMe> {
  const res = await fetch('/v1/usage/me', { headers: authHeaders() })
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { message?: string }
    throw new Error(body.message ?? 'Usage could not be loaded.')
  }
  return (await res.json()) as UsageMe
}
