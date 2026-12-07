# Future work

Deferred items from the confirmed intents. Each item says what it is, why it was deferred, what it depends on, and how to start. These items are not scheduled.

## F01 — Foundation and ingest

### LLM-written contextual chunk headers

- **What:** A model writes a short header for each chunk before embedding, in place of the deterministic header.
- **Why:** The deterministic header ships first. An A/B test waits until evaluation can run it.
- **Depends on:** The evaluation runner (F08) and the chunker version plus content hash.
- **How to start:** Add the header as an experiment that changes the chunker version, and compare it on the public eval set. See also the F08 experiments item.

### Late chunking, multi-vector indexes, and binary quantization

- **What:** Late chunking, multi-vector or ColBERT-style indexes, and binary quantization with rescoring.
- **Why:** v1 is one `halfvec(1024)` index plus BM25. These add index types before that index is measured.
- **Depends on:** Schema v1, and an evaluation comparison before any of them becomes the default.
- **How to start:** Add a new embedding set or index. Leave the v1 chunk hash unchanged until a measured comparison says to switch.

### Twin detection of one work in two media

- **What:** Detect the same work published once as an article and once as a video.
- **Why:** Whether it changes answers is an evaluation question.
- **Depends on:** The evaluation runner (F08).
- **How to start:** Measure it on the public set first. Share one detector with the F02 twin-detection item.

### Documents in languages other than English

- **What:** Ingest, chunk, and search documents in languages other than English.
- **Why:** The MVP stores and searches English text. The sample corpus is the English edition of each work, with `language` set to `en`.
- **Depends on:** F01 through F08 are done. This add-on starts only after that.
- **How to start:** Add a non-English path for ingest, chunking, and search. The tokenizer item below belongs to this add-on. Leave English as the only stored language until then.

### Multilingual tokenizers beyond English stemming

- **What:** BM25 tokenizers for languages other than English, as part of "Documents in languages other than English" above.
- **Why:** The MVP stems English only. A second analyzer belongs to that add-on.
- **Depends on:** The add-on above, which starts only after F01 through F08 are done.
- **How to start:** When that add-on starts, add a per-language analyzer beside the English stemming tokenizer. Leave English as the default.

### Public hosting, TLS, and container publishing beyond GHCR tags

- **What:** A public deployment with TLS, and container publishing beyond version tags on GHCR.
- **Why:** v1 runs on one machine. Image tags on GHCR belong to the release workflow.
- **Depends on:** The release workflow, a domain, and an operator decision to host.
- **How to start:** Treat this and the F05 public-hosting item as one change. The local listen address stays on loopback.

## F02 — Retrieval and MCP

### MCP OAuth and consumer connectors

- **What:** Protected Resource Metadata, client registration, and consumer AI connectors for MCP.
- **Why:** v1 authenticates MCP with a bearer token. Public client registration waits for public hosting.
- **Depends on:** Public hosting and the auth server.
- **How to start:** Implement this once, together with the F05 MCP OAuth item. Keep the bearer middleware until that work replaces it.

### MCP Apps

- **What:** Rendered citation cards inside AI clients.
- **Why:** v1 tools return structured JSON and the same JSON as text.
- **Depends on:** The MCP tool results and a client that can render them.
- **How to start:** Add a presentation of the existing citation fields. Leave the tool names as they are.

### Tuned convex fusion

- **What:** Learned weights that merge BM25 and vector ranks, in place of reciprocal rank fusion.
- **Why:** Reciprocal rank fusion with k = 60 is the v1 rule. Tuning needs labelled data.
- **Depends on:** The evaluation runner (F08).
- **How to start:** Keep reciprocal rank fusion as the default. Fit weights on the public set and add a config switch only if the public report prefers it.

### Late-interaction reranking and graph retrieval

- **What:** ColBERT-style reranking, and graph retrieval such as GraphRAG or HippoRAG.
- **Why:** These are candidates only if evaluation shows multi-hop or temporal gaps.
- **Depends on:** An evaluation report that shows those gaps.
- **How to start:** Leave them out of the retrieval tasks. Reopen the question from that report.

