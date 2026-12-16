# Absorbed — Scope a question before it is asked

**Status**: Absorbed
**Absorbed into**: [`planning/intents/F11.md`](../F11.md) on 2026-12-12, as the tasks that are
now T64, T65 and T71. The web-search half moved to [`planning/intents/F14.md`](../F14.md).
**Was**: F17 of 18. The id F17 now names *Research quality judged by people who asked the
questions*.

This file is kept for its reasoning, not as a source of truth. Its decisions were rewritten
into F11's decision list; F11's Provenance table says which of them became which decision, and
which changed. Read F11 first.

---


**Status**: Proposed
**Confirmed**: —
**Feature**: F17

## Outcome

Before the first question in a thread, a reader says what that question may read. A
collapsible **Question scope** panel, docked where F15's Modify Plan panel sits, offers
four controls: whether news outlets are included, which kinds the library may be cited
for, a publication-date range, and whether the web is searched. The choice is stored on
the job, copied onto follow-ups, applied by every search the harvest makes, and printed
as one line on the report and its three exports.

The panel closes the moment a job exists. It is not a second checkpoint: once a plan is
drafted, Modify Plan is the only dock, and scope is no longer editable.

## Why now

F07 built a research path that searches the whole corpus for every sub-question. F16
adds a web leg behind an explicit enable, and left open how that enable is stored and
surfaced. F15 makes the plan the reader's, but only after the plan exists — by then a
harvest aimed at the wrong material is already a job whose plan was written for it.

The corpus also carries a distinction the product cannot yet express. A provider may mark
a publication as journalism: an outlet that reports events, as against a book, a paper or
an opinion piece. Search can already filter by kind and by publication date, so the
material to honour the distinction is there. What is missing is a place for the reader to
state it before the first prompt, and a job field that remembers it.

## User

A researcher who wants a book-and-article question kept clear of news outlets, or a
question bounded to a period, or a question that also reads the open web — and who needs
the report to say which of those was asked for, so a reader of the report knows what was
searched and what was left out.

## Success

- A document may carry `is_journalism`. The import JSONL accepts it as an optional
  boolean; omitted and `false` are the same, and a producer with no concept of journalism
  still imports. A `true` is stored on the document. The document schema gains the same
  optional property because the importer's only write path is `PUT /v1/documents`, and a
  payload that omits it stays valid.
- News outlets default to included. Turning them off drops only documents stored `true`.
  A library where no document is marked still runs; the report states that news outlets
  were excluded, and does not warn that the library is unmarked.
- Kind pills are the kinds the library actually holds, except `other`. All start on. The
  job stores that allow-list. `other` is never searched. An omitted kind list is resolved
  at start to every held kind except `other` and then stored, so a follow-up keeps the
  parent's list rather than growing as the corpus grows.
- Dates are two optional bounds; blank means no bound on that side. The same bounds limit
  corpus documents and, when web search is on, the web query (`after:` / `before:`).
- Search the web defaults off. The panel is the only control that sets the job's
  `web_search` flag. Web findings stay in F16's separate section, and they are not
  filtered as news outlets.
- Every kind pill off is allowed only when web search is on; otherwise the create request
  is refused with a reason the panel shows. On a web-only job the news-outlet control is
  disabled and the scope line says the library was not searched. Dates still apply to the
  web query.
- Follow-ups inherit the stored scope and do not show the panel.
- The planner is told the scope in one sentence, so it does not ask for material the
  harvest will not see.

## Constraint

- Builds on F07's job and report contract, F15's checkpoint (this panel does not replace
  it) and F16's web leg and `web_search` column.
- **The zero value of a Go `bool` must not mean "exclude news".** An omitted field means
  include; only an explicit `false` stored on the job excludes. A request struct decoded
  from JSON cannot tell omitted from false without a pointer or a second field, and the
  wrong choice silently narrows every default job.
- The flag is a property of the publication, not of the text. It does not separate a paper
  from an opinion piece, and the panel copy says so rather than implying a taxonomy the
  corpus does not carry.
- The provider's export does not select the flag today. Until the provider emits it and a
  re-import stores it, every document is `false`, and excluding news outlets drops
  nothing — which is exactly what omitted means. The report's scope line states what was
  asked for; it never claims a drop the harvest did not make.
- No test and no CI step may call the open web or a paid API. The web query's date
  operators are asserted against a fake endpoint.
- **The new-chat copy must name the question scope when this lands.** `NewResearchSession.vue`
  describes what a question becomes and says nothing about scope, because scope does not exist
  yet. When F17 ships, that copy must say that a reader can narrow what a question may read —
  the kinds, the dates, news outlets, and the web — before asking it, so the panel is not
  discovered only after a report has been aimed at the wrong material. The suggestion bubbles
  are unaffected: they are draws from the corpus, not a control.

