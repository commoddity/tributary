# T63 — F10 proof

**Status**: Done
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T62
**Next**: T64
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: report → clarification → cited answer, and report → research further → new
report. This task proves the whole of F10 end to end on the local stack with the
sample corpus and scripted models, and re-checks the F10 quality bar. It comes last
because it needs the panel and the clarification (T60), research further (T61) and
the aiming controls (T62) in place.

Web search is F16 and is not proved here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |
| 2026-12-11 | revised | Pending | Pending | Web leg moved to F16; paths narrowed to the two follow-up actions | |
| 2026-12-11 | completed | InProgress | Done | Both paths proved against real retrieval and a real report | operator |

## Execution plan

**Date:** 2026-12-11
**Codebase snapshot:** `e66ea44` on `T63-f10-proof`
**Feature:** F10
**Behavior change:** no (tests only)
**Irreversible:** no

The proof is two integration tests in `backend/research/followup_integration_test.go`,
each seeding its own corpus and driving the real store, retriever and writer with a
scripted model:

- `TestFollowUpPaths` walks both Success paths. It creates a report, clarifies it and
  asserts a cited turn landed in the same thread with no new job, then continues the
  report with `StartFollowUp` and asserts no checkpoint, an inherited method, a stored
  parent and a second report turn.
- `TestClarificationAbstainsWithoutACitedClaim` is Success 3: a fluent, plausible answer
  with no citation is replaced by the abstention rather than printed.

Success 1, 2, 5 and 6 are component and handler tests from T60 and T62; this task
re-checks their quality-bar list rather than duplicating them.

## Requirements

- [x] Success 1: after a report, both actions are visible and the typed question reaches the
      selected one (`ChatView.test.ts`: the default-action case and the Research further case).
- [x] Success 2: a clarification answers from the report's evidence with chips that resolve to
      stored quotes, and creates no research job (`TestFollowUpPaths`; `TestPostClarify_persistsCitations`).
- [x] Success 3: a clarification that the report's works cannot answer abstains rather than
      answering from model knowledge (`TestClarificationAbstainsWithoutACitedClaim`).
- [x] Success 4: research further starts a new job in the same thread with no checkpoint,
      inheriting method and sources, and its report lands as a new turn (`TestFollowUpPaths`).
- [x] Success 5: the still-open rows are tickable and capped, and a focus work switches the action
      (`ChatView.test.ts`: the cap case and the picker case).
- [x] Success 6: a fresh conversation is reachable from the sidebar's New chat without losing the
      report's thread, and the continue panel carries no second copy
      (`ChatView.test.ts`: the new-question case and the absence case).
- [x] The measured failure: the definitional question is answered as a clarification, and no
      seven-sub-question plan is drafted (`ChatView.test.ts`: a plain submit after a report calls
      clarify and not create, and `TestFollowUpPaths` asks exactly that question).
- [x] Quality bar: the two-action path tests, the single-work scope exception test, the citation
      verification and the abstention test are all present and green.
- [x] The step bar is the run's progress in every running state, including while a plan change is
      applied, spans the full content width and is thick enough to read at a glance
      (`ResearchStatus.test.ts`: one case per state, plus the width and track-height assertions).
- [x] A follow-up records the works it compares on its question turn, so the thread shows them as
      chips and a reload shows the same thing (`TestFollowUpRecordsTheWorksItCompares`,
      `ChatView.test.ts`: the stored-turn case).
- [x] A continued report says it continues, naming the earlier question and that report's
      conclusion, and the same sentence reaches the thread, the Markdown, the print page and the
      EPUB (`synthesis_test.go`, `TestAFollowUpReportSaysWhatItContinues`).
- [x] A thread with more than one report compiles into one document, with the thread's own
      numbering and one source list, and pressing the action twice appends one turn
      (`TestCompileWritesOneReportFromTheWholeThread`, `TestCompilingTwiceAppendsOneTurn`,
      `TestAReportAfterACompileMakesItStaleAgain`, `TestCombineKeepsTheThreadsNumbering`).
- [x] The pinned research question collapses from its header and is open by default
      (`ChatView.test.ts`: the pinned-question case).
- [x] The three actions in the composer row share one height, the two white ones darken on
      hover, and each explains itself in a tooltip — including a disabled clarification,
      whose tooltip says why (`ChatView.test.ts`: the height, hover and tooltip cases).