### Twin detection across content kinds

- **What:** The same twin detection as the F01 item, applied while retrieving.
- **Why:** The measurement comes first.
- **Depends on:** The F01 twin-detection measurement.
- **How to start:** Use one detector. Apply it as a retrieval cluster or filter after the public-set measurement.

## F03 — Chat and web UI

### OpenAI-compatible chat completions facade

- **What:** An HTTP facade that lets another app call Tributary as a chat model.
- **Why:** v1 clients are the web app and MCP.
- **Depends on:** The quick-chat engine and its citation check.
- **How to start:** Add a route that calls the existing engine. The citation check still runs.

### Verify before streaming the answer

- **What:** Buffer a draft answer, run the citation verifier, then stream. Today the draft streams
  first and `chat.Verify` runs after, so an uncited or miscited answer reaches the reader before it is
  checked, and "the corpus does not cover this" is appended rather than substituted.
- **Why:** Strictness is currently a prompt property with a retrospective code check. Until this
  lands, "strict" describes the intent, not the behaviour. Deferred from the strict/assisted work so
  the latency trade-off is a deliberate choice, not a side effect.
- **Depends on:** Nothing structural — the passages are already assembled before generation.
- **How to start:** Verify the buffered draft, then either stream it or stream the abstention in its
  place. Measure the added time to first token on the public eval set before making it the default;
  a streaming-only fallback for long answers is the obvious escape hatch. Keep the citation events
  emitted after verification, as they are today.

### Conversation sharing and transcript export

- **What:** Share a conversation, or export its transcript.
- **Why:** The v1 path ends at the cited answer on screen.
- **Depends on:** Conversation persistence. Sharing also needs an access decision.
- **How to start:** Export the messages and citations the owner can already read.

### Answer caching and prompt-cache tuning

- **What:** Cache answers, and tune provider prompt caches.
- **Why:** Citation checks and usage capture come first. Cached-token counts are already recorded when a provider reports them.
- **Depends on:** The model layer's usage fields.
- **How to start:** Measure repeated questions before adding a cache. A corpus change invalidates cached answers.

### Multilingual interface

- **What:** Translate the web app chrome.
- **Why:** Answers already follow the language of the question. v1 chrome is one language.
- **Depends on:** The web app.
- **How to start:** Translate the interface strings. Leave the answer-language behaviour as it is.

## F04 — Vue web app

### Persistent mini-player

- **What:** A player that keeps the current audio or video playing while another source is open.
- **Why:** The source pane shows one source. Opening a different source stops playback. A persistent player waited until that pane existed.
- **Depends on:** The in-pane audio player, video player, and YouTube iframe.
- **How to start:** Keep the current media playing when the pane changes, with a small control that is not a second reader. Leave the one-source pane as it is until then.

### Synced read-along transcript

- **What:** A transcript that highlights words as the media plays.
- **Why:** Playback seeks to a cited second and shows the cited passage under the player. Word-level follow waited.
- **Depends on:** Word timings on the document. The timed samples use coarse segments, not word alignments.
- **How to start:** Add word timings to a document, then highlight the word that contains the playback time. Leave the passage highlight as it is until then.

## F05 — Accounts and quotas

### MCP OAuth for consumer AI clients

- **What:** Protected Resource Metadata and client registration through the auth server, for consumer MCP clients.
- **Why:** v1 machine clients use client-credentials tokens.
- **Depends on:** Public hosting and the auth server.
- **How to start:** Build the same feature as the F02 MCP OAuth item. Do not add a second token path.

### Public hosting of Tributary and the auth server

- **What:** Run Tributary and the auth server on a public network.
- **Why:** v1 is local.
- **Depends on:** A domain, TLS, and an operator decision to host.
- **How to start:** Plan it with the F01 hosting item. The local default stays on loopback.

