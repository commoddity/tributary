---
title: Research mode
description: How a question becomes a reviewed, cited report.
---

A research job is a row in Postgres. It outlives the process that started it. The steps in this page are the machine. Later steps fill in the plan, the evidence, and the report.

## States

```mermaid
stateDiagram-v2
    [*] --> planning
    planning --> awaiting_review
    planning --> harvesting: follow-up only
    awaiting_review --> harvesting
    harvesting --> writing
    writing --> reviewing
    reviewing --> harvesting: at most twice
    reviewing --> done
    done --> [*]
    failed --> [*]
    cancelled --> [*]
```

`failed` and `cancelled` can be reached from any state that is not already finished. `done`, `failed`, and `cancelled` do not move again.

**Stop is a pause, cancel is an ending.** `POST /v1/research/{id}/stop` takes a runnable job back to `awaiting_review` with the plan it drafted, and discards the evidence its harvest had read, because the plan it read for is about to be editable: keeping a finished sub-question would let a rewritten line be skipped while the report still cited what the old line found. `POST /v1/research/{id}/cancel` moves any active job to `cancelled` instead. The web app offers Stop while a run is in progress, because a reader who stops a run usually wants to change the plan rather than throw the question away, and asks before it acts.

The edges live in one table, `research.Transitions`, and `Allowed` refuses anything absent from it. A test walks the table and proves every state is reachable from `planning` and every terminal state has no exit, so a state cannot appear in the UI or a log without the machine being able to enter it.

A worker claims `planning`, `harvesting`, `writing`, and `reviewing`. It does not claim `awaiting_review`. That state waits for a person to approve the plan or cancel the job. Approving moves the job to `harvesting`.

`reviewing` may return to `harvesting` twice. A third return is refused. The other way out of `reviewing` is `done`.

**A report that stops at the cap says so.** When the review has gaps left and both rounds are spent (or the budget is), the job still finishes as `done` — the report is written and is not partial — but the thread gains a line naming what the review would have searched for again, up to three gaps and a count of the rest. Without it a job that ran out of rounds read exactly like one whose review found nothing. The same gap list goes on the `review_verdict` trace row as `unresolved`, and the reviewer's own list stays beside it as `reviewer_gaps`, so a check that fired can be told from one that did not.

## One step at a time

A worker claims a job by setting a lease (`research.lease_ttl`, default 30 seconds). The claim is one short update. The step then runs. Its output, the transition, and a usage row are committed together. If the worker is stopped during the step, the lease is released and nothing is written. Another worker can run the same step. A crash that does not release the lease waits until the lease expires, then the job can be claimed again.

The worker renews its own lease every third of the lease while the step runs. Without that renewal a step longer than the lease was reclaimed and restarted by the same worker before it could store anything, so a slow harvest looped forever and looked like a job that did nothing.

Two workers cannot commit the same step. The finish update matches the state and the worker that holds the lease. A job cancelled during a step loses its lease, and the worker stops rather than writing a result nobody owns.

## Budget

Creating a job reserves `research.job_budget_usd` (default 0.25) against the instance monthly cap and counts as one research request for that person today. The daily count is not returned if the job is cancelled. The reservation is.

Spend is recorded on the job and as a usage event tagged with the job id. It is what the step's model calls cost at the configured price sheets, not a figure a step reports about itself: every call a step makes is priced when the step commits, so a model the price table does not list spends nothing and a job can only be stopped by its budget for models that are priced. When spend passes the job budget, the job goes to `writing` if it already has evidence, and to `failed` if it does not. The transition records `budget_exhausted`. A step that fails commits no spend; its retry is charged to the attempt that succeeds.

The question text is stored on the job. It is not written to the info log. A transition log carries the job id, the two states, the actor, and the outcome.

## Planning

`POST /v1/research` with `{"question","method"}` creates a job and drafts a plan. `method` may be omitted; the default is `literature-review`. The draft uses the utility model and the names of topics and sources already in the corpus. It does not retrieve passages. A valid plan moves the job to `awaiting_review`. An invalid draft is retried once and, if it is still invalid, the job stays in `planning` and the request answers 422.

