---
title: Method documents
description: How research methods are loaded from Markdown files.
---

A method document tells a research run how to investigate one kind of question. `tributary serve` loads the methods at startup, before it opens the database. Later steps select one method by its `name` and read the procedure.

## File

A method file is Markdown. It opens with YAML front matter between lines that contain only `---`.

| Field | Required | Meaning |
| --- | --- | --- |
| `name` | yes | The name other steps use to select this method. |
| `description` | yes | One sentence a person can scan. |
| `when_to_use` | yes | When this method fits the question. |
| `glossary` | no | A mapping of term to the sense this method uses. |
| `works` | no | `filter` confines a search to the works the reader chose; `add` reads them in addition to the corpus. Absent means the method has no works control. |
| `requires` | no | What the plan must satisfy before this method can run. See below. |

The text after the closing `---` is the procedure. It must not be empty. `name`, `description`, and `when_to_use` must not be blank and must not contain a line break. `name` is at most 200 characters and the other two at most 500. An unknown front-matter key is an error. A glossary that is not a mapping, or a term or sense that is blank, is an error. The error names the file. A file larger than 64 KiB is rejected.

### Per-stage instructions

The procedure is divided by three headings, so each stage of a research run reads only the advice written for it:

```markdown
---
name: compare-sources
description: Set two or more sources beside each other on one question.
when_to_use: The question asks whether sources agree.
---

## Plan

What the planner should make the plan contain.

## Harvest

What the harvester should look for, and what to keep as evidence.

## Write

How the writer should arrange the report.
```

A heading that is missing falls back to the whole body for that stage, and a body with no heading at all is used by every stage. That fallback is deliberate: an operator file written before the sections existed keeps behaving exactly as it did, and no stage is ever left without an instruction.

### Requirements

`requires` declares what a plan must satisfy. It is a closed set:

| Key | Meaning |
| --- | --- |
| `min_works` | The fewest distinct works a plan must name, or none to compare against the whole corpus. |
| `min_periods` | The fewest concepts of kind `period` a plan must declare, at least 2: one period is a label, not a change. |
| `stated_range` | The reader must have answered the date question, even if the answer is all time. |
| `message` | What the reader sees when the works or range requirement is unmet. It carries no colon. |
| `periods_message` | What the reader sees when `min_periods` is unmet. Required with `min_periods`, because a method can declare both a scope requirement and a period one and they are refused at different moments. |
| `summary` | The one line the setup shows instead of the composed requirement. Optional, and worth setting when the conditions read wrong as a list. |

A requirement with no message is an error, and so is an unknown key. `min_works` and
`min_periods` are checked against a drafted or edited plan; `stated_range` is checked when the
question is created, because only the request knows whether the reader answered. The `GET
/v1/research/methods` response carries each method's requirement as one sentence, which is what
the plan panel shows: the declared `summary` when there is one, otherwise one composed from the
conditions. That response also carries `needs_range`, true for a method declaring `stated_range`,
which is what makes the setup draw its All time switch and date fields.

## Shipped methods

The binary embeds four methods:

- `build-a-timeline` orders each formulation by the period the source gives it, and does not average an early formulation with a later one.
- `compare-sources` sets two or more sources beside each other and keeps a disagreement open, with a passage for each side.
- `literature-review` writes the concepts and the relations between them before retrieval. It includes a glossary entry for `source`.
- `simple-retrieval` finds the books and articles that best answer a question, with a short explanation for each.

An operator file with the same `name` replaces the shipped method. Two operator files with the same `name` fail startup, and the error names both paths.

## Operator directories

[`research.method_dirs`](/tributary/reference/configuration/#research) is a comma-separated list of directories. Empty means the shipped methods only.

The server reads `*.md` files sitting directly in each directory. Subdirectories and other file names are ignored. A directory that does not exist fails startup before the database is opened. The log line `methods_loaded` records how many loaded methods came from the binary (`embedded`) and how many came from operator directories (`operator`). It does not record names, paths, or the procedure text.

Private method files stay outside the repository. Do not commit them.