### Per-person monthly budgets in currency

- **What:** A monthly money budget for each person.
- **Why:** v1 limits are daily counts plus one instance-wide monthly cap.
- **Depends on:** The usage ledger and the price table.
- **How to start:** Add the per-person monthly check beside the existing cap. Keep the daily counts.

## F06 — Corpus import

### Headless rendering for pages that build their body in the browser

- **What:** Run a page through a headless browser before extraction, so a body that is fetched and inserted by JavaScript is present in the HTML the extractor reads.
- **Why:** Some publishers ship an empty article container and fill it after paint. No static extractor can read those pages. Before treating a page as this class, measure the fetched HTML: most "empty container" reports turned out to be extractor or validator faults with the article present in the markup, and were fixed without a browser.
- **Current state:** A generic deferred-fragment hydrator (`backend/corpus/html_defer.go`) resolves pages that publish the post id, the endpoint and the action, and `themeFragmentActions` covers a theme that keeps its action in a JavaScript bundle. What remains is genuinely unserved: a measured batch left two pages, one a 1.8 KB application shell with no content in the response at all, the other exposing only 260 runes of a 162 KB page.
- **Depends on:** A decision to accept a browser binary in the importer. Extraction today is pure Go with `CGO_ENABLED=0` and no sidecar, and this is the first thing that would break that property. The alternative is a per-theme action name, which is site-specific code and the reason this stays deferred.
- **How to start:** Add a strategy that renders the page and hands the resulting DOM to the existing ladder, gated behind a config flag so the default path stays pure Go. Cap the render time and reuse the existing fetch guards. Measure the failure classes again before and after to prove it pays for the dependency.

### Podcast and video transcription

- **What:** An extraction adapter that transcribes timed audio and video into `segments`, behind the same interface the article and book adapters use.
- **Current state: audio and video import is refused, not degraded.** The importer accepts `article`, `book`, `report` and `other` only. `podcast_episode`, `video` and `documentary` are rejected before anything is fetched, with a message that names the item and says transcription is not implemented. `backend/corpus/kinds.go` is the single place that decides this; `SupportedKinds` and `TranscriptionKinds` are the frontier.
- **What the source supplies in the meantime:** the source's export may still list those items with a URL to the audio or video file. The importer refuses them with a clear error. Upstream does not need to know about the frontier; it reports its real kind and gets told it cannot be imported yet.
- **Why:** The MVP imports text. Transcription needs a rented GPU host, a model, and an explicit cost cap, and it is the most expensive step in the pipeline.
- **Depends on:** The extractor interface, a transcription host with an explicit cost cap, and a decision about whether segments come from the source or from our own transcription.
- **How to start:** Add an adapter returning `segments` with start and end milliseconds, and move the kind from `TranscriptionKinds` to `SupportedKinds` in the same commit. Reuse the per-item failure handling and resume state. Keep the text-only path the default. The transcript must be the item's real body; do not relabel an audio item as `article` to smuggle a page through, because that corrupts the kind used by chunking and citation.

### Incremental sync and scheduled runs

- **What:** Re-import only the items that changed, on a schedule or a watch.
- **Why:** The MVP imports a manifest on demand and a re-run reports unchanged items. Syncing newly published items is an operator convenience.
- **Depends on:** The manifest, the cache fingerprint, and the resume state.
- **How to start:** Compare the source's last-modified time before extraction and reuse the existing unchanged path. Leave the manual command as the default.

*(Note: the CLI side has since shipped as `--cron` / `--every` on a long-lived
`tributary-import` process. That is not a stack-managed schedule — see the next
item. Kept as history; see the CLI reference for the built behaviour.)*

### Stack-managed import schedule (Compose sidecar or systemd timer)

- **What:** Start the stack once and have sync runs happen on a wall-clock
  schedule without leaving a terminal attached to `tributary-import --cron`.
  Preferred shapes: a Compose sidecar that runs the existing CLI on a crontab
  (or `restart` + `--cron`), or a host systemd timer that invokes a one-shot
  import. Optional later: an admin "run now" that only enqueues work for that
  runner (see Import control in the admin screen).
