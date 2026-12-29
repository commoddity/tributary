// Admin API calls. Every one requires the admin:manage permission on the token;
// the API is the authority and answers 403 otherwise.

import { APIError, authHeaders } from './api'

export type ProviderKeyMeta = {
  provider: string
  label: string
  last4: string
}

export type UserBalance = {
  provider: string
  balance_usd?: number
  weekly_drop_usd?: number
  read_at?: string
  note?: string
}

export type InstanceBalance = {
  provider: string
  total_usd?: number
  granted_usd?: number
  topped_up_usd?: number
  available: boolean
  weekly_drop_usd?: number
  read_at?: string
}

export type AdminUser = {
  id: string
  email: string
  email_verified: boolean
  blocked: boolean
  role: string
  daily_quick_used: number
  daily_quick_limit: number
  limit_is_override: boolean
  daily_research_limit: number
  daily_research_override: boolean
  spend_usd: number
  key: ProviderKeyMeta | null
  balance_usd?: number
  balance_note?: string
}

export type PricingUser = {
  subject: string
  email: string
  spend_usd: number
  outstanding_usd: number
  input_tokens: number
  cached_input_tokens: number
  output_tokens: number
  reasoning_tokens: number
  by_kind: Record<string, number>
  by_method: Record<string, number>
  by_provider: Record<string, number>
  route_reasons: Record<string, number>
}

export type PricingJob = {
  id: string
  method: string
  spend_usd: number
  state: string
  fallback_pinned: boolean
  fallback_reason?: string
  created_at: string
}

export type UserPricing = {
  subject: string
  email: string
  jobs: PricingJob[]
}

export type AdminSpend = {
  spend_usd: number
  outstanding_usd: number
  cap_usd: number
  subjects?: Record<string, { spend_usd: number; outstanding_usd: number }>
}

export type AdminSettings = {
  daily_quick: number
  daily_research: number
  monthly_cap_usd: number
  chat_provider?: string
  chat_model?: string
  chat_fallback?: string
  chat_choices?: string[]
  chat_routing?: string
  routing_choices?: string[]
  chat_key_last4?: string
  /** Write-only: a new instance key for the chat provider. */
  chat_key?: string
}

export type InviteResult = { id: string; ticket: string }

async function readJSON<T>(res: Response): Promise<T> {
  const body = await res.json().catch(() => ({}))
  if (!res.ok) {
    const error = body as { error?: string; message?: string }
    throw new APIError(res.status, error.error ?? 'unknown', error.message ?? 'request failed')
  }
  return body as T
}

/** loadUsers returns every user with their role and today's usage. */
export async function loadUsers(): Promise<AdminUser[]> {
  const res = await fetch('/v1/admin/users', { headers: authHeaders() })
  const body = await readJSON<{ users: AdminUser[] | null }>(res)
  return body.users ?? []
}

/** loadSpend returns month-to-date spend, outstanding reservations and the cap. */
export async function loadSpend(): Promise<AdminSpend> {
  return readJSON<AdminSpend>(await fetch('/v1/admin/spend', { headers: authHeaders() }))
}

/** loadSettings returns the instance defaults. */
export async function loadSettings(): Promise<AdminSettings> {
  return readJSON<AdminSettings>(await fetch('/v1/admin/settings', { headers: authHeaders() }))
}

/** inviteUser creates the user and returns a one-time ticket URL. */
export async function inviteUser(
  email: string,
  role: string,
  key?: string,
  label?: string,
): Promise<InviteResult> {
  const payload: Record<string, string> = { email, role }
  if (key) {
    payload.key = key
  }
  if (label) {
    payload.label = label
  }
  const res = await fetch('/v1/admin/users', {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSON<InviteResult>(res)
}

/** setUserKey sets or replaces one user's DeepSeek API key and returns metadata only. */
export async function setUserKey(id: string, key: string, label: string): Promise<ProviderKeyMeta> {
  const res = await fetch(`/v1/admin/users/${encodeURIComponent(id)}/key`, {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ key, label }),
  })
  return readJSON<ProviderKeyMeta>(res)
}

/** setUserRole replaces one user's role. */
export async function setUserRole(id: string, role: string): Promise<void> {
  const res = await fetch(`/v1/admin/users/${encodeURIComponent(id)}/roles`, {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ role }),
  })
  if (!res.ok) await readJSON(res)
}

/** setUserLimits writes a user's daily limits. Zero means "use the default". */
export async function setUserLimits(
  id: string,
  limits: { daily_quick?: number; daily_research?: number },
): Promise<void> {
  const res = await fetch(`/v1/admin/users/${encodeURIComponent(id)}/limits`, {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(limits),
  })
  if (!res.ok) await readJSON(res)
}