- [x] The thread's source list is one centred modal of dark frosted glass, opened by
      **View all Sources (n)** under the pinned question; its card is centred by the
      overlay's grid, is most of the viewport wide, and only the list scrolls inside a
      bounded card (`SourcesModal.test.ts`, `ChatView.test.ts`).
- [x] The button lives only under the pinned question: the composer's copy was removed so
      the Continue Report panel could take the row the plan editor uses
      (`ChatView.test.ts`: the single-trigger and panel-above-prompt cases).
- [x] A citation number in the modal opens the standard popover over the list; only **Show
      in context** closes the modal and opens the reading pane. The popover is portalled
      into the dialog's own element, because the dialog hides everything outside itself
      from assistive technology and traps focus (`SourcesModal.test.ts`: the popover and
      show-in-context cases, the latter proven to fail without the portal target).
- [x] The research question is a header above the transcript, not a `sticky` turn inside
      it, so it is on screen from the first pixel of a report; the promoted turn is not
      printed twice, and the header is not positioned as an overlay
      (`PinnedQuestion.test.ts`, `ChatView.test.ts`: the header-outside-the-scroll-box
      case).
- [x] The action row carries no hint line under the buttons, and the prompt is shorter by
      that height rather than leaving an empty band (`ChatView.test.ts`).
- [x] The source button sits with a slightly larger gap below than above, because equal
      padding values read as tight underneath a bordered pill
      (`PinnedQuestion.test.ts`: the spacing case).
- [x] The transcript fades into the page at both edges: the top fade returns inside the
      scroll viewport (the question header no longer cuts the text off with a hard line),
      and neither fade carries a backdrop blur, which was spreading near-white text into a
      grey haze (`style.test.ts`: the gradient-only rule; `ChatView.test.ts`: both fades).
- [x] The continue panel holds no Start a new question control; the sidebar's New chat is
      the way out (`ChatView.test.ts`: the absence case and the sidebar case).
- [x] Every vector scan configures pgvector the same way. `SearchCosine` set `ef_search`
      and `SearchCosineFiltered` also set `iterative_scan`, which is what HNSW needs to walk
      past a rejected `embedding_set_id` filter; the unguarded one returned fewer rows than
      its set held on a CI run. Both paths now call one helper, and a unit test pins all
      three settings per call (`vector_scan_test.go`, proven to fail when the statement is
      removed). A behavioural test is not possible on this machine: Postgres plans a two-row
      set as a primary-key scan and a sort, never touching HNSW, which is why the CI failure
      did not reproduce locally.
- [x] A new chat opens on **START A NEW RESEARCH SESSION** at 1.2rem in the display face, the
      library's size (**Corpus Size: 4,576 works · 150 books · 4,426 articles**), a feathered
      rule, three short paragraphs saying what a question becomes, a second feathered rule, an
      **EXAMPLE QUESTIONS** subheader, and three example questions drawn from the corpus's own
      subjects, one per third of a row spanning 150% of the transcript's reading measure
      (`NewResearchSession.test.ts`).
- [x] On a new chat the prompt box sits under those examples, below a third rule and a
      **WHAT DO YOU WANT TO LEARN ABOUT?** heading, with a **Start research** submit in the
      display face that is right-aligned, carries the same enter mark the dock uses, and is a
      real submit so Enter and the button are one path. The dock's composer is hidden while the
      start screen is up, so there is only ever one box to type in (`ChatView.test.ts`: the
      start-button case).
- [x] That box starts 131px tall and can be dragged between 64px and 420px by the grip in its
      bottom-right corner, flush with the edge, or with the arrow keys; the height is a view ref
      rather than CSS so a drag survives the screen's own re-render (`ComposerGrip.test.ts`). The
      textarea carries `flex-none` and `max-h-none`, without which the base `flex-1` and
      `max-h-48` keep it at its 64px minimum however the height is set. A stripe across the box's
      full width closes it — a shade off the field's colour with a top border — carrying the
      submit, right-aligned. A thread's dock composer puts its own submit at the right when no
      report action row is present to sit opposite it.
- [x] A refused first question puts the start screen back rather than leaving a question with
      no plan behind it, and the restored text reaches whichever composer is mounted: the
      draft watcher applies on mount as well as on change, keyed by its sequence number
      (`ChatView.test.ts`: the refused-question case).