- **Why:** Operators pictured a scheduled ingest service beside the API. The
  CLI's in-process `--cron` works but is easy to miss and awkward to supervise
  next to Compose. Putting the schedule inside `tributary serve` was rejected:
  the server must keep its no-fetch property, the API image does not ship the
  importer, and a multi-hour sync must not share fate with chat/search.
- **Depends on:** Proven one-shot and `--cron` import runs (F06 / T44), stable
  state and cache paths outside the repo, and a decision between Compose sidecar
  vs systemd for the local stack.
- **How to start:** Add an optional Compose service (or a documented systemd
  unit) whose command is `tributary-import` with `--export`, `--kind`,
  `--cron`/`--every`, cache and state volumes. Do not give `serve` network
  egress or an exec path to the importer. Tokens stay in the environment / secret
  store, never in the image.

### Import control in the admin screen

- **What:** Configure an ingest source and start, stop and watch an import from the
  admin screen, instead of editing a manifest and running a command.
- **Why:** Import is the one recurring operator task, and it is the only one that
  currently requires a terminal. An endpoint URL, a token, a schedule and a
  "run now" button are a natural fit for the existing admin surface. Deferred
  because the importer must be proven as a command first: a UI over an unproven
  pipeline hides its failures rather than exposing them.
- **Depends on:** The import command, the sync and bulk modes, the export
  contract, and the admin screen's permission model. The importer writes to the
  server, so the admin screen cannot drive it directly — the design is a queued
  job the importer claims, or a supervisor the server starts.
- **How to start:** Store a source as `{endpoint, token ref, mode, interval,
  filters}` and expose its last run's summary (created, unchanged, rejected,
  failed, watermark). Keep the token in the existing secret store, never in the
  UI. A "run now" enqueues one run; do not let the browser stream the progress of
  a job it cannot cancel. Read the importer's structured run log rather than
  inventing a second progress channel.
- **Rejected on purpose:** building the importer into the server process to make
  this simpler. The server's no-fetch property is what keeps its SSRF surface
  empty, and a UI is not a reason to give it network egress.

### Corpus inventory and coverage in the UI

- **What:** A screen that shows what the RAG server actually holds: documents by
  kind, source and topic, chunk counts, embedding state, and what is stale or
  failed — plus the gaps, such as a topic with one source or a book with no
  chapters.
- **Why:** The corpus is the product's value and the operator has no view of it.
  Today "what is in there" is a SQL query. A coverage view turns "is my corpus
  any good" into something you can see, and it is the feedback loop that makes
  importing worthwhile.
- **Depends on:** The facets the search API already returns, the embedding state
  already stored per document, and the usage ledger for cost context.
- **How to start:** Start read-only: counts and a table over existing queries,
  no new schema. Add coverage judgments (a document with no `canonical_url`, a
  book whose sections are a single flat block, a document pending embedding for
  more than a day) only once the plain inventory is in use. Do not add editing
  from this screen in the first pass; that is a different feature with a
  different risk profile.

## F07 — Research mode

### Secondary-source expansion: a per-job toggle with its own filters

- **What:** A toggle in the research composer, **Include secondary sources**, which widens a job from
  the work being studied to the material *about* it: reviews, responses, commentary, later scholarship.
  Off by default. On, the plan gains sub-questions that read the secondary literature and the report
  keeps those findings visibly separate from the primary text.
- **Why:** The gap is concrete, not hypothetical. A plan for a Rodney question produced the
  sub-question *"How do scholarly reviews and secondary literature characterize the unity or duality of
  Rodney's argument?"* and the harvest could not answer it, because the corpus holds the book and not
  its reception. The planner was right to ask; the system had no way to look. A reader researching an
  argument needs to know how it has been received, and that is a different question from what the text
  says.
