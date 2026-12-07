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

The text after the closing `---` is the procedure. It must not be empty. `name`, `description`, and `when_to_use` must not be blank and must not contain a line break. `name` is at most 200 characters and the other two at most 500. An unknown front-matter key is an error. A glossary that is not a mapping, or a term or sense that is blank, is an error. The error names the file. A file larger than 64 KiB is rejected.

## Shipped methods

The binary embeds three methods:

- `build-a-timeline` orders each formulation by the period the source gives it, and does not average an early formulation with a later one.
- `compare-sources` sets two or more sources beside each other and keeps a disagreement open, with a passage for each side.
- `literature-review` writes the concepts and the relations between them before retrieval. It includes a glossary entry for `source`.

An operator file with the same `name` replaces the shipped method. Two operator files with the same `name` fail startup, and the error names both paths.

## Operator directories

[`research.method_dirs`](/tributary/reference/configuration/#research) is a comma-separated list of directories. Empty means the shipped methods only.

The server reads `*.md` files sitting directly in each directory. Subdirectories and other file names are ignored. A directory that does not exist fails startup before the database is opened. The log line `methods_loaded` records how many loaded methods came from the binary (`embedded`) and how many came from operator directories (`operator`). It does not record names, paths, or the procedure text.

Private method files stay outside the repository. Do not commit them.