- [x] A refresh keeps the reader signed in. The browser holds one `HttpOnly`, `SameSite=Lax`
      session cookie and no token; the API is a confidential client that performs the code
      exchange and keeps the tokens, so a reload costs one `GET /v1/auth/session` and lands on
      the same page (`websession/store_test.go`: the callback case, which pins HttpOnly and
      Lax, and the return path).
- [x] The API is the only way in. Routes stay registered against a bearer token and one
      middleware turns the cookie into that header, so a browser request and a CLI request take
      the same permission check; a bearer-only request is left untouched
      (`websession/origin_test.go`).
- [x] Three defects the auth review found are fixed and pinned: the `Secure` cookie flag is
      derived from a parsed host rather than a prefix, so `http://127.0.0.1.evil.example` no
      longer clears it (`loopback_test.go`); a state-changing request carrying a session cookie
      must come from this origin, proven by disabling the check and watching three cases fail
      (`origin_test.go`); and `Store.Sweep` drops sessions past their TTL on a 15-minute
      ticker instead of only on access.
- [x] The permission claim rule has one implementation, `auth.PermissionsFrom`, so the
      validator and the session endpoint cannot disagree about what a token grants. The public
      `GET /v1/auth/config` is checked never to serve the client secret, which is refused in
      YAML and read only from `TRIBUTARY_WEB_AUTH__CLIENT_SECRET` (`authconfig_test.go`,
      `config_test.go`).
- [x] A reload shows no flash of the wrong colour. Measured on a cold reload: the body was
      transparent for about 120ms, so the browser painted its default white — a white frame on
      every reload in dark mode. `index.html` now carries a small critical-paint style and
      `color-scheme`, and the `html` element paints the page's own colour from frame 0 in both
      schemes (verified by sampling the computed background across a reload). The inline hex is
      a copy of the `--background` token, so `index.test.ts` fails if the token and the copy
      drift apart; proved by changing one and watching it fail.
- [x] The new-chat screen does not move after it paints. Measured, not assumed: CLS fell from
      0.0139 to 0.0007 (95%) once three causes were removed, each confirmed by re-measuring.
      The corpus counter kept its space — it rendered only after the facets call, adding ~44px
      and pushing the heading, paragraphs and composer down; the empty state no longer sticks to
      the bottom, so it opens at `scrollTop: 0` instead of scrolled past its own heading and
      then animated into place; and the font faces are reached through a stylesheet linked from
      `index.html` rather than an import inside the module graph. Metric-matched fallback faces
      were tried and rejected: this host has neither Arial nor Georgia, so both `@font-face`
      rules resolved to `error` and changed nothing.
- [x] The text does not flash or re-flow on a cold load. This needed several passes and a
      corrected measurement: CLS on a warm cache cannot see a font swap, because the font is
      already in hand. Cold (cache cleared, and again with the font delayed 1200ms to force the
      worst case), the heading used to paint at 438px in the fallback serif and jump to 387px
      when Aboreto arrived — measured 32ms *after* first paint, because a `@font-face` in any
      stylesheet is a declaration, not a request. Now `public/fonts/` gives the files a stable
      URL in dev and in the built app, `index.html` preloads all three faces (italic included:
      the first paragraph is wrapped in `<em>` and renders in it), and `font-display: optional`
      means a face that misses its short window is dropped for that load rather than re-laying
      out text the reader is already looking at. Sampling every child's position while the page
      is visible, nothing changes after it appears: the screen shows at 383ms already complete
      and never moves (`fonts.test.ts`).
- [x] An `opacity: 0` gate holding the page until fonts arrived was tried and removed. It
      prevented the re-layout but substituted a blank-page flash for a text flash — a worse
      trade, and the reader reported it. `optional` needs no JavaScript at all.
- [x] The three are a random pick from a stored pool of a hundred, generated in the background
      against the corpus and keyed by a fingerprint, so a new chat never waits for a model
      and two chats offer different ways in (`suggestions_test.go`,
      `suggestions_integration_test.go`). A failed generation keeps the previous pool, and
      an unwritten pool falls back to the fixed pair rather than an empty row. About a third
      of the pool is asked to put an argument under pressure — two accounts disagreeing on the
      same evidence, a term shifting under its users, the strongest objection — while the rest
      keep the plain shapes.