- **The distinction this must preserve:** primary evidence is *what the work argues*; secondary
  evidence is *what others say about it*. They must never be blended into one unsourced voice, or the
  report's audit trail — the thing that makes this worth more than a plain chat — stops working. Each
  claim carries which kind it rests on, and the report says so.

#### Where the secondary sources come from

Two sources, and they are different problems:

1. **Other works in the corpus** — articles and books that are not the primary text but are about it or
   about the same argument. They can support, contradict or supplement it. Everything above applies.
2. **The open web** — articles and other media that build on the argument, searched when the reader
   enables it.

#### Web search: the constraint that decides the design

The server has a documented **no-fetch property**: only `backend/cmd/tributary-import` talks to the open web
(see `ingest.mdc` and `corpus-import.mdc`), and `planning/FUTURE.md` records that building the importer into the
server was rejected on purpose because an empty SSRF surface is worth more than a simpler deployment.

The shape is settled: **provider-side web search**. The model provider performs the fetch and returns
results; the server never opens a socket to a search engine or to a result page. That keeps the
no-fetch invariant intact without reversing it, and it needs no new vendor or key — the configured chat
provider already has the key.

Two consequences to design around:

- **`Tools` is declared but unread.** `model.GenerateRequest.Tools` exists, and the chat engine's tool
  loop is client-side: it declares its own `search`/`expand`, then interprets `resp.ToolCalls` and runs
  `RunTool` itself. No backend reads `Tools` at all. A provider-side web search is therefore a new
  backend capability plus a way to say "use your own web tool", not a flag that already works. The
  provider's returned sources have to be parsed into citations.
- **Best-effort, and it says so.** The chain can answer from a hop that has no web tool. Web search is
  not a reason to fail a job, but silently returning corpus-only results when the reader asked for web
  sources is worse than saying so: the report omits the web section and states that the web leg was
  unavailable.

A web citation carries **the URL and the quoted span the provider returned, plus the retrieval date**.
No local copy is kept, so nothing may be asserted about text not in that quote. The chip opens the URL
in a new tab. Web evidence is a distinct provenance kind, is never blended into one unsourced voice,
and carries its URL.

#### The schema fact that shapes it

`research_evidence` has `chunk_id` and `document_id` **NOT NULL**, and a web result has neither. A web
evidence row therefore needs one of: nullable columns plus a provenance kind, or a separate table. This
is the first thing to settle when the work starts, because every citation path reads that table.

#### The filter set

The search layer already supports `kinds`, `topics`, `sources`, `published_after`,
`published_before` and `provider`, and the corpus has seven kinds (`article`, `book`, `report`,
`podcast_episode`, `video`, `documentary`, `other`). The toggle should be a small form over those,
not a new query language.

**Media to include** (multi-select over kinds; the ones that make sense as commentary):
`article`, `podcast_episode`, `video`, `documentary`, `report`, `book`. Exclude `other` by default —
it is a catch-all and its inclusion would silently widen the search.

**Recency**, which matters for commentary in a way it never does for primary texts:
- Published after / before, as an absolute range.
- *Within the last N years* as a quick option, because "recent scholarship" is what a reader actually
  wants and a date picker makes them work it out.
- *Written after the primary work* — derived from the work's own year, so a Rodney (1972) question
  never returns commentary published before it could exist. This one is worth having as a default
  rather than an option: it is a correctness constraint, not a preference.

**Further filters worth offering**, in rough order of how often a researcher would reach for them:
- **Exclude the primary work's own author.** A search for Rodney's reception should not return Rodney.
  Cheap to do from the `authors` field and it is the single most annoying false positive.
- **Language**, when the corpus grows beyond English.
- **Publication** (`sources`), already a filter: a reader may trust some outlets and not others.
- **Peer-reviewed vs journalistic vs advocacy**, which is a judgement about publication rather than
  about text. It needs a source-level attribute the corpus does not record today; record it on
  `sources` when the corpus grows commentary deliberately.
