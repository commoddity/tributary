# Curated vocabulary authoring: the mining and sense-deduplication method

**Status:** methodology note for the vocabulary authoring step (F12, delivered by
T98's `create-vocabulary` skill). It is derived from the paper-and-practice
preparation of the v0-beta operator vocabulary, recorded as an honest process
record so a future operator in any domain can repeat the method and a reader can
explain what was done and why. Domain contents stay in `.private/`; only the
method and neutral numbers live here. See `planning/v0-beta/intents/F12.md`
(decisions 4, 4a, 5) and `planning/v0-beta/phases/F12/T98-vocabulary-authoring-skill-and-eval.md`.

This is a methodology learning, not an implementation task. The repo stays
domain-agnostic: no vocabulary term, author, work, period or relational claim is
written into Go, prompts, schemas, docs or fixtures. Everything below describes
the *shape* of a vocabulary and the *procedure* that produces one; the real
contents live beside the operator's corpus under a gitignored path and reach the
database through `tributary-cli vocabulary import`.

**Where this note lands in the docs site (F09).** It feeds all three audience
tracks, split by level rather than copied whole:

- **Education** — the full method and worked record, for learners.
- **Technical** — the technical-level methodology: schema, importer, seeding,
  validation and paired-eval mechanics.
- **Non-technical** — the high-level explanation of what the vocabulary method
  does and why, without code or domain detail.

Any published page keeps to neutral wording and commits no private or domain
term, exactly as this note does.

## Glossary

| Term | Definition | Learn more |
| --- | --- | --- |
| Concept vocabulary | A persistent, operator-curated set of terms with senses, historical period/stage annotations and allowed relations, stored in Postgres and loaded with `tributary-cli vocabulary import`. | [Ontology engineering](https://en.wikipedia.org/wiki/Ontology_engineering) |
| Term | A recurring word or phrase an analyst can talk about (a concept, period, actor, place or work). One row in `vocabulary_terms`. | [Controlled vocabulary](https://en.wikipedia.org/wiki/Controlled_vocabulary) |
| Sense | One distinct, incompatible definition or theoretical account of a term. A term may hold many senses; a sense is its own plan concept when seeded. | [Polysemy](https://en.wikipedia.org/wiki/Polysemy) |
| Sense-splitting | Keeping two incompatible accounts of one term as separate nodes rather than averaging them into one definition — the core dialectical move the vocabulary contracts encode. | [Disambiguation](https://en.wikipedia.org/wiki/Lexical_ambiguity) |
| Period/stage annotation | A historical span attached to a sense (e.g. a stage sequence), so a concept is located in time and can be periodised in a plan and report. | [Periodization](https://en.wikipedia.org/wiki/Periodization) |
| Relation predicate | One of the closed set the plan schema permits (`contradicts`, `mediates`, `reproduces`, `determines`, `transforms_into`, `presupposes`, `expresses`). A relation triple is a testable claim, with a `why`. | [Knowledge graph](https://en.wikipedia.org/wiki/Knowledge_graph) |
| Curation prior | A human-curated editorial collection (title, summary, description, member works with summaries, keywords, types) that encodes expert categorisation and is the primary mining source. | [Expert elicitation](https://en.wikipedia.org/wiki/Expert_elicitation) |
| Suggestion pool | The instance's stored example questions for all methods, used as a coverage supplement when curated collections are absent. | [Question generation](https://arxiv.org/abs/2103.03874) |
| Paired evaluation | Before/after run of the same curated questions with the vocabulary seeded and with it empty, reported per question so an effect can be detected or declared inconclusive. | [A/B testing](https://en.wikipedia.org/wiki/A/B_testing) |
| Gold document | The document a question names as its correct answer, verified to exist in a full corpus restore so the question is scored rather than excluded. | [Information retrieval evaluation](https://en.wikipedia.org/wiki/Evaluation_measures_(information_retrieval)) |

## Why the plain model alone cannot be the vocabulary

The dialectical-research article that inspired this work names the problem
precisely (see `planning/completed/mvp/learnings/dialectical-research-methodology.md`):
a retrieval model that "reads Marx" from an isolated passage reasons from first
principles rather than from the field's established understanding. The same
applies to the vocabulary step. Asked to invent a concept graph from scratch per
question, a planner does what the earlier runs did — invents up to eight concepts
and six relations fresh, and never proposes a sense split it was not shown.

A persistent vocabulary is the corrective, and its quality comes from where the
terms come from. Human-curated editorial collections are the *primary expert
prior*: they carry the categorisation, the tensions and the periodisations a
domain's practitioners already agree on and disagree over. The suggestion pool is
the *coverage supplement*: it tells us what readers actually ask. Mining from
both — with collections weighted first — produces concepts, incompatible senses
and relation hypotheses that are both expert and relevance-checked.

## The method, step by step

This is the procedure T98's `create-vocabulary` skill packages. Each step is
reusable in any domain; every input source names no domain.

### 0. Snapshot the sources outside the repository

Pull the curated collections (title, summary, description, member works with
summaries, keywords and types) read-only into a gitignored brief, keyed by the
corpus fingerprint so it is reproducible. Supplement with the suggestion pool
stored in `research_suggestions` across all methods, likewise snapshotted. No
collection title, description, work, author or domain term ever reaches a tracked
file — the repository knows only the *shape* of a collection and its metadata.

### 1. Mine candidate terms, senses, periods and relation hints

Send the curated brief plus book/article source excerpts through a high-reasoning
uncensored model in parallel, cache each source's extraction on disk (resumable,
so a re-run is cheap), then synthesise the extracts.

Two extraction rules matter most:

- **Mine senses and periods, not just words.** A candidate is worth keeping when
  it carries a contested sense, a historical stage, or an incompatible account
  across sources — the exact things a flat glossary loses.
- **Keep provenance in the candidate.** Each term carries the cross-source
  `_support` (how many sources surfaced it) and its `_origin` (original surviving
  list vs. mined), so the reviewer can rank and prune by evidence rather than by
  a model's confidence.

The output at this stage is a *candidate pool*, deliberately larger than the
final set — hundreds of terms is normal, because a decision still remains.

### 2. Sense consolidation (deduplicate without losing distinctions)

When dozens of sources each contribute senses for the same term, the raw pool
explodes: a term can arrive with a dozen overlapping restatements of the same
claim. Left alone the vocabulary becomes redundant and the planner's bounded
candidate window fills with near-duplicates.

The consolidation pass is a second high-reasoning model call per term (only for
terms above a threshold, cached per term):

- Merge senses that make the *same claim about what the term is*, keeping the
  clearest wording and folding the rest as detail.
- Keep senses separate when they are genuinely incompatible accounts, different
  historical stages, or different theoretical traditions — even when they share
  words.
- Cap the number of senses per term (a small constant, e.g. up to six), and when
  the input genuinely holds more, keep the most load-bearing and fold the rest.
- Preserve period annotations, naming the span when merging across periods.

The result is a vocabulary whose sense count per term is bounded but whose
distinctions are defended: the rule is "never drop a real distinction just to hit
a cap."

### 3. Build the load-bearing term from the primary classics

The most contested term should not be left to the mined pool. Build its senses
directly from the corpus's primary texts (for the reserved core, the classic
political-economy and historical-materialism works that the corpus actually
contains), sampling non-overlapping slices of each, then consolidate to a bounded,
distinct set. Every sense must be traceable to those sources; nothing is
invented. This guarantees the term's senses are informed by the works that
define it, not by secondary paraphrase.

### 4. Human review and the numbered choice file

The operator is the final gate. Produce:

- **A review document** (gitignored) with a compact index of every candidate
  term (sorted by `_support` and kind) and the complete senses for every term —
  label, period, gloss, full sense sentence and disambiguation. No hidden data;
  every claim in the final vocabulary is inspectable before commitment.
- **A choice file** (gitignored) with a list of slugs. Pre-populate it with the
  terms the operator already wants to keep (the original surviving terms plus the
  rebuilt load-bearing term), then the operator appends or removes slugs until the
  set reaches its target size.

The pre-fill means review is a pruning/addition exercise over a known core, not
selection from a blank page. A target term count is a *soft* guide: if a term is
too specific it is dropped, and if a genuinely distinct concept is missing it is
added.

### 5. Generate the closed-set relations from the chosen terms

Once the set is fixed (the operator chose a size here, e.g. 100 terms), mine the
relation graph. Relations connect two chosen terms with one of the closed
predicates and carry a `why` naming the theoretical or historical basis. Design
rules that keep the graph useful rather than decorative:

- Prefer relations that cross traditions, periods or sense-splits — the testable
  claims an analyst can confirm or refute against passages.
- Every relation must be defensible; a term that genuinely has no sensible
  connection is left alone rather than forced into a contrived edge.
- Anything the operator judges weak is dropped rather than padded to hit a count.
- Validate mechanically: endpoints must be exact slugs in the chosen set, no
  self-relations, no duplicate triples, predicate in the closed set, non-empty
  `why`.

The right question about relation count is not "how many should a vocabulary
have?" It is coverage: does every chosen term participate in at least one
defensible relation, and is the average degree high enough that a question's
matched neighbours are useful without blowing the planner's bounded window? A graph
where a tenth of the terms are isolated leaves those terms with no relation hints
the moment a question matches them. The answer is to top up the graph with another
reasoning pass until coverage holds (or honestly stop on terms that have no real
connection), not to fix any absolute number.

### 6. Draft the paired evaluation question set

The curated question set exists so a paired eval can *detect* the vocabulary's
effect rather than return inconclusive. Each question carries:

- a research `question`, phrased as a real analytic task;
- a `method` (mostly `literature-review`, with a few `compare-sources` and
  `build-a-timeline` so the set spans methods);
- `target_senses` as `"slug:Label"` pairs naming the senses the question tests;
- `gold_works` that actually exist in the restored corpus; and
- a `notes` line on what the seeded vs. empty run should differ on.

Two rules matter:

- **Target sense-splits and periods.** A question must require distinguishing
  incompatible senses or historical stages, not simple lookup; otherwise the
  vocabulary's presence changes nothing measurable.
- **Map gold works against the real corpus.** Every gold title must resolve to a
  document in the full restore, or the question is excluded from the scored
  denominator. A generated list of "well-known works" will name books the corpus
  does not hold; map each against the restored titles and drop or replace the
  misses.

Couple the set to the vocabulary: aim for every chosen term to be covered by at
least one question and every relation to be targeted by at least one question
where it is genuinely askable. As with relations, coverage is the goal and
contrivance is the failure mode — a term that no real question should target is
left to the honest "untargeted" list rather than given a forced question.

### 7. Final validation and the importReady files

Before handoff, validate what the loader will assume: unique chosen slugs, every
sense label non-empty and unique per term, every relation endpoint in the set, the
closed predicate set respected with non-empty `why`, every target sense matching
an exact slug and label, and every gold title resolving to a corpus document. The
load-bearing files are a vocabulary file (terms + senses + relations) and a
question-set file, both under the gitignored path and shaped for
`tributary-cli vocabulary import` and the paired eval harness T98 builds.

## What the worked preparation produced (neutral figures)

The v0-beta operator preparation followed the method above and is recorded here
only as scale and evidence for the procedure — no domain term, author or work is
named.

| Stage | Worked figure |
| --- | --- |
| Curated collections pulled into the gitignored brief | 18 editorial collections, with titles, summaries, descriptions and 343 member works carrying summaries and keywords |
| Supplemental source set | 67 mined sources (books, local EPUBs and articles), each cached as a per-source extraction for resumability |
| Candidate pool after mining and sense consolidation | 384 terms (34 original survivors plus 350 mined), ranked by cross-source `_support` |
| Deduplication pass | Consolidation run on every term with more than two senses; total senses reduced from 758 to 672, capped at six per term |
| Operator choice | 100 terms (a soft target, including the rebuilt load-bearing term), 291 senses in total; sense-count distribution across the 100: 11 terms with one sense, 44 with two, 17 with three, 11 with four, 5 with five, 12 with six |
| Relation graph | Generated, then topped up so every chosen term participates; finished at 140 relations (average degree 2.8), using only the closed predicates (the largest shares were `presupposes`, `expresses`, `contradicts` and `mediates`) |
| Paired question set | 36 curated questions (27 `literature-review`, 5 `compare-sources`, 4 `build-a-timeline`), covering all 100 terms and 175 of the 291 senses, each with gold works mapped to documents that exist in the restored corpus |
| Spend | Roughly US$0.16 against an explicit US$5 cap for the relation and question passes |

The shape of these figures is the interesting part, not the numbers themselves:
mining produced several times more candidates than the final set, deduplication
cut overlapping senses by about a tenth without dropping a distinction, the
relation graph needed a second pass to reach full term coverage, and the question
set needed its generated "known works" remapped against the real restore before
every question was scorable.

## What the operator actually decides, and why

The whole method keeps the model in the role of *candidate generator* and the
operator in the role of *editor*. The operator's choices are genuinely theirs —
which terms stay, which senses are distinct, which relations are defensible,
which questions are honest, and the spend cap — while the model handles volume:
mining hundreds of candidates, deduplicating senses, drafting relations and
questions that are then mechanically validated. Every step records its spend
against an explicit cap, and every step can be re-run cheaply because
extractions and consolidations are cached per source or per term.

This division is the same one the rest of the methodology rests on: the model
proposes, the human approves, and a mechanical check refuses what the human
would not want to discover late.

## Honest limits

- The vocabulary is a *seed*, not an answer. T92's planner receives matched terms
  as optional reference material and may copy, split or ignore them; a seeded
  sense split produces two plan concepts because the plan's term+sense uniqueness
  allows it, not because the vocabulary decides the plan.
- Whether the vocabulary improves research quality is a measured question, not
  an assumption. T98's paired before/after eval on a full corpus restore under an
  explicit cost cap is the only honest source for that claim; a small paired
  sample is reported as inconclusive rather than overclaimed.
- A vocabulary built from one domain's collections does not generalise to another
  domain without re-mining; the repository's skill and code stay domain-agnostic
  precisely so any domain can produce its own outside the tree.
- The relation graph is a hypothesis set. A relation the evidence cannot reach
  is a legitimate outcome (T92 decision 6 routes it to open questions); the graph
  is not expected to be confirmed in full.

## References

- `planning/v0-beta/intents/F12.md` — decisions 4 and 4a (operator-curated
  collections as the primary mining prior; skill stays domain-agnostic), decision
  5 (curated seed questions and explicit cost caps), and the vocabulary
  assignment section.
- `planning/v0-beta/phases/F12/T98-vocabulary-authoring-skill-and-eval.md` — the
  authoring skill and paired-harness requirements this note supports.
- `planning/v0-beta/phases/F12/T92-curated-vocabulary.md` — the schema, importer
  and planner-seeding this vocabulary is loaded into.
- `planning/completed/mvp/learnings/dialectical-research-methodology.md` — the
  earlier assessment of the dialectical-research article whose four pillars this
  work applies.
- `.cursor/skills/create-vocabulary/SKILL.md` (delivered by T98) — the reusable
  skill that packages this method for any domain.
- The operations themselves live in the gitignored operator directory
  (`.private/evals/vocabulary/`): the mining, consolidation, mapping and
  validation scripts, their per-source/per-term caches, the review document and
  the numbered choice file. They are operator material and are not committed.

## How to explain it in one breath

Pick a body of human-curated editorial collections and a public suggestion pool,
mine them with a high-reasoning model into candidate terms and competing senses,
deduplicate the senses without losing a real distinction, put the candidates in
front of a human who chooses a set (with a pre-filled core and a soft size
target), then mine the closed-set relation graph and the paired evaluation
questions from that chosen set, validating every endpoint, sense label and gold
work mechanicially against the restored corpus. The model generates volume; the
human edits; the checks refuse what nobody wanted to discover late; and the
repository remains blind to any domain's words.

