# Task: exclude video, podcast and event stubs from the corpus export feed

## Context

The upstream search service publishes a paginated JSON export at
`GET /export/items`, which the research app ingests as its corpus. That
corpus is used for citation-backed research reports, so every item in it must be a
work a report can legitimately quote as evidence.

Two problem classes have been found in the ingested corpus, both traced back to items
this feed emits:

1. **Video, podcast and event stubs.** Pages that are really a player or a notice
   with a teaser paragraph, ending in a "join as a member" / "watch full episodes"
   call to action. Example: *"Why Ukraine is fighting a secret war in Africa"*
   (breakthroughnews.org) — 1,156 characters of teaser, then a membership pitch. A
   research report cannot cite these: there is no argument in them to quote.
2. **Event notices.** *"SMAIAS-ASN Summer School 2026"*, *"Friday Night Forums 6"*,
   *"A Collection of Writings and Drawings"* — announcements of a thing, not the thing.

The consuming side measured the corpus on 2026-12-26 and found that **length alone is
not a usable filter**: 777 of 12,464 articles are under 1,500 characters and they are a
smooth tail of genuine short news briefs, with none under 500. **The membership call to
action alone is not usable either**: 407 documents carry it, with a mean body of 14,936
characters and a maximum of 229,615, because a long real article may mention joining.
The two signals are only reliable **together**, plus a title signal for items that
announce their own form.

## What to build

### 1. Exclude these classes from the export feed

The export query lives in `webhook/cmd/search/internal/db/export.sql.go` (generated
from the SQL in the same package's source query file — edit the query, regenerate, do
not hand-edit generated code). It already excludes compilations and malformed rows:

```sql
WHERE ei.status = 'published'
  AND ei.is_compilation IS NOT TRUE
  AND NULLIF(BTRIM(COALESCE(ei.title, '')), '') IS NOT NULL
  ...
```

Add a stub exclusion in the same idiom, as a named SQL predicate or CTE so the reason
is visible at the call site. An item is a stub when **either** holds:

**Rule A — short and carrying a membership/watch pitch.** The body is under 1,500
characters and matches any of:

- `member today`
- `watch full episodes`
- `join` within a few words of `member`
- the publisher's own membership URL (a host followed by `/member`, `/join`,
  `/subscribe`, or `/support`)

**Rule B — announces its own form in the title, and is short.** The title matches any
of the following and the body is under 700 characters:

- `VIDEO:` / `video` / `watch` / `livestream`
- `podcast` / `episode`
- `webinar` / `summer school` / `conference` / `symposium` / `call for papers` /
  `seminar` / `lecture series` / `book launch` / `forum` / `workshop`

Use POSIX regex syntax that PostgreSQL accepts. `\b` word boundaries are **not**
supported in this PostgreSQL flavour; use `(^|[^a-z])` and `([^a-z]|$)` instead. All
matching is case-insensitive.

**Apply both rules to articles only.** A book or a report of genuine length must never
be caught: gate the predicate on the item's `type` being the article equivalent, and
measure the body on `full_text`.

On the consumed corpus these rules selected 90 documents, and every one inspected was
a video post, event notice or podcast stub. Treat that number as a sanity check on the
upstream side: if your rule selects far more, it is too broad; if it selects none, the
body column you matched on is empty.

### 2. Make the exclusion observable

A silent filter is indistinguishable from a broken feed. Do both:

- **A count.** The export response should report how many published items the stub
  rules excluded, next to whatever counts it already returns, so a shrinking feed is
  explained rather than mysterious.
- **A log line** on each export request: items emitted, items excluded as stubs, and the
  two rule counts separately. Follow the logging style already in the service.

### 3. Do not delete the rows

Excluding an item from the export is a **read-side** filter. Do not delete, mutate or
re-status any stored row, and do not touch embeddings. The items stay where they are for
the site's own pages; only the research feed stops offering them.

### 4. Tests

Follow the existing test style in `webhook/cmd/search/export_handler_test.go`:

- an item that is short **and** carries a membership CTA is excluded;
- an item that carries the CTA but has a long body is **kept** (this is the case that
  makes a naive rule wrong — 407 such items exist in the real corpus);
- an item that is short with no CTA and no title signal is **kept** (a genuine news
  brief);
- a `VIDEO:`-titled item under 700 characters is excluded;
- a `conference`-titled item under 700 characters is excluded;
- a book of any length is kept;
- the excluded count in the response equals the number of items filtered, and the two
  rule counts sum to it.

### 5. Do not change

- The response shape beyond adding the exclusion count.
- The auth on the export route.
- Pagination or cursor semantics: exclusion must not cause a page to come back short
  in a way that breaks a client's cursor walk. If your filter is applied after
  pagination, the page size must still be honoured from the filtered set.

## Verification

- `make verify` (or the repo's equivalent gate) green.
- Query the real database for both rule counts and paste the numbers into the pull
  request description, with three example titles from each rule.
- Confirm the export still returns the same shape by diffing one page before and after
  against a saved copy.

## Reporting back

Give: the two rule counts on the real data, three example titles per rule, the number of
items the feed now excludes per page on average, and whether any item you inspected
looked like a false positive. If a rule catches something that reads like a real
article, say so and propose the narrower predicate rather than shipping the broad one.