- **Exclude a source**, the mirror of the above, for a reader who wants to see the argument without a
  particular critic.
- **Length**, so a reader can ask for essays rather than abstracts. Needs a per-chunk or per-document
  token count surfaced as a filter; documents already carry enough to derive it.
- **Citation-count or influence**, once there is any signal. Not worth inventing a proxy for: a bad
  metric here would quietly reorder the evidence.
- **Named-critic or school**, which is really a topic filter with a friendlier front end: "responses
  from the dependency-theory tradition". Possible once topics are curated rather than derived.

#### What the planner should do differently

With the toggle on, the planner should be told the secondary path exists, so it asks reception
questions *knowingly* rather than by accident, and marks which sub-questions are secondary. The
harvest then routes each sub-question down one path or the other. Mixing them in one sub-question is
what produced the failure that started this: a question about the book's reception searched the book.

#### What the report should do differently

- A separate section, or a per-claim label, saying which findings come from the work and which from
  its reception. Not one blended narrative.
- A short line naming what was searched: "secondary sources: articles and podcasts, 1990-2025, 14
  found". The reader should be able to tell whether an empty secondary section means "no one has
  written about this" or "the filters excluded everything".
- Never cite a secondary source as if the primary work said it. The existing citation contract handles
  this if the two paths carry different evidence kinds.

- **Prior art:** The operator has another local project that already fetches and reads contemporary
  material. Read how it handles retrieval, freshness and provenance before designing this; do not copy
  its storage model without checking it against the corpus contract.
- **Depends on:** The F07 report contract (done), the grounding-modes item above, and the evidence-kind
  distinction in the report. Also a corpus that actually contains commentary in more than one medium:
  building the filters before there is anything to filter would produce six options that all return
  the same three articles.
- **How to start:** Add `secondary` as an evidence kind with its own filter set on the create request,
  default off. Give the planner a flag so it can mark sub-questions as primary or secondary. Route the
  harvest by that mark. Label the report. Then measure: run the F08 comparison with the toggle on and
  off on a question whose reception is known, and check that the secondary section cites things the
  primary path never could. Deferred until after the MVP because it adds a large quality surface — what
  counts as good commentary, how to rank it, and how to keep it from drowning the primary text — that
  should be measured before it is offered.

### Typed concept graph

- **What:** A curated graph of relations such as contradicts, mediates, and transforms into, with time periods and split senses of a term.
- **Why:** v1 stores a concept skeleton on each job. It is not a curated graph.
- **Depends on:** Research jobs and a way for a person to curate relations.
- **How to start:** Extend the stored skeleton after a curation workflow exists. Report writing does not wait for it.

### Layered graph layout and user-edited diagrams

- **What:** Two related things, both deferred together because the second is only worth building once
  the first renders a plan cleanly.
  1. **A real layered layout engine.** The plan diagram is drawn by hand-written rank assignment plus a
     barycentre pass (`frontend/src/lib/plan-graph.ts`). That is enough for the six relations a plan may
     hold. It is not enough for a curated graph with twenty nodes, multiple edges between the same
     pair, or clusters. A layered layout library does rank assignment, crossing minimisation and edge
     routing properly. Dagre's algorithm is the reference description worth reading before choosing
     one: <https://github.com/dagrejs/dagre/wiki> (not opened while writing this note — verify it before
     adopting anything from it).
  2. **Diagrams the reader can edit to shape the research.** Add a relation, remove one, redirect an
     edge from one concept to another, and have the plan — and therefore the harvest — follow the
     edited graph. This turns the figure from a picture of the plan into one of the inputs to it.
- **Why:** The figure is currently the clearest thing on the plan card, and it is also the least
  flexible. A reader who can see that a relation is wrong has no way to say so except by describing it
  in words, which the planner may or may not honour.