The create may also carry a **scope**, which is the ceiling every search the job makes must stay inside. `kinds` is the list of work kinds the question may cite; omit it and the job resolves to every kind the library holds except `other`, which is never searched, and stores that resolution. `news_mode` is the three-way news choice: `all` reads every outlet, `only` reads just those the provider marked as journalism, and `exclude` drops them. A single boolean could not express the middle answer, so `include_journalism` remains readable and is still honoured when `news_mode` is omitted, which keeps a caller written before the mode working unchanged. `published_after` and `published_before` are the publication-date bounds. `range_stated` says whether the reader answered the date question: omitted counts as answered, and `false` beside a date bound is refused so a control that was never shown cannot be read as a choice. A scope the harvest could not search is refused with `invalid_scope` and a sentence naming what to change; nothing is stored.

The scope is copied onto a follow-up rather than re-resolved, so a corpus that grows between the two runs does not widen the child. The plan is drafted knowing the scope in one sentence, so the planner does not ask for material the harvest will not search, and the report states the scope as asked — the method first, then the kinds, the news choice and the dates — in the Markdown, print page and EPUB alike. It states intent, never a dropped-document count.

The web app's **Research setup** strip is the composer's own top band: it sits on the prompt box with square bottom corners and a bottom border, so the two read as one control. A `?` beside it explains what the panel decides. Opening it floats the body over the page — not above it, not pushing anything — with the rest of the screen blurred behind an overlay, and the prompt and **Start research** disabled while it is open. The panel stages a draft: **Save** sends the whole answer with the first question and closes, **Discard** puts the draft back to the saved answer after asking; nothing exists on the server until a job does, so a reload with no job correctly shows the defaults. The strip names the chosen method in a badge beside its title, and carries the rest of the summary on a line of its own ("Articles only, News excluded"), so the saved answer is readable without opening anything, and an X in the body's top corner closes it. The badge sits on the strip and again in the panel's own header, from one component, because a reader scrolled into the panel still needs to know which method they are looking at. In a thread the same strip changes context rather than multiplying: it is the setup before a question, **Modify Research Plan** while a plan awaits review, and **Continue Report** after a report — one band, one behaviour, whatever state the thread is in. The two contexts that head a prompt box keep square bottom corners; the plan checkpoint replaces the box, so its band is a card with all four corners rounded and nothing to seam against. The panel's body is measured against the room between the app header and the strip: it grows upward from the strip, stops at the header, and scrolls inside that box, so a long panel is bounded rather than tall enough to leave the screen at both ends at once. The setup form in a thread states what the job was created with, the ceiling its harvest has been reading inside, and only the method stays adjustable. What the panel offers follows the chosen method: `works: filter` shows **Works to compare** directly under the method and requires at least two, `works: add` shows **Include specific sources** as optional with the include-only switch below it, and a method that declares no works mode shows no works control. Chosen works appear as removable chips beside a **Choose works** button, and all searching happens in a dialog: a query box, a **Search** button, and results that name the author, the publication, the year and the media type, because a bare title cannot tell two works apart. That search matches the title, the authors, the publication and the work's subjects, because a reader remembers a book by any of those, and it is a button rather than search-as-you-type: a list that redraws under the cursor makes a mistyped word look like an empty library. Results page twenty at a time with the match total, a **Prev**/**Next** pair and numbered pages, so a broad subject query reports "1–20 of 3,053 · page 1 of 153" instead of presenting its first page as the whole library; the works already chosen are excluded by the server, so those bounds describe the list the reader can actually pick from. That dialog's media-type filter is the setup's own **Media types** choice, written through rather than duplicated, and it narrows the search on the server — `GET /v1/research/sources` takes a repeatable `kind` parameter, and an omitted or empty one searches every kind the library holds. The methods are offered in reading order — literature review, compare sources, build a timeline, then any operator method by name — rather than the server's alphabetical order, which put the default last, and the field cannot be left unset. A chosen work remembers the media type it was found under, so deselecting that type warns beside the unsaved-changes line, in colour and by name ("1 chosen work will be removed: Books are deselected"), and Save drops the work rather than sending one the search can never return. A method that declares a stated range — `build-a-timeline` — also gets a **All time** switch, on by default, and turning it off reveals two calendar fields. The two are day pickers in a popover, because two inline calendars side by side push every control below them down the panel each time one is opened; the lower bound is the start of its day and the upper the end of its, so a work published at 23:00 on the last day is inside the period the reader named. A period with a missing or inverted end blocks Save with the sentence that says which, because the server reads an omitted bound as "no answer" rather than as a choice the reader never made. The requirement sentence and the labels come from `GET /v1/research/methods`, never from a string in the client. The panel reports why a save is blocked and the composer's own **Start research** is the only submit, so there is one action rather than two.

The plan has as many sub-questions as the question needs (at minimum two; twenty is a safety ceiling, not a shape), at most eight concepts, and at most six relations drawn only from `contradicts`, `mediates`, `reproduces`, `determines`, `transforms_into`, `presupposes`, and `expresses`. The same term may appear twice when the senses differ. Every idea carries a `sense` — a clause saying what it means here — and the diagram's own label is derived from it: the planner may write a shorter `gloss`, but a plan whose idea has only a sense is labelled from that sense rather than refused. Every relation carries a `why`: one sentence saying what the relation claims, because the predicate alone names a category and not an argument. A work or an actor needs no gloss, since it is not drawn. Those caps exist because the plan is a checkpoint a person reads: a real run produced fifteen concepts and twelve relations, and a plan that long is a form rather than a decision.

`GET /v1/research/{id}` returns that job to its owner. Another caller gets 404. Both routes require `research:run`. Creating a job counts against the daily research limit and reserves `research.job_budget_usd` on the monthly cap.

## Checkpoint

`GET /v1/research` lists the caller's jobs, newest first. `GET /v1/research/methods` lists the loaded method names with each one's description, when to use it, its works mode, whether it asks for a stated range (`needs_range`, which is what draws the setup's date control) and its requirement as one sentence. Both the plan card's picker and the pre-question setup panel read it.

A job in `awaiting_review` can be replaced wholesale with `PATCH /v1/research/{id}/plan`, sending `{"revision", "plan"}`. `revision` is the job's `plan_revision`, an integer that only increases: an editor holding an old number gets 409 `stale_plan` rather than overwriting a newer plan. It replaces an earlier guard on the plan's prompt-version string, which is constant for the life of a job and so could never detect a concurrent edit. The edited plan goes through the same validator the planner used, so an edit that breaks a rule is a 400 with the reason. An edit in any other state is 409 `wrong_state`. The stored plan turn is rewritten in the same request, so the card shows the plan the job now holds.

`GET /v1/research/sources?q=` finds corpus works for the checkpoint's **Focus works** control. It is a substring match on the title, the authors, the publication and the work's subjects, returning id, title, authors, year, kind and publication, and it searches *works* rather than passages — a reader adding a focus work needs a book, not a chunk. It answers one page at a time (`page`, twenty to a page) with `total`, `matched` and `per_page`, so the dialog can say "21–40 of 3,053" instead of implying its first page is the library. Works named in the repeatable `exclude` parameter are left out of `sources` and `total` but still counted in `matched`, which is how the dialog tells "no work matches" from "every match is already chosen". An empty `q` answers an empty list rather than an error.

### What the checkpoint calls things

Three different things used to share the word "source", which made the card hard to read even for the person who built it. They are now distinct:

| Term | Means | Where it comes from |
| --- | --- | --- |
| **Focus works** | The works the plan is about, by title | The planner's `work` concepts, resolved against the corpus |
| **Search results** | What this library returns for the plan's ideas right now | One retrieval pass over the plan's concept terms, shown as a preview; absent when the search is confined |
| **Cited** | The works the report actually quoted | The evidence the writer cited, numbered in the report |

**A focus work you add is read as well as the corpus, not instead of it.** Naming a work in the plan is not enough to get it read, because a sub-question's queries are about the plan's ideas; so a work you add at the checkpoint is searched on every sub-question in addition to the corpus-wide search. The **Only focus on these works** switch in the panel changes that: on, the search is confined to the named works and nothing else. The pre-question setup asks the same question in its own words — **Include these works** or **Only include these works**, under **Include specific sources** — and the answer travels with the first question as `focus_only`, so a reader who wants a monograph says so before any plan is drafted. The card states which of those you are getting, because a reader approving a plan needs to know whether the report will cite only what is listed.

The confinement is enforced in the harvest rather than described to the model. Under `focus_only` the search carries a document filter and the corpus fallback is suppressed, so a query that finds nothing inside those works yields no evidence rather than evidence from elsewhere; the plan card's **Search results** preview is filtered the same way, and is omitted altogether when the search cannot leave the named works. If the library holds none of the works the reader confined to, the job fails with `focus_works_unavailable` instead of running a corpus-wide search and calling it the answer.

The planner's own named works still narrow the search when the corpus holds at least two of them — that is the depth a question about particular texts wants. One is a monograph rather than a comparison, so a single named work leaves the search corpus-wide unless the switch is on.

A plan naming no works at all is valid and common: the question is about a topic, so the corpus is the subject and the search chooses. That card says **No focus works** and shows only the search results.

The **Modify research plan** panel opens over the page from the strip above the composer. Every part of it is a collapsible block with an Aboreto heading, a one-sentence subheader, and a count, and only one is open at a time. **What should change?** comes first and is the only block open on arrival, because that is the plainest way to change a plan: the model rewrites it and the validator checks the result. Below it sit the questions, the focus works, and the ideas. The questions are text areas that grow with the text and can be dragged taller, with **Add question** beneath them and a delete on each line that asks first. Adding and removing are staged like every other control: a line you add is saved as the whole list on **Save modified plan**, its searches written on the server then. A plan reads for at least two questions and at most twenty, so the deletes are disabled at two and the button is disabled at twenty, and nothing is written on either click. The focus works list the plan's own works above the ones the reader added, each with a delete that asks first, and a search that opens the same dialog the research setup uses. Below them sits the same include-only switch the setup offers — **Include these works** or **Only include these works** — because an arrow is the plan's argument only if the harvest reads the works it names, and the reader is the one who decides whether that means these works alone or these works as well as the corpus. The ideas editor asks for a term and what it means, and nothing else: the diagram's label is derived from the meaning rather than typed twice, and removing an idea asks before it drops.

The panel offers only what a reader can change, so it has no connections block. An arrow is a derived claim rather than a thing to type, and showing one here invited edits the panel could not honour. The plan card still lists them read-only under **How the ideas connect**.

A footer holds the two ways out: **Discard** on the left of the buttons with an unsaved-changes line beside it, and **Save modified plan** on the right, disabled until something is staged. An X or a click on the blurred page asks before throwing staged work away, and Discard asks too, because a clean panel and a full one look the same from the outside. Saving a change to anything the plan asserts about its ideas — an idea's term, sense or kind, or a source it reads — redrafts the arrows on the server in one utility call, because an arrow about a term the reader has just redefined no longer describes it; the redraft starts from the ideas that remain, so an arrow that depended on a removed idea goes with it. **No edit to the question list redrafts anything**: the redraft prompt is built from the ideas, the question and the method, and never reads a sub-question, so calling the model for a rewritten line would cost a request whose prompt is identical to the one before it. That is why adding, removing and rewriting a question are all free. The redraft runs when the reader presses **Save modified plan**, never per keystroke, and never when an idea is removed: a removal only stages, like every other control in the panel. An arrow the redraft returns is kept only if both its endpoints still exist, its predicate is one of the seven, and it carries a claim. If the redraft cannot be made, the save is refused rather than stored: keeping the old arrows would describe a plan the reader has left behind, and storing none would drop the argument. The arrows still reach the writer as "the plan's argument, which this report must answer", and the reviewer still turns one the report never addresses into a re-harvest gap. Nothing is written until the reader presses **Save modified plan**, or **Start research**, which applies any staged changes first behind a confirmation dialog. A method or focus-work change is written directly through `PATCH /plan`; an instruction is prose, so it goes to `POST /v1/research/{id}/edit` and only the model can act on it.

`POST /v1/research/{id}/edit` applies a change to a plan awaiting review. `instruction` is a change a person described in words: the model rewrites the plan, the same validator checks it, and the response carries a sentence saying what changed. That is how a plan is edited in the chat, by replying to it. `method` is applied by the server rather than described to the model, because a chosen method is a fact: routing *"use compare-sources"* through the planner produced edits that reported success and changed nothing. A method-only edit re-drafts the questions from the job's question, since the old ones were written for the old method. At least one of the two fields is required. An unknown method is 400 `unknown_method`; a job that is not awaiting review is 409 `wrong_state`.

`POST /v1/research/{id}/approve` moves `awaiting_review` to `harvesting`, and it is the only way a job starts reading. `POST /v1/research/{id}/cancel` moves any active job to `cancelled`. Both write an event with the caller as actor and both refuse a job that has already left the state they expect.

Research is the only mode. There is no Chat/Research switch: an uncited quick answer was a second, weaker way to ask the same question, and a cited answer is this product's whole value. Every question from the composer creates a research job against that conversation (`"conversation_id"` on the create request), and the plan and the report arrive as turns in the same thread. `/research` lists past jobs and opens the thread each belongs to.

The composer is disabled while a job runs — between `planning` and `done`, and while a plan waits for review — because there is nowhere for the text to go. It re-enables when the report lands, and from then on the composer carries the **Follow-up** actions.

A follow-up is one of two things, chosen before typing. **Answer from this report** is a clarification: one retrieval confined to the report's cited works, one generation, and the citation contract a report gets, streamed into the thread as a `chat` turn. It creates no job, no plan and no checkpoint. **Research further** starts a new job in the same thread with no plan review, inheriting the previous turn's method and focus works.

`POST /v1/research/{id}/clarify` streams a clarification. A clarification answers only from the report's evidence and the passages a search of the cited works returns; it never searches the wider corpus, and it says so when those works cannot answer.

## Harvest

After approval the worker runs a bounded research pass per sub-question. Each turn searches, then shows the model a shortlist — title, section and the opening of each passage — and asks which are worth reading. The chosen passages are then sent **in full**, and the model answers with what it keeps as `{"chunk_id", "quote", "note"}`. The two stages exist because a one-stage prompt clipped every passage to 400 characters while the median chunk is over 1,800, so the model could never quote anything and returned an empty list.

A chunk id the loop did not see is dropped, and so is a quote that is not a substring of the passage after whitespace, case and line-break hyphen normalization. A formulation that is contested is kept on both sides rather than resolved.

Each sub-question that finishes is recorded, so a restarted harvest runs only what did not finish. Research searches use fused order rather than the reranker (`research.rerank`, default `false`): ranking a hundred candidates through a remote model cost about ten seconds a query. The whole step is capped at four minutes. A harvest that keeps evidence for some sub-questions but not others writes a partial report naming the ones the corpus did not answer; a harvest that keeps nothing at all fails the job with `no_evidence`.

## Report

`GET /v1/research/{id}/report` returns the stored report: a summary, its sections, a synthesis, contradictions with a citation on each side, open questions, and the sources.

The sections follow the method the plan chose. `literature-review` writes one section per sub-question, in the writer's order. `compare-sources` writes one section per named work, because a comparison that answers the sub-questions instead never states what each work holds against the others; a draft organised the other way is repaired once and then rejected. `build-a-timeline` writes one section per period the plan declares, and code puts them in the plan's period order rather than asking the model to sort what it cannot date. A section whose paragraphs all cite nothing is dropped rather than printed empty.

The model writes each evidence id into the paragraph, immediately after the claim it supports, and code rewrites those ids to dense footnote numbers in reading order: `[1]` is the first passage the report cites and nothing is skipped, so a reader following the markers meets them in sequence. A marker stays where the writer put it — the renderers no longer append a cluster at the end of the paragraph, which is what made a three-claim paragraph read `…in the contemporary sense. [1] [3] [4] [6]`.

Each definition is rendered from the stored evidence row — author, title, date, section path, deep link and the quoted span. Evidence the report never cites holds no number and does not reach the sources list. A paragraph that carried no marker falls back to the paragraph's own evidence array, appended after its last sentence; a report written mostly that way is rejected and the writer is asked once more, because guessed attribution is worse than a retry. A paragraph whose citations do not resolve to this job's evidence is dropped, and so is a contradiction that lacks a valid citation on one side. A footnote whose section was supplied in part says so.

After writing, a reviewer lists unsupported claims and gaps. Gaps send the job back to `harvesting` with that list, which runs a targeted search for them; a job makes at most two such rounds, and stops early when the budget is gone. A report written after the budget ran out is marked partial.

The reviewer is also given the plan's concepts and relations, because the argument it checks is the one the reader approved. Separately, and in code rather than in a model's judgement, a relation whose two terms never appear in the report's prose is a gap: the report has not addressed a claim the plan makes. Whether the report *made* the argument is the reviewer's question; whether it named the things the argument is made of is a string comparison.

## Exports

A report leaves in three formats, all rendered from the stored report so the footnote numbers agree:

- `GET /v1/research/{id}/export.md` is Markdown with `[n]` markers after each claim and a numbered sources list.
- `GET /v1/research/{id}/export.html` is a standalone print page. Use the browser's print dialog to save it as PDF.
- `GET /v1/research/{id}/export.epub` is an EPUB 3 package with two-way endnotes.

All three require `research:run` and return 404 when the job has no report. The print page escapes every model-produced string and ships no scripts. The EPUB is written with `archive/zip`: `mimetype` is the first entry and uncompressed, and every content document is well-formed XHTML.

The three routes authenticate with a bearer token, so a plain link cannot fetch them: a browser navigation sends no `Authorization` header, the API answers 401, and the browser saves that JSON error body under the URL's last segment — which is what "export.json failed to download" was. The report card's export buttons therefore fetch the bytes with the token, save Markdown and EPUB through a blob URL named from the server's `Content-Disposition`, and open Print/PDF in a tab from the same blob. A failure shows the API's own message inside the card.

## In the chat

A finished report is a turn in the conversation, rendered as a chat answer with the same citation chips and the same source list. Below it are three export buttons: Markdown, a print page (browser print or save as PDF), and EPUB. A report that could not answer every sub-question says so at the top, naming them; a report cut short by the budget is marked partial.

When the report lands, the composer carries the **Follow-up** actions. A report is an answer, not the end of the thread: the next question goes to whichever action is selected, and the choices differ by orders of magnitude in cost.

## Follow-up

After a report the composer is accompanied by a **Continue Report** panel above it, in the row the plan editor occupies during a checkpoint. It is collapsed by default and opens from its header, because it sits under a long report and the reader's first act is usually to read; the collapsed header states what the panel currently aims at. It is the decision made before typing, so it sits with the prompt rather than inside it.

- **Answer from this report** is a clarification, and it is the default because most follow-ups are questions *about* the report: a definition, a re-reading, which work said something. It is one retrieval confined to the report's cited works plus one generation, and the answer streams into the thread as a `chat` turn with verified citation chips. It creates no job, no plan and no checkpoint. A question it cannot answer from those works says so rather than answering from the model's own knowledge.
- **Research further** starts a new job in the same thread with no plan review. It plans and harvests in one step, inheriting the previous turn's method and focus works, and its report lands as a new turn whose citations continue the conversation's numbering.
- **Still open in the report** offers the report's own gaps as `+` chips. A clarification takes up to three; the rest stay visible and disabled until the action changes, because four gaps is a new research question rather than a clarification. Added aims travel inside the one question string the request carries.
- **Compare cited works** asks research further to set two cited works beside each other: where they agree and where they contradict. Two dropdowns, not a list of chips: a report can cite twenty-five works, the comparison takes two, and the second picker filters out what the first one chose so a work can never be compared with itself. Choosing both is a **parameter of the next turn**, not a button: it scopes the search to those two works and switches the action to Research further (a clarification would answer from the report and discard the pair), the typed text is what the reader is asked about, and a reader who sends with nothing typed gets the standard comparison question. One line under the pickers says what the turn will compare; choosing only one side refuses the turn with a sentence rather than silently dropping the pick, and **Clear** empties both. It reuses the `compare-sources` method rather than adding a comparison mode.
- **Only focus on these works** switches the scope. Off, the works you add are read *as well as* the corpus. On, the search is confined to the named works. It is a switch rather than a checkbox because the setting is live: it decides what the next request does, and there is no save beside it.

Changing the method, the works or the switch on the panel changes what a follow-up inherits. It never rewrites the plan that produced the report.

The panel holds no **Start a new question** control. It is a panel about continuing this thread, so a control that abandoned the thread contradicted the thing it sat in; the sidebar's **New chat** already opens a fresh conversation without throwing the report away.

The question that scoped a turn is not followed by a row of chips naming those works. Its own prose names them, and the pinned question carries the **View all Sources (n)** button, which opens the thread's one source list, so a comparison question does not repeat the list inline.

A continued report says so. It opens with a heading naming it a continuation and a preamble carrying the earlier question and that report's own conclusion, both composed by the server from the parent's row and stored report rather than written by the model, so the two cannot disagree.

**The continuation reaches every step that reads the question, not only the report's opening.** A follow-up is written beside the report that raised it, so it says "these restrictions" or "each case" and names nothing. The planner therefore receives the parent's question, its conclusion and the works it cited, and the harvest and writer prompts carry the parent's question alongside each sub-question. A plan that shares no term with its parent is redrawn once with the parent's subject named, and a second drifted plan fails the job as `plan_off_topic` rather than writing a report about another field. Open questions are written to stand on their own for the same reason: a gap a reader can only understand next to the report cannot be used as a follow-up aim.

## Compile

Once a thread holds more than one report, it offers **Compile all reports** in the composer's action row, beside **Answer from this report** and **Research further**, because it is an action on the thread rather than a new question. `POST /v1/research/{id}/compile` merges every report in the thread into one turn, in the order they were written, under one shared source list. It composes the turns already stored — every paragraph, marker and source is the one a reader has already seen — so it costs no model call and the combined document cannot disagree with the reports it is made of.

The conversation numbers citations once, so a passage cited in two reports is the same number twice, not two entries. Numbers can therefore have gaps, and a compiled report writes each one out instead of leaving it to a list marker a renderer would count from 1. Pressing the action again after the newest report is already a compile does nothing: it would append a copy of a document that says the same thing. A new report makes the compile stale again.

The same document is downloadable as `compile.md`, `compile.html` and `compile.epub`.

The plan card is a reading surface, not a form. It leads with a **Research** heading, separates each part with a rule, and gives each relation as `term → verb → term` with a sentence saying what the relation claims. Ideas are bullets with their definition; the diagram below them shows the same ideas in a few words each, so the picture adds a shape rather than repeating the list. Sources the corpus holds are listed as what will be read; works the question names but the library lacks are listed separately under **Background**, because they cannot be searched.

While a job runs, the thread shows one line that updates: writing a plan, reading two of six sub-questions, writing the report, checking its own work. On failure the line carries the real reason rather than a generic error.

Under it is the step bar: one segment per sub-question, filled as each finishes, spanning the full width of the composer's content area. The bar is the run's progress in every state, including while a plan change is being applied — the label may say a modification is being applied, but the bar stays, because it was disappearing at exactly the moment the run started. Before the plan exists the size is unknown, so one segment sweeps the track rather than leaving a gap where the bar goes.

The research question is a header above the transcript, not a turn in it. As a pinned turn it only appeared once the reader had scrolled down to the message that asked it, so partway through a report there was nothing on screen naming what the report answered. Being outside the scroll box also means it does not move as the transcript does, and the question turn itself is not printed twice: the header is where it appears. Its title is a collapse control, open by default, because four lines of the reader's own question permanently in front of the report is too much on a laptop. Under the question is **View all Sources (n)**, which opens the thread's one source list.

The header always shows the thread's **original** question, never a follow-up's. A thread is one question with continuations under it, so a follow-up that replaced the header would leave a continuation report sitting under a prompt that is not the investigation it belongs to. Reading a third report, the reader still sees what the whole thread was asked.

## Progress

`GET /v1/research/{id}/events` streams progress. The first event carries the current state; later events report each finished sub-question with its kept and dropped counts, and each written report with its section count. The stream is live only, so a client that reconnects reads the job row for what it missed. A heartbeat keeps the connection open.
