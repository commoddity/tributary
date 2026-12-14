import { expect, type Locator, type Page } from '@playwright/test'

/**
 * Shared plumbing for the live browser specs, which find a thread by what it holds rather
 * than by a hardcoded conversation id that exists on one machine only.
 */

/** signIn completes the PKCE exchange once. It fails with its own sentence when the auth
 * server does not let the run through, rather than timing out later on a plan card. */
export async function signIn(page: Page) {
  await page.goto('/')
  const button = page.getByRole('button', { name: /sign in/i })
  await button.or(page.locator('textarea[name="message"]')).first().waitFor({ timeout: 30_000 })
  if (!(await button.isVisible().catch(() => false))) return
  await button.click()
  await page.waitForURL(/localhost:8443|127\.0\.0\.1:8443/, { timeout: 30_000 })
  await page.locator('input[name=username]').fill('admin@example.test')
  await page.locator('input[name=password]').fill('Local-Admin-Password-1')
  await page.getByRole('button', { name: /continue|sign in|submit/i }).last().click()
  try {
    await page.waitForURL((url) => !url.href.includes(':8443'), { timeout: 30_000 })
  } catch {
    const shown = await page.locator('body').innerText().catch(() => '')
    throw new Error(
      `sign-in did not return from the auth server; the page still says: ${shown.slice(0, 200)}`,
    )
  }
  await page.locator('textarea[name="message"]').waitFor({ timeout: 30_000 })
}

/** open goes to a thread inside the app; a second goto would re-spend the PKCE exchange. */
export async function open(page: Page, id: string) {
  await page.evaluate((conversation) => {
    window.history.pushState({}, '', `/?conversation_id=${conversation}`)
    window.dispatchEvent(new PopStateEvent('popstate'))
  }, id)
}

export type Thread = {
  id: string
  /** kinds is every turn kind in the thread, so a spec can ask for a plan or a report. */
  kinds: string[]
  /** hasPreview is whether the card actually draws its search-results block: a confined
   * plan hides it, and works the plan already names are dropped from the list. */
  hasPreview: boolean
  /** relations is the relation count on the thread's plan, 0 when it holds none. */
  relations: number
  /** ideas is how many non-source concepts that plan draws. */
  ideas: number
}

/** threadsInSession lists the signed-in reader's threads with what each turn holds. */
export async function threadsInSession(page: Page): Promise<Thread[]> {
  return page.evaluate(async () => {
    const listed = await fetch('/v1/conversations?limit=50').then((r) => r.json())
    const out: {
      id: string
      kinds: string[]
      hasPreview: boolean
      relations: number
      ideas: number
    }[] = []
    for (const summary of listed.conversations ?? []) {
      const detail = await fetch(`/v1/conversations/${summary.id}`).then((r) => r.json())
      const messages = (detail.messages ?? []) as {
        kind?: string
        payload?: {
          expect?: unknown[]
          relations?: unknown[]
          concepts?: { kind?: string }[]
        }
      }[]
      const plan = messages.find((m) => m.kind === 'research_plan')?.payload
      const concepts = plan?.concepts ?? []
      const expected = plan?.expect ?? []
      const named = new Set((plan?.works ?? []).map((work) => String(work.title ?? '').toLowerCase()))
      const showsSearchResults =
        plan?.scoped !== true &&
        expected.some((work) => !named.has(String(work.title ?? '').toLowerCase()))
      out.push({
        id: summary.id,
        kinds: messages.map((m) => m.kind ?? ''),
        hasPreview: showsSearchResults,
        relations: plan?.relations?.length ?? 0,
        ideas: concepts.filter((c) => c.kind !== 'work' && c.kind !== 'actor').length,
      })
    }
    return out
  })
}

/** findThread returns the first thread holding a turn of `kind`, or '' when none does. */
export async function findThread(page: Page, kind: string): Promise<string> {
  const found = (await threadsInSession(page)).find((thread) => thread.kinds.includes(kind))
  return found?.id ?? ''
}

/** findPlanPreview returns a thread whose plan carries the search-results preview. */
export async function findPlanPreview(page: Page): Promise<string> {
  const found = (await threadsInSession(page)).find(
    (thread) => thread.kinds.includes('research_plan') && thread.hasPreview,
  )
  return found?.id ?? ''
}

/** findPlansWithRelations returns threads whose plans draw at least one arrow. */
export async function findPlansWithRelations(page: Page): Promise<string[]> {
  return (await threadsInSession(page))
    .filter((thread) => thread.kinds.includes('research_plan') && thread.relations > 0)
    .map((thread) => thread.id)
}

/** findPlanWithIdeas returns a thread whose plan draws `least` ideas or more. */
export async function findPlanWithIdeas(page: Page, least: number): Promise<string> {
  const found = (await threadsInSession(page)).find(
    (thread) => thread.kinds.includes('research_plan') && thread.ideas >= least,
  )
  return found?.id ?? ''
}

/** requireThread names the missing data rather than surfacing a bare "conversation expired". */
export function requireThread(id: string, what: string): string {
  expect(id, `no thread in this environment holds ${what}; run a research turn to create one`).not.toBe('')
  return id
}

/** appearsWithin is the waiting form of isVisible, whose own timeout option waits for nothing. */
export function appearsWithin(locator: Locator, ms: number): Promise<boolean> {
  return locator
    .waitFor({ timeout: ms })
    .then(() => true)
    .catch(() => false)
}