- **Rejected on purpose:** Mermaid (130 MB unpacked, parses free text as syntax, so an apostrophe in a
  concept term is a parse error) and a hand-rolled SVG (built, tried, and replaced by Vue Flow). Both
  decisions are recorded in `planning/learnings/F07.md`; do not revisit them without reading that first.
- **Depends on:** The plan checkpoint contract (`concept.gloss` and `relation.why` now carry the
  diagram's text) and a way to store an edited plan, which `PATCH /v1/research/{id}/plan` already
  provides. The layout library choice must be MIT or Apache-2.0 and ship its own types.
- **How to start:** Swap `buildGraph`'s layout step for the library, keeping its return shape
  (`nodes`, `edges`, `width`, `height`) so the "no scrolling" contract and its tests survive. Measure a
  twenty-node graph before and after. Only then add edge editing, and make an edited relation a stored
  plan field rather than a client-side override — the harvest reads the plan, so a client-only edit
  would change the picture and not the research.

### Multi-source research diagrams

- **What:** Visualise relations across primary, secondary and web sources once secondary-source
  expansion exists: which work argues what, which commentary supports or contradicts it, and where the
  web material disagrees with the corpus.
- **Why:** A single-work diagram answers "how does this argument hang together". A research question
  with reception usually has a second shape — who says what about whom — and that shape is invisible in
  a prose report.
- **Depends on:** Secondary-source expansion (below), the provenance kind it introduces, and the
  layered layout above. Building it first would draw one column of nodes and call it a diagram.
- **How to start:** Do not start until the secondary path reports provenance per claim. Then extend
  `buildGraph` with a node kind (`primary`, `secondary`, `web`) and render the kinds distinctly; the
  relation vocabulary does not need to change.

### Answer grounding modes: strict and assisted

- **What:** A per-request grounding mode. **Strict** (current, and the default) answers only from the
  corpus: every substantive claim carries a validated citation and an uncited claim is removed.
  **Assisted** keeps that rule for corpus claims and adds a clearly separated, visually distinct
  **beyond the corpus** section in which the model may use its own knowledge, explicitly uncited and
  labelled as such.
- **Why:** Strict is right for research and for anything argued in public, and stays the default. But
  a researcher often wants the system's own synthesis alongside the corpus, clearly marked. Deferred
  from F07 so the strict contract is proven first, and so this is not built before there is evidence
  it helps rather than merely reads better.
- **Rejected on purpose:** a numeric "looseness" dial, and *blending* outside knowledge into cited
  prose. Both destroy the audit trail that makes the corpus valuable — a claim you cannot trace is
  worth less than no claim — and a single number puts provenance and content on one axis, which lets
  "must still ground in the corpus" mean nothing. Recorded so a future change does not reintroduce
  them.
- **Depends on:** The F07 report contract and the F08 dialectical dimensions. Both are prerequisites:
  without the rubric there is no way to show assisted mode is better rather than just looser.
- **How to start:** Add a `grounding` field to the report request (`strict` default; unknown value
  rejected). In the writer, generate the beyond-corpus section with an explicit prompt that forbids
  citing it. Validate that every cited claim still resolves to job evidence, and that the beyond-corpus
  section contains zero citation markers. Run the F08 comparison before making anything but `strict`
  a default. Do not add it to quick chat in the same change.

### Estimate the usage reservation from the assembled prompt

- **What:** Compute the limit reservation from the assembled prompt, not the user's message.
  `backend/api/chat.go` currently passes `PromptBytes: len(body)` where `body` is the question, so a
  ~48k-token prompt reserves as ~25 tokens.
- **Why:** `accounts.mdc` promises that concurrent requests overshoot the cap "by at most one
  in-flight estimate". With the current estimate that guarantee does not hold: N concurrent requests
  each reserve almost nothing and all pass the cap before settling at full cost. Latent today; worse
  the moment the context budget grows.
- **Depends on:** Nothing.
- **How to start:** Assemble the passages before reserving (they already are, earlier in the same
  request), count their tokens, and pass that. Add a test that a reservation for a large prompt is
  refused when it would exceed the cap, and that two concurrent requests cannot both pass on a cap
  that admits one.

### Timeline tool and timeline views

- **What:** A tool and views that place events on a timeline.
- **Why:** v1 can ask for a timeline in prose through a method document. A dedicated view is extra.
- **Depends on:** Research harvest and the report UI.
- **How to start:** Add a view over dated evidence the report already cites.

### Cross-tradition comparison as a built-in feature

- **What:** Comparison across traditions as a product feature.
- **Why:** v1 ships neutral method documents, including a compare-sources example.
- **Depends on:** Method documents.
- **How to start:** Add or revise a method document. Promote it to a built-in feature only if the public eval set requires it.

### Report sharing

- **What:** Let someone other than the owner read a research report.
- **Why:** v1 export is Markdown, a print page, and EPUB for the owner.
- **Depends on:** Report export and accounts.
- **How to start:** Reuse an export the owner can already download. Sharing needs an access decision.

## F08 — Evaluation

### Scheduled regression runs

- **What:** Run the public eval set on a schedule.
- **Why:** v1 runs are manual and stop at a cost cap. Pull-request CI does not call a paid API.
- **Depends on:** The eval runner and an explicit cost cap.
- **How to start:** Use a workflow that a person starts, with a max cost. Leave it off the pull-request CI workflow.

### Contextual-header and fusion-tuning experiments

- **What:** The evaluation sweeps for the F01 contextual-header item and the F02 fusion item.
- **Why:** The runner has to exist before those sweeps are worth running.
- **Depends on:** The eval runner, the chunker default, and the fusion default.
- **How to start:** Run them as sweeps on the public set. Change a default only when the public report says so.

## F10 — Research is the only path

Confirmed as [`planning/intents/F10.md`](planning/intents/F10.md) with tasks T60–T63. What
follows is what that intent deliberately leaves open or defers, so it is not lost.

### Web search: the shape that was settled, and the shape that was not

- **Settled:** DeepSeek's **Search API** (`POST /v1/tools/search`), not the `deepseek_web_search`
  server tool. The provider's docs direct agents to the API, and the server tools exist for
  conversations where the model chooses to browse. `need_content: true` returns the page as
  Markdown, so a citation rests on text we hold rather than a snippet taken on trust.
  `rerank_score` (0–3) and `authority` (0–4) are grounding levers the corpus path does not have.
- **Settled:** the server makes one POST to a configured endpoint and never dials a search
  engine or a result page — the same egress shape as `backend/embed` and `backend/rerank`.
  This needed a recorded decision and got one in T61.
- **Not settled:** a second provider, or a fallback when DeepSeek is unreachable. The config
  follows the `rerank` pattern, which already has `none`/`voyage`/`deepinfra`, so a second
  implementation is cheap once one works.
- **Not settled:** how a web source participates in a contradiction. A corpus claim against a
  web claim is plausible and would make the contradictions section more useful, but it needs
  the provenance distinction from T60 first.

### Clarification: what it deliberately does not do

- It searches **only the documents the report cites** when it needs more context. It never
  searches the wider corpus; that is research further's job, and conflating them would make
  the cheap action silently expensive.
- It has no memory of its own beyond the report's evidence. A reader who wants a conversation
  about the report, rather than an answer from it, is asking for a different feature.
- It does not re-plan. A clarification that turns out to need a different method is a signal
  to start a fresh research question.

### Research further: deferred questions

- Whether it can be cancelled mid-flight from the thread. The job engine already supports
  cancellation; the UI question is whether a follow-up should look like a job or like an
  answer while it runs.
- Whether several research-further turns in one thread should see each other's reports. The
  first version does not: each inherits the method and sources of the previous turn, not its
  findings.
- Whether the plan checkpoint should be optional on a *first* question, for a reader who
  trusts the default method. Deliberately not offered yet: the checkpoint is the one place a
  reader can catch a wrong direction before it costs a job.
