# Absorbed — The plan is the reader's

**Status**: Absorbed
**Absorbed into**: [`planning/intents/F11.md`](../F11.md) on 2026-12-12, as the tasks that are
now T68–T71, and into [`planning/intents/F12.md`](../F12.md) as T72–T73.
**Was**: F15 of 18. The id F15 now names *Diagrams of the running system*.

This file is kept for its reasoning, not as a source of truth. Its decisions were rewritten
into F11's decision list; F11's Provenance table says which of them became which decision, and
which changed. Read F11 first.

---


**Status**: Proposed
**Confirmed**: —
**Feature**: F15

## Outcome

The plan checkpoint stops being a document a reader reads and becomes one a reader
makes. A reader can rewrite a sub-question and have its search queries re-derived,
pin a work to one line of inquiry, choose between two or three drafted skeletons,
and add, reorder or delete the concepts and relations the report will argue
through. The skeleton stops being decoration: the writer is told to answer it and
the reviewer checks that it did.

## Why now

F07 built a checkpoint a reader can only approve. The one editable control is a
free-text instruction sent to the model, and it has a measured failure mode: asked
to change the method, the model reported success and returned the plan unchanged,
which is why the method is now applied server-side. The same path is the only way
to change anything else, so a reader who wants a different argument has one
unreliable lever.

The plan's shape is already almost a contract. `Validate` enforces the caps that
make a plan checkable — 8 ideas, 12 sources, 6 relations, 2–20 sub-questions, a
gloss on every idea, a `why` on every relation, a rationale and at least one query
on every sub-question — and the relation predicates are a closed enum of seven. What
is missing is not freedom, it is that the reader's edits do not reach the report:
the writer is sent the sub-questions, method and glossary, and the harvester is sent
the sub-question, method and terms. The concept skeleton reaches neither. Editing a
relation today changes a diagram and nothing else.

## User

A researcher who has a thesis about the material and wants the investigation to
answer *their* question in *their* shape, rather than accept the planner's reading
of it. The checkpoint is the one moment where that intent can enter the system
before it costs a job.

## Success

- A reader rewrites a sub-question's text; the server re-derives its queries and
  the plan still passes the same validator.
- A reader reorders sub-questions, and the report's sections follow that order.
- A reader pins a work to one sub-question, and only that sub-question's searches
  are confined to it.
- A reader is offered two or three drafted skeletons and picks one before editing.
- A reader adds a concept (term, kind, gloss) and a relation (one of the seven
  predicates, with its `why`), reorders them, and deletes one; an edit that breaks
  a cap or the enum is refused with the reason and nothing is written.
- The writer receives the approved skeleton and must answer it; the reviewer flags
  a report that ignores a relation or a concept the plan declared.
- Two plans for the same question that differ in skeleton produce reports that
  differ in what they argue, not only in wording.

## Constraint

- Builds on F07's plan contract, the revision guard on `PATCH /plan`, and F11's
  per-method requirements. A structured edit must satisfy the requirements of the
  method it is made under.
- The validator stays the only gate. A reader's edit and the planner's draft go
  through `research.Validate`; no second, looser path.
- Caps and the relation enum do not grow for this feature. More freedom has to buy a
  different decision, not a bigger form.
- The plan turn in the thread remains a snapshot of what was approved. An edit
  rewrites it in the same request, as method and source edits already do.
- The free-text instruction path stays, but it is no longer the only control.

## Out of scope

- A visual graph editor with free-form node placement. The diagram stays generated
  from the skeleton.
- User-defined relation predicates. The seven stay closed, because the writer and
  the reviewer both read them.
- User-defined methods, or per-method plan fields. F11 owns method shape.
- Editing a plan while its job runs, or after it has left `awaiting_review`.
- A second evaluation harness. F08's `research` baseline gains dimensions for skeleton
  coverage rather than a parallel rubric.

## Quality bar

- Every structured edit has a test that a valid edit is stored and an invalid one is
  refused with a reason naming the rule, without writing.
- The regenerated queries are proved to reach the harvest prompt, not merely to exist
  on the plan.
- The skeleton reaches the writer prompt and the reviewer, proved by a test that a
  report ignoring a declared relation fails coverage.
- A reader's edit survives a reload: the plan turn and the job's stored plan agree.
- The revision guard still refuses a stale edit, including one that only reorders.

## Slice shape

vertical user paths

One reader action per task: rewrite a line of inquiry, aim it at a work, choose and
edit the skeleton, then prove the report answers it.

## Decisions

1. **Edit sub-questions and regenerate their queries server-side.** The text is the
   reader's; the queries are search vocabulary the reader cannot write reliably, so
   the server derives them with one utility call and revalidates. This is the edit
   that changes what gets harvested.
2. **A changed sub-question keeps its id and its position unless the reader moves
   it.** Ids are what relations and evidence key on, so a rewrite must not orphan
   them.
3. **Scope can be per sub-question.** Today one `DocumentIDs` list applies to every
   sub-question. A pinned work is visible, structured, and directly changes
   retrieval, which is more authorship than a diagram change buys.
4. **Skeleton alternatives are drafted, then edited.** Two or three skeletons cost
   two utility calls at the point where they are cheapest, and choosing a way to
   structure the argument is authorship with no risk of an invalid plan.
5. **The skeleton is a contract, not a guide.** The writer receives the concepts and
   relations and must answer them; the reviewer checks coverage. Without this the
   editor is a diagram tool.
6. **Structured constraints replace the deleted composer filters.** "Only this
   author", "exclude this work", "after 1970" are chips that map to filters the
   search request already accepts, rather than free text.
7. **Order is authorship.** Sub-question order becomes section order, which is
   already how sections are titled and arranged.

## Decisions still open

None recorded yet. Recorded so the first task settles them rather than assuming.

## Proof

The feature is done when, on the local stack with the sample corpus and scripted
models, a reader rewrites a sub-question, pins a work to another, chooses one of two
drafted skeletons and edits a relation, and the report that follows answers the
edited skeleton with its citations verified and its sections in the reader's order.