/** refreshUserBalance reads one user's provider balance now. */
export async function refreshUserBalance(id: string): Promise<UserBalance> {
  return readJSON<UserBalance>(
    await fetch(`/v1/admin/users/${encodeURIComponent(id)}/balance`, { headers: authHeaders() }),
  )
}

/** loadPricing returns every user's month-to-date bill broken down. */
export async function loadPricing(): Promise<PricingUser[]> {
  const body = await readJSON<{ users: PricingUser[] | null }>(
    await fetch('/v1/admin/pricing', { headers: authHeaders() }),
  )
  return body.users ?? []
}

/** loadUserPricing returns one user's jobs for the month. */
export async function loadUserPricing(id: string): Promise<UserPricing> {
  return readJSON<UserPricing>(
    await fetch(`/v1/admin/users/${encodeURIComponent(id)}/pricing`, { headers: authHeaders() }),
  )
}

/** loadInstanceBalance reads the account the instance pays from. */
export async function loadInstanceBalance(): Promise<InstanceBalance> {
  return readJSON<InstanceBalance>(await fetch('/v1/admin/balance', { headers: authHeaders() }))
}

/** saveSettings writes the instance defaults and the global cap. */
export async function saveSettings(settings: AdminSettings): Promise<void> {
  const res = await fetch('/v1/admin/settings', {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(settings),
  })
  if (!res.ok) await readJSON(res)
}

export type BrandingPreview = {
  full: string | null
  icon: string | null
  favicon: string | null
  ogImage: string | null
  siteName: string
  siteDescription: string
  indexable: boolean
}

export type BrandingUpload = {
  full?: string
  icon?: string
  favicon?: string
  ogImage?: string
  siteName?: string
  siteDescription?: string
  indexable?: boolean
}

let brandingObjectUrls: string[] = []

export function revokeAdminBrandingPreviews(): void {
  for (const url of brandingObjectUrls) {
    URL.revokeObjectURL(url)
  }
  brandingObjectUrls = []
}

async function loadBrandingBlob(path: string): Promise<string | null> {
  const res = await fetch(path)
  if (!res.ok) {
    return null
  }
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  brandingObjectUrls.push(url)
  return url
}

/** loadBrandingPreviews returns object URLs for the stored images and the stored name. */
export async function loadBrandingPreviews(): Promise<BrandingPreview> {
  revokeAdminBrandingPreviews()
  const [full, icon, favicon, ogImage, meta] = await Promise.all([
    loadBrandingBlob('/v1/branding/logo?variant=full'),
    loadBrandingBlob('/v1/branding/logo?variant=icon'),
    loadBrandingBlob('/v1/branding/favicon'),
    loadBrandingBlob('/v1/branding/og-image'),
    readSiteMeta(),
  ])
  return { full, icon, favicon, ogImage, ...meta }
}

async function readSiteMeta(): Promise<{ siteName: string; siteDescription: string; indexable: boolean }> {
  const fallback = { siteName: '', siteDescription: '', indexable: false }
  try {
    const res = await fetch('/v1/branding/meta')
    if (!res.ok) return fallback
    const body = (await res.json()) as { name?: string; description?: string; indexable?: boolean }
    return {
      siteName: body.name ?? '',
      siteDescription: body.description ?? '',
      indexable: body.indexable ?? false,
    }
  } catch {
    return fallback
  }
}

/** saveBrandingLogo uploads what was chosen; an omitted field keeps its stored value. */
export async function saveBrandingLogo(upload: BrandingUpload): Promise<void> {
  const body: Record<string, string | boolean> = {}
  if (upload.full !== undefined) body.full_logo = upload.full
  if (upload.icon !== undefined) body.icon_logo = upload.icon
  if (upload.favicon !== undefined) body.favicon_logo = upload.favicon
  if (upload.ogImage !== undefined) body.og_image = upload.ogImage
  if (upload.siteName !== undefined) body.site_name = upload.siteName
  if (upload.siteDescription !== undefined) body.site_description = upload.siteDescription
  if (upload.indexable !== undefined) body.indexable = upload.indexable
  const res = await fetch('/v1/admin/branding/logo', {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(body),
  })
  if (!res.ok) await readJSON(res)
}

/** clearBrandingLogo removes the custom logo so the bundled assets show. */
export async function clearBrandingLogo(): Promise<void> {
  const res = await fetch('/v1/admin/branding/logo', {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (!res.ok) await readJSON(res)
}