- [x] The examples ask about the corpus's subject, not its contents. Measured on the pool
      this shipped: **0 of 100** name a publication or an author, where the previous prompt
      produced 21. Two changes did it — the prompt now says to ask what happened and why, so
      the books turn up in the answer rather than in the question, and the publications list
      was removed from the context handed to the model, because a list of sources is what
      produced "how do works in X and Y explain" as the dominant shape. Naming is rationed in
      the prompt and enforced in code (`naming_test.go`), since a model that ignores the
      ration fills the pool with the reading-list shape.
- [x] The suggestion call dials reasoning down (`ReasoningEffortLow`), because at the
      provider's default effort a fifty-question request spent its whole budget thinking
      and never opened the JSON (`TestGenerateSuggestionsDialsReasoningDown`). Genkit
      refuses DeepSeek's own `thinking` field, so `reasoning_effort` is what reaches the
      wire; recorded in `planning/learnings/F10.md`. The budget doubled with the pool: a
      hundred questions is roughly 5,000 tokens of JSON, so the ceiling is 10,000 and the
      retry doubles it.
- [x] The citation popover is frosted glass like the modal and 20% wider (28.8rem), while
      the cited passage stays fully opaque and runs the full card width
      (`CitationPopover.test.ts`: the glass, width and opacity cases).
- [x] Collapsing the pinned question no longer bounces the transcript: the resize is
      instant rather than a spring, so the height change settles once
      (`ChatView.test.ts`: the resize case).
- [x] A question that scoped a turn shows no chip row; the **View all Sources (n)** button
      with its expand icon is the one entry to the list (`SourcesButton.test.ts`).
- [x] The scope setting is a switch with a real label, and its value reaches the request
      (`ChatView.test.ts`: the label case and the request-body case; `Switch.test.ts`).
- [x] A comparison is two dropdowns, and a work chosen on one side is not offered on the
      other, so a work cannot be compared with itself (`ChatView.test.ts`: the filtering
      case on both sides).
- [x] Compile sits in the composer's action row with the follow-up actions rather than in a
      block of its own (`ChatView.test.ts`: the compile case).
- [x] The pinned question always shows the thread's **original** question, not the newest
      turn's prompt: a follow-up is a continuation under that question, so the header must not
      swap to it, and the follow-up stays where it was asked
      (`ChatView.test.ts`: the original-question case, proven to fail under the old rule).
- [x] Gaps found while walking the path are fixed here rather than deferred. Two were found by the
      earlier tasks' tests and fixed there: the meta event never reached the client, and a cited
      passage lost its provenance until `hitOf` carried it. The close-out's audit found three more,
      all fixed here: stale chat names across rules, docs and Go comments; dead tool constants in
      `backend/model`; and a real ERD parser defect, where an `ALTER TABLE` with several clauses
      contributed only its first column, so eighteen columns and one foreign key had been missing
      from the published diagram since migration `00003`. That last one is now refused by
      `TestApplyReadsEveryAlterClause` rather than by a rule.

## Verification

- `make verify-all` green.
- The two paths are walked by automated tests with fake or scripted models and real retrieval.
- Observability: nothing new to observe. The browser session and the suggestion worker log to
  the component logs that already exist — `websession` logs `success`, `redirect`, `rejected`
  and `error` outcomes, and `research` logs `suggestions_generated` and
  `suggestions_refresh`, which is enough for an operator to tell whether sign-in and pool
  generation worked without reading the source.
- Manual test: steps 11–14 of `planning/learnings/F10.md` (the surfaces this session added)
  checked in a real browser. Steps 1–10 belong to the earlier proof and were not re-run.
- Security, per `planning/checklists/security.md`: no secret in the tree, logs or commit
  subjects (the client secret is env-only and refused in YAML); the new session path validates
  `state`, the nonce and `return_to` before use, and `return_to` accepts only a rooted path; the
  auth routes are unauthenticated by necessity and say so at the call site; no user string
  reaches a shell or a query — the session store is an in-memory map; no new dependency; the
  auth change was put to the human and approved before it was built, and everything else is
  revertable with one commit.

## Notes

- The proof needs the report a job wrote, so its fixture includes a finished job with evidence and
  a stored report. A unit test that fabricates a payload does not prove this path.