## Out of scope

- A publisher picker (include or limit to named publications). The `sources` filter
  exists and this is a real control, but a corpus can hold dozens of titles and a long
  list does not belong on the pre-question panel. Recorded in `planning/FUTURE.md`.
- A piece-level genre (news / scholarship / opinion). The corpus has one publisher
  boolean, not a taxonomy.
- The secondary-source product in `planning/FUTURE.md` (primary text against its
  reception). This feature filters the corpus; it does not add a second evidence kind.
- Classifying web results as journalism. The search provider has no such flag.
- Editing scope after the question is asked, including from the Modify Plan checkpoint.
- Per-line constraint chips, which stay in F15. A per-line date chip may narrow inside
  this range and must not widen it.

## Quality bar

- The import change is covered both ways: an item with the field and an item without it
  produce the expected stored value, and an old document payload without the property
  still validates.
- The journalism filter is proved at the search layer, not only through a research job:
  excluded documents do not appear in hits, and included ones do.
- The scope reaches every search the harvest makes. A test asserts a corpus search carries
  the job's kinds, dates and news filter, rather than only that the job row holds them.
- The web query carries `after:` and `before:` when the job is date-bounded and omits them
  when it is not.
- The report and all three exports carry the same scope sentence, and a corpus-only
  report's wording is unchanged by this feature when the scope is default.

## Panel copy

Docs and UI use these sentences, so the panel and the page cannot drift apart.

- **News outlets** — "Outlets marked as journalism, which report events. This does not
  separate a paper from an opinion piece. Off drops those documents from the library. It
  does not filter the web."
- **Kinds** — "What this library may be cited for. Anything filed as other is never
  searched."
- **Published** — "Limits the library by publication date, and the web search when that
  is on. Leave either blank for no bound on that side."
- **Search the web** — "Adds a separate section of findings from the open web. Those
  pages are not treated as news outlets."
- **Collapsed label** — "Question scope". The default summary reads "Library kinds, news
  outlets included"; any departure replaces it with the departures alone, for example
  "Books only · news outlets excluded · 2010–2020 · web on".

## Slice shape

vertical user paths

One reader-visible path, widened once: a marked item can be filtered, a scoped job
applies it, the panel sets it before the first prompt, then the proof.

## Decisions

1. **The switch is the provider's publication boolean, not its resource-type slug.** The
   provider carries both: a boolean copied onto each item at ingest (meaning "this outlet
   reports events"), and a publisher-category slug with a similar name. The slug is
   coarser and is a property of the site's category, not of the item; the boolean is what
   its own search API exposes as its news filter. Tributary imports items, so the item's
   boolean is the field it can filter on.
2. **A closed set of four controls, each with one sentence.** No publisher picker, no
   language, no "within N years" presets, no opinion-versus-paper control. The panel is
   collapsed on an empty thread and leaving it closed is the ordinary path: defaults match
   today's research except that `other` is never searched. The closed summary lists only
   departures from the default. The costs are accepted: web pages can still be news sites
   when library news outlets are off, so the copy says the switch is library-only; kind
   pills change what a default job may cite once the library holds more than books and
   articles; the date range is the one control beyond the toggles, and it is two optional
   fields rather than a second vocabulary of presets.
3. **Scope is job-wide and chosen before planning.** It is not a per-line concern; F15
   owns per-line chips at the checkpoint. One scope for the job is what the planner can be
   told in one sentence, and what the report can state in one line.
4. **Empty kinds means web-only, and only when web is on.** This is one refusal rather
   than a silent empty search, and it makes "web only" expressible without a mode switch.
5. **The resolved kind list is stored, not the empty request.** A stored resolution keeps
   a follow-up identical to its parent when the corpus grows between the two.
6. **Omitted dates mean unbounded, and the same bounds reach the web.** One range read by
   both legs is easier to explain than two, and `after:`/`before:` already exist as query
   operators, so this needs no new schema on the web side.
7. **The report states the scope as asked, not as measured.** A line naming the kinds, the
   news-outlet choice, the dates and the web leg is a statement of intent a reader can
   check against the sources; a measured line ("1 document dropped") invites reading one
   number as coverage, and an unmarked library would make it read as a no-op.

## Proof

On the local stack, with scripted models and a fixture JSONL that marks one document
`is_journalism: true` and omits the field on another: a default question can cite both; a
question with news outlets off cites only the unmarked one and the report says news
outlets were excluded; a web-only question does not search the library and says so; and a
request with no kinds and no web search is refused with a reason.
